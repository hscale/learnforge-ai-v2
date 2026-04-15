//! WebSocket listener for Zalo Personal — connects, decrypts, dispatches messages.
//!
//! Frame format: [version:u8][cmd:u16LE][subCmd:u8][json_body...]
//! Key frames:
//!   1_1_1   — cipher key handshake
//!   1_501_0 — user DM messages
//!   1_521_0 — group messages
//!   1_601_0 — control events (file upload callbacks)
//!   1_3000_0 — duplicate connection

use anyhow::{bail, Result};
use base64::{engine::general_purpose::STANDARD as BASE64, Engine};
use futures_util::{SinkExt, StreamExt};
use serde::Deserialize;
use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::{mpsc, oneshot, RwLock};
use tokio_tungstenite::tungstenite;
use tracing::{debug, error, warn};

use super::client::make_url;
use super::config::*;
use super::crypto::decode_aes_gcm;
use super::message::*;

const CLOSE_CODE_DUPLICATE: u16 = 3000;
const MSG_BUFFER_SIZE: usize = 64;
const MIN_ENC_DATA_LEN: usize = 48;
const DEFAULT_READ_DEADLINE_SECS: u64 = 180; // 3 minutes
const STABLE_THRESHOLD_SECS: u64 = 60;

/// WebSocket close info.
#[derive(Debug, Clone)]
pub struct CloseInfo {
    pub code: u16,
    pub reason: String,
}

/// Listener connects to Zalo's WebSocket and dispatches messages.
pub struct Listener {
    sess: Arc<RwLock<Session>>,

    ws_urls: Vec<String>,
    ws_url: String,
    rotate_count: usize,

    cipher_key: Arc<RwLock<String>>,
    connected_at: Arc<RwLock<Option<std::time::Instant>>>,
    stopped: Arc<std::sync::atomic::AtomicBool>,

    retry_states: Arc<RwLock<HashMap<String, RetryState>>>,
    upload_callbacks: Arc<RwLock<HashMap<String, oneshot::Sender<String>>>>,

    message_tx: mpsc::Sender<Message>,
    message_rx: Option<mpsc::Receiver<Message>>,

    disconnected_tx: mpsc::Sender<CloseInfo>,
    disconnected_rx: Option<mpsc::Receiver<CloseInfo>>,

    closed_tx: mpsc::Sender<CloseInfo>,
    closed_rx: Option<mpsc::Receiver<CloseInfo>>,

    error_tx: mpsc::Sender<anyhow::Error>,
    error_rx: Option<mpsc::Receiver<anyhow::Error>>,

    cancel_tx: Option<tokio::sync::watch::Sender<bool>>,
}

#[derive(Debug, Clone)]
struct RetryState {
    count: i32,
    max: i32,
    times: Vec<i32>, // delay in ms per retry attempt
}

impl Listener {
    /// Create a listener from an authenticated session.
    pub fn new(sess: Session) -> Result<Self> {
        let login_info = sess
            .login_info
            .as_ref()
            .ok_or_else(|| anyhow::anyhow!("zalo_personal: no login info in session"))?;

        if login_info.zpw_ws.is_empty() {
            bail!("zalo_personal: no websocket URLs in session");
        }

        let ws_url = build_ws_url(&sess, &login_info.zpw_ws[0]);
        let retry_states = build_retry_states(sess.settings.as_ref());

        let (message_tx, message_rx) = mpsc::channel(MSG_BUFFER_SIZE);
        let (disconnected_tx, disconnected_rx) = mpsc::channel(4);
        let (closed_tx, closed_rx) = mpsc::channel(1);
        let (error_tx, error_rx) = mpsc::channel(16);

        Ok(Listener {
            ws_urls: login_info.zpw_ws.clone(),
            ws_url,
            rotate_count: 0,
            sess: Arc::new(RwLock::new(sess)),
            cipher_key: Arc::new(RwLock::new(String::new())),
            connected_at: Arc::new(RwLock::new(None)),
            stopped: Arc::new(std::sync::atomic::AtomicBool::new(false)),
            retry_states: Arc::new(RwLock::new(retry_states)),
            upload_callbacks: Arc::new(RwLock::new(HashMap::new())),
            message_tx,
            message_rx: Some(message_rx),
            disconnected_tx,
            disconnected_rx: Some(disconnected_rx),
            closed_tx,
            closed_rx: Some(closed_rx),
            error_tx,
            error_rx: Some(error_rx),
            cancel_tx: None,
        })
    }

    /// Take the message receiver. Can only be called once.
    pub fn take_messages(&mut self) -> Option<mpsc::Receiver<Message>> {
        self.message_rx.take()
    }

    /// Take the disconnected event receiver.
    pub fn take_disconnected(&mut self) -> Option<mpsc::Receiver<CloseInfo>> {
        self.disconnected_rx.take()
    }

    /// Take the closed event receiver.
    pub fn take_closed(&mut self) -> Option<mpsc::Receiver<CloseInfo>> {
        self.closed_rx.take()
    }

    /// Take the error receiver.
    pub fn take_errors(&mut self) -> Option<mpsc::Receiver<anyhow::Error>> {
        self.error_rx.take()
    }

    /// Register an upload callback. Returns a oneshot receiver for the file URL.
    pub async fn register_upload_callback(
        &self,
        file_id: &str,
    ) -> oneshot::Receiver<String> {
        let (tx, rx) = oneshot::channel();
        self.upload_callbacks
            .write()
            .await
            .insert(file_id.to_string(), tx);
        rx
    }

    /// Cancel a pending upload callback.
    pub async fn cancel_upload_callback(&self, file_id: &str) {
        self.upload_callbacks.write().await.remove(file_id);
    }

    /// Connect to WebSocket and begin reading messages.
    pub async fn start(&mut self) -> Result<()> {
        self.stopped
            .store(false, std::sync::atomic::Ordering::SeqCst);

        let (cancel_tx, cancel_rx) = tokio::sync::watch::channel(false);
        self.cancel_tx = Some(cancel_tx);

        let sess = self.sess.read().await;
        let ws_url = self.ws_url.clone();

        // Build WebSocket request with headers + cookies
        let mut request = tungstenite::http::Request::builder()
            .uri(&ws_url)
            .header("Accept-Language", "en-US,en;q=0.9")
            .header("Cache-Control", "no-cache")
            .header("Origin", DEFAULT_BASE_URL)
            .header("Pragma", "no-cache")
            .header("User-Agent", &sess.user_agent);

        // Inject cookies from jar
        let cookie_header = build_ws_cookie_header(&sess.cookie_jar, &ws_url);
        if !cookie_header.is_empty() {
            request = request.header("Cookie", &cookie_header);
        }

        let request = request
            .body(())
            .map_err(|e| anyhow::anyhow!("build ws request: {}", e))?;

        drop(sess); // release read lock before async connect

        let (ws_stream, _) = tokio_tungstenite::connect_async(request).await?;
        debug!("zalo websocket connected: {}", ws_url);

        *self.connected_at.write().await = Some(std::time::Instant::now());

        // Spawn the main read loop
        let cipher_key = self.cipher_key.clone();
        let sess = self.sess.clone();
        let connected_at = self.connected_at.clone();
        let stopped = self.stopped.clone();
        let retry_states = self.retry_states.clone();
        let upload_callbacks = self.upload_callbacks.clone();
        let message_tx = self.message_tx.clone();
        let disconnected_tx = self.disconnected_tx.clone();
        let closed_tx = self.closed_tx.clone();
        let error_tx = self.error_tx.clone();
        let ws_urls = self.ws_urls.clone();

        tokio::spawn(async move {
            run_loop(
                ws_stream,
                cancel_rx,
                cipher_key,
                sess,
                connected_at,
                stopped,
                retry_states,
                upload_callbacks,
                message_tx,
                disconnected_tx,
                closed_tx,
                error_tx,
            )
            .await;
        });

        Ok(())
    }

    /// Gracefully stop the listener.
    pub fn stop(&self) {
        self.stopped
            .store(true, std::sync::atomic::Ordering::SeqCst);
        if let Some(tx) = &self.cancel_tx {
            let _ = tx.send(true);
        }
    }
}

type WsStream = tokio_tungstenite::WebSocketStream<
    tokio_tungstenite::MaybeTlsStream<tokio::net::TcpStream>,
>;

/// Main WebSocket read loop.
async fn run_loop(
    mut ws: WsStream,
    mut cancel_rx: tokio::sync::watch::Receiver<bool>,
    cipher_key: Arc<RwLock<String>>,
    sess: Arc<RwLock<Session>>,
    connected_at: Arc<RwLock<Option<std::time::Instant>>>,
    stopped: Arc<std::sync::atomic::AtomicBool>,
    retry_states: Arc<RwLock<HashMap<String, RetryState>>>,
    upload_callbacks: Arc<RwLock<HashMap<String, oneshot::Sender<String>>>>,
    message_tx: mpsc::Sender<Message>,
    disconnected_tx: mpsc::Sender<CloseInfo>,
    closed_tx: mpsc::Sender<CloseInfo>,
    error_tx: mpsc::Sender<anyhow::Error>,
) {
    // Start ping loop once cipher key is received
    let ping_cancel = Arc::new(std::sync::atomic::AtomicBool::new(false));
    let (ping_write_tx, mut ping_write_rx) = mpsc::channel::<Vec<u8>>(4);

    let (mut ws_write, mut ws_read) = ws.split();

    // Spawn a writer task that forwards pings
    let write_cancel = ping_cancel.clone();
    let write_task = tokio::spawn(async move {
        while let Some(data) = ping_write_rx.recv().await {
            if write_cancel.load(std::sync::atomic::Ordering::SeqCst) {
                break;
            }
            if ws_write
                .send(tungstenite::Message::Binary(data.into()))
                .await
                .is_err()
            {
                break;
            }
        }
        // Try graceful close
        let _ = ws_write.close().await;
    });

    loop {
        let msg = tokio::select! {
            _ = cancel_rx.changed() => {
                if *cancel_rx.borrow() {
                    break;
                }
                continue;
            }
            msg = ws_read.next() => msg,
        };

        let msg = match msg {
            Some(Ok(m)) => m,
            Some(Err(e)) => {
                let ci = parse_ws_close_info(&e);
                let _ = disconnected_tx.try_send(ci.clone());
                // TODO: reconnect logic
                let _ = closed_tx.try_send(ci);
                break;
            }
            None => {
                let ci = CloseInfo {
                    code: 1006,
                    reason: "connection closed".to_string(),
                };
                let _ = disconnected_tx.try_send(ci.clone());
                let _ = closed_tx.try_send(ci);
                break;
            }
        };

        let data = match msg {
            tungstenite::Message::Binary(b) => b.to_vec(),
            tungstenite::Message::Text(t) => t.into_bytes(),
            tungstenite::Message::Close(frame) => {
                let ci = CloseInfo {
                    code: frame.as_ref().map(|f| f.code.into()).unwrap_or(1000),
                    reason: frame
                        .as_ref()
                        .map(|f| f.reason.to_string())
                        .unwrap_or_default(),
                };
                let _ = disconnected_tx.try_send(ci.clone());
                let _ = closed_tx.try_send(ci);
                break;
            }
            _ => continue,
        };

        handle_frame(
            &data,
            &cipher_key,
            &sess,
            &upload_callbacks,
            &message_tx,
            &error_tx,
            &ping_write_tx,
            &ping_cancel,
        )
        .await;
    }

    // Cleanup
    ping_cancel.store(true, std::sync::atomic::Ordering::SeqCst);
    drop(ping_write_tx);
    let _ = write_task.await;

    // Drain pending upload callbacks
    let mut cbs = upload_callbacks.write().await;
    for (_, tx) in cbs.drain() {
        let _ = tx.send(String::new());
    }
}

/// Parse a single WebSocket frame.
async fn handle_frame(
    data: &[u8],
    cipher_key: &Arc<RwLock<String>>,
    sess: &Arc<RwLock<Session>>,
    upload_callbacks: &Arc<RwLock<HashMap<String, oneshot::Sender<String>>>>,
    message_tx: &mpsc::Sender<Message>,
    error_tx: &mpsc::Sender<anyhow::Error>,
    ping_write_tx: &mpsc::Sender<Vec<u8>>,
    ping_cancel: &Arc<std::sync::atomic::AtomicBool>,
) {
    if data.len() < 4 {
        return;
    }

    let version = data[0];
    let cmd = u16::from_le_bytes([data[1], data[2]]);
    let sub_cmd = data[3];
    let body = &data[4..];

    #[derive(Deserialize)]
    struct FrameEnvelope {
        key: Option<String>,
        #[serde(default)]
        encrypt: u32,
        #[serde(default)]
        data: String,
    }

    let envelope: FrameEnvelope = match serde_json::from_slice(body) {
        Ok(e) => e,
        Err(e) => {
            let _ = error_tx
                .try_send(anyhow::anyhow!("zalo_personal: parse ws frame: {}", e));
            return;
        }
    };

    let key = format!("{}_{}_{}", version, cmd, sub_cmd);
    match key.as_str() {
        "1_1_1" => {
            // Cipher key handshake
            if let Some(k) = &envelope.key {
                if !k.is_empty() {
                    *cipher_key.write().await = k.clone();
                    debug!("zalo cipher key received");

                    // Start ping loop
                    let sess_r = sess.read().await;
                    if let Some(settings) = &sess_r.settings {
                        let interval = settings.features.socket.ping_interval;
                        if interval > 0 {
                            let tx = ping_write_tx.clone();
                            let cancel = ping_cancel.clone();
                            let interval_ms = interval as u64;
                            tokio::spawn(async move {
                                ping_loop(tx, cancel, interval_ms).await;
                            });
                        }
                    }
                }
            }
        }
        "1_501_0" => {
            // User DM messages
            let ck = cipher_key.read().await.clone();
            handle_user_messages(&envelope.data, envelope.encrypt, &ck, sess, message_tx, error_tx)
                .await;
        }
        "1_521_0" => {
            // Group messages
            let ck = cipher_key.read().await.clone();
            handle_group_messages(
                &envelope.data,
                envelope.encrypt,
                &ck,
                sess,
                message_tx,
                error_tx,
            )
            .await;
        }
        "1_601_0" => {
            // Control events (file upload callbacks)
            let ck = cipher_key.read().await.clone();
            handle_control_events(
                &envelope.data,
                envelope.encrypt,
                &ck,
                upload_callbacks,
                error_tx,
            )
            .await;
        }
        "1_3000_0" => {
            warn!("zalo_personal: duplicate connection detected");
        }
        _ => {}
    }
}

// --- Message handlers ---

async fn handle_user_messages(
    data: &str,
    enc_type: u32,
    cipher_key: &str,
    sess: &Arc<RwLock<Session>>,
    message_tx: &mpsc::Sender<Message>,
    error_tx: &mpsc::Sender<anyhow::Error>,
) {
    let payload = match decrypt_event_data(data, enc_type, cipher_key) {
        Ok(p) => p,
        Err(e) => {
            let _ = error_tx
                .try_send(anyhow::anyhow!("zalo_personal: decrypt user msg: {}", e));
            return;
        }
    };

    #[derive(Deserialize)]
    struct Envelope {
        data: EnvelopeData,
    }
    #[derive(Deserialize)]
    struct EnvelopeData {
        #[serde(default)]
        msgs: Vec<serde_json::Value>,
    }

    let envelope: Envelope = match serde_json::from_slice(&payload) {
        Ok(e) => e,
        Err(e) => {
            let _ = error_tx
                .try_send(anyhow::anyhow!("zalo_personal: parse user msgs: {}", e));
            return;
        }
    };

    let self_uid = sess.read().await.uid.clone();

    for raw in envelope.data.msgs {
        let msg: TMessage = match serde_json::from_value(raw) {
            Ok(m) => m,
            Err(_) => continue,
        };
        let um = UserMessage::new(&self_uid, msg);
        if um.is_self() {
            continue;
        }
        let _ = message_tx.try_send(Message::User(um));
    }
}

async fn handle_group_messages(
    data: &str,
    enc_type: u32,
    cipher_key: &str,
    sess: &Arc<RwLock<Session>>,
    message_tx: &mpsc::Sender<Message>,
    error_tx: &mpsc::Sender<anyhow::Error>,
) {
    let payload = match decrypt_event_data(data, enc_type, cipher_key) {
        Ok(p) => p,
        Err(e) => {
            let _ = error_tx
                .try_send(anyhow::anyhow!("zalo_personal: decrypt group msg: {}", e));
            return;
        }
    };

    #[derive(Deserialize)]
    struct Envelope {
        data: EnvelopeData,
    }
    #[derive(Deserialize)]
    #[serde(rename_all = "camelCase")]
    struct EnvelopeData {
        #[serde(default)]
        group_msgs: Vec<serde_json::Value>,
    }

    let envelope: Envelope = match serde_json::from_slice(&payload) {
        Ok(e) => e,
        Err(e) => {
            let _ = error_tx
                .try_send(anyhow::anyhow!("zalo_personal: parse group msgs: {}", e));
            return;
        }
    };

    let self_uid = sess.read().await.uid.clone();

    for raw in envelope.data.group_msgs {
        let msg: TGroupMessage = match serde_json::from_value(raw) {
            Ok(m) => m,
            Err(_) => continue,
        };
        let gm = GroupMessage::new(&self_uid, msg);
        if gm.is_self() {
            continue;
        }
        let _ = message_tx.try_send(Message::Group(gm));
    }
}

async fn handle_control_events(
    data: &str,
    enc_type: u32,
    cipher_key: &str,
    upload_callbacks: &Arc<RwLock<HashMap<String, oneshot::Sender<String>>>>,
    error_tx: &mpsc::Sender<anyhow::Error>,
) {
    let payload = match decrypt_event_data(data, enc_type, cipher_key) {
        Ok(p) => p,
        Err(e) => {
            let _ = error_tx.try_send(anyhow::anyhow!(
                "zalo_personal: decrypt control event: {}",
                e
            ));
            return;
        }
    };

    #[derive(Deserialize)]
    struct Envelope {
        data: EnvelopeData,
    }
    #[derive(Deserialize)]
    struct EnvelopeData {
        #[serde(default)]
        controls: Vec<ControlEvent>,
    }
    #[derive(Deserialize)]
    struct ControlEvent {
        content: ControlContent,
    }
    #[derive(Deserialize)]
    struct ControlContent {
        act_type: String,
        #[serde(rename = "fileId")]
        file_id: Option<serde_json::Value>,
        data: Option<serde_json::Value>,
    }

    let envelope: Envelope = match serde_json::from_slice(&payload) {
        Ok(e) => e,
        Err(e) => {
            let _ = error_tx.try_send(anyhow::anyhow!(
                "zalo_personal: parse control event: {}",
                e
            ));
            return;
        }
    };

    for ctrl in &envelope.data.controls {
        if ctrl.content.act_type != "file_done" {
            continue;
        }
        let file_id = match &ctrl.content.file_id {
            Some(serde_json::Value::String(s)) => s.clone(),
            Some(serde_json::Value::Number(n)) => {
                // Avoid scientific notation for large numbers
                if let Some(i) = n.as_i64() {
                    i.to_string()
                } else if let Some(f) = n.as_f64() {
                    format!("{:.0}", f)
                } else {
                    n.to_string()
                }
            }
            _ => continue,
        };

        // Extract file URL from data (can be object {"url":"..."} or plain string)
        let file_url = match &ctrl.content.data {
            Some(serde_json::Value::Object(obj)) => obj
                .get("url")
                .and_then(|v| v.as_str())
                .unwrap_or("")
                .to_string(),
            Some(serde_json::Value::String(s)) => s.clone(),
            _ => String::new(),
        };

        debug!(
            "zalo_personal file upload completed, file_id={}, url_len={}",
            file_id,
            file_url.len()
        );

        let mut cbs = upload_callbacks.write().await;
        if let Some(tx) = cbs.remove(&file_id) {
            let _ = tx.send(file_url);
        }
    }
}

// --- Decryption ---

fn decrypt_event_data(data: &str, enc_type: u32, cipher_key: &str) -> Result<Vec<u8>> {
    let result = match enc_type {
        0 => {
            // Plaintext
            data.as_bytes().to_vec()
        }
        1 => {
            // base64 + gzip
            let raw = BASE64.decode(data)?;
            decompress_gzip(&raw)?
        }
        2 => {
            // AES-GCM + gzip
            let raw = decrypt_aes_gcm_payload(data, cipher_key)?;
            decompress_gzip(&raw)?
        }
        3 => {
            // AES-GCM raw (no gzip)
            decrypt_aes_gcm_payload(data, cipher_key)?
        }
        _ => bail!("zalo_personal: unknown encryption type {}", enc_type),
    };

    if std::str::from_utf8(&result).is_err() {
        bail!("zalo_personal: decrypted payload is not valid UTF-8");
    }

    Ok(result)
}

fn decrypt_aes_gcm_payload(data: &str, cipher_key: &str) -> Result<Vec<u8>> {
    if cipher_key.is_empty() {
        bail!("zalo_personal: cipher key required for encrypted data");
    }

    let unescaped = urlencoding::decode(data)?;
    let decoded = BASE64.decode(unescaped.as_ref())?;
    if decoded.len() < MIN_ENC_DATA_LEN {
        bail!(
            "zalo_personal: encrypted data too short ({} bytes)",
            decoded.len()
        );
    }

    let key = BASE64.decode(cipher_key)?;
    let iv = &decoded[0..16];
    let aad = &decoded[16..32];
    let ct = &decoded[32..];

    decode_aes_gcm(&key, iv, aad, ct)
}

fn decompress_gzip(data: &[u8]) -> Result<Vec<u8>> {
    use flate2::read::GzDecoder;
    use std::io::Read;
    let mut decoder = GzDecoder::new(data);
    let mut buf = Vec::new();
    decoder.read_to_end(&mut buf)?;
    Ok(buf)
}

// --- Ping loop ---

async fn ping_loop(
    tx: mpsc::Sender<Vec<u8>>,
    cancel: Arc<std::sync::atomic::AtomicBool>,
    interval_ms: u64,
) {
    let mut ticker = tokio::time::interval(std::time::Duration::from_millis(interval_ms));
    ticker.tick().await; // first tick is immediate

    loop {
        if cancel.load(std::sync::atomic::Ordering::SeqCst) {
            break;
        }

        let ts = chrono::Utc::now().timestamp_millis();
        let body = serde_json::json!({"eventId": ts});
        let body_bytes = serde_json::to_vec(&body).unwrap();

        let mut buf = Vec::with_capacity(4 + body_bytes.len());
        buf.push(1u8); // version
        buf.extend_from_slice(&2u16.to_le_bytes()); // cmd=2
        buf.push(1u8); // subCmd=1
        buf.extend_from_slice(&body_bytes);

        if tx.send(buf).await.is_err() {
            break;
        }

        ticker.tick().await;
    }
}

// --- Helpers ---

fn build_ws_url(sess: &Session, base: &str) -> String {
    let ts = chrono::Utc::now().timestamp_millis();
    make_url(sess, base, Some(&[("t", ts.to_string())]), true)
}

fn build_retry_states(settings: Option<&super::models::Settings>) -> HashMap<String, RetryState> {
    let mut states = HashMap::new();
    let settings = match settings {
        Some(s) => s,
        None => return states,
    };

    for (reason, cfg) in &settings.features.socket.retries {
        let max_retries = cfg.max.unwrap_or(0);
        if cfg.times.is_empty() {
            continue;
        }
        states.insert(
            reason.clone(),
            RetryState {
                count: 0,
                max: max_retries,
                times: cfg.times.clone(),
            },
        );
    }

    states
}

/// Build cookie header for WebSocket connection.
/// Injects cookies from chat.zalo.me base domain.
fn build_ws_cookie_header(jar: &Arc<reqwest::cookie::Jar>, ws_url: &str) -> String {
    // reqwest::cookie::Jar doesn't expose cookies directly for arbitrary URLs.
    // The cookies are injected via the reqwest client's cookie jar automatically.
    // For WebSocket connections (tokio-tungstenite), we need to manually build the header.
    // This is a limitation — the caller should set cookies on the Session before connecting.
    // For now, return empty and rely on the jar being populated.
    String::new()
}

fn parse_ws_close_info(err: &tungstenite::Error) -> CloseInfo {
    match err {
        tungstenite::Error::ConnectionClosed => CloseInfo {
            code: 1000,
            reason: "connection closed".to_string(),
        },
        tungstenite::Error::Protocol(reason) => CloseInfo {
            code: 1002,
            reason: reason.to_string(),
        },
        _ => CloseInfo {
            code: 1006,
            reason: err.to_string(),
        },
    }
}
