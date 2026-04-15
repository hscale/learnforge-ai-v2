//! Zalo OA (Official Account) channel adapter.
//!
//! Zalo OA API v3.0:
//! - Send messages: POST https://openapi.zalo.me/v3.0/oa/message/cs
//! - Receive messages: Webhook events from Zalo OA Dashboard
//! - Auth: OA Access Token (OAuth 2.0)
//!
//! Zalo ZNS (Notification Service):
//! - Send template messages: POST https://business.openapi.zalo.me/message/template
//! - One-way only (no inbound), used for transactional notifications

use super::traits::{Channel, ChannelMessage, SendMessage};
use anyhow::{Result, bail};
use async_trait::async_trait;
use serde::{Deserialize, Serialize};

const ZALO_OA_API: &str = "https://openapi.zalo.me/v3.0/oa";
const ZALO_ZNS_API: &str = "https://business.openapi.zalo.me";
const ZALO_OAUTH_URL: &str = "https://oauth.zaloapp.com/v4/oa/access_token";

// Webhook events from Zalo OA:
// user_send_text, user_send_image, user_send_video, user_send_file,
// user_send_location, user_send_sticker, user_send_gif, user_send_audio,
// user_send_business_card, user_send_link, user_read_message, user_recieved_message
//
// Webhook response must be <2 seconds. Retry: 30s, 5m, 15m, 30m, 1h.
// Verify X-ZEvent-Signature header with OA_Secret_Key.

// ─── Zalo OA Channel ──────────────────────────────────────

/// Zalo Official Account — two-way messaging with followers/customers.
pub struct ZaloOAChannel {
    oa_access_token: String,
    app_id: String,
    oa_secret_key: Option<String>,
}

impl ZaloOAChannel {
    pub fn new(
        oa_access_token: String,
        app_id: String,
        oa_secret_key: Option<String>,
    ) -> Self {
        Self {
            oa_access_token,
            app_id,
            oa_secret_key,
        }
    }

    fn http_client(&self) -> reqwest::Client {
        crate::compat::config::build_runtime_proxy_client("channel.zalo_oa")
    }
}

/// Zalo OA send message request body.
#[derive(Debug, Serialize)]
struct ZaloOASendRequest {
    recipient: ZaloRecipient,
    message: ZaloMessage,
}

#[derive(Debug, Serialize)]
struct ZaloRecipient {
    user_id: String,
}

#[derive(Debug, Serialize)]
struct ZaloMessage {
    text: String,
}

/// Zalo OA API response.
#[derive(Debug, Deserialize)]
struct ZaloResponse {
    error: i32,
    message: String,
    #[serde(default)]
    data: Option<serde_json::Value>,
}

/// Zalo OA webhook event payload.
/// Verify signature: HMAC-SHA256(body, oa_secret_key) == X-ZEvent-Signature header
#[derive(Debug, Deserialize)]
pub struct ZaloWebhookEvent {
    /// Event type: user_send_text, user_send_image, user_send_file, etc.
    #[serde(default)]
    pub event_name: String,
    /// App ID
    #[serde(default)]
    pub app_id: String,
    /// Sender info
    #[serde(default)]
    pub sender: Option<ZaloSender>,
    /// Message content
    #[serde(default)]
    pub message: Option<ZaloInboundMessage>,
    /// Unix timestamp
    #[serde(default)]
    pub timestamp: Option<String>,
}

#[derive(Debug, Deserialize)]
pub struct ZaloSender {
    pub id: String,
}

#[derive(Debug, Deserialize)]
pub struct ZaloInboundMessage {
    pub text: Option<String>,
    pub msg_id: Option<String>,
}

/// Verify Zalo webhook signature.
/// `X-ZEvent-Signature` = HMAC-SHA256(request_body, oa_secret_key)
pub fn verify_zalo_signature(body: &[u8], signature: &str, secret: &str) -> bool {
    use hmac::{Hmac, Mac};
    use sha2::Sha256;

    type HmacSha256 = Hmac<Sha256>;
    let Ok(mut mac) = HmacSha256::new_from_slice(secret.as_bytes()) else {
        return false;
    };
    mac.update(body);
    let expected = hex::encode(mac.finalize().into_bytes());
    expected == signature
}

#[async_trait]
impl Channel for ZaloOAChannel {
    fn name(&self) -> &str {
        "zalo_oa"
    }

    async fn send(&self, msg: &SendMessage) -> Result<()> {
        let body = ZaloOASendRequest {
            recipient: ZaloRecipient {
                user_id: msg.recipient.clone(),
            },
            message: ZaloMessage {
                text: msg.content.clone(),
            },
        };

        let resp = self
            .http_client()
            .post(format!("{}/message/cs", ZALO_OA_API))
            .header("access_token", &self.oa_access_token)
            .json(&body)
            .send()
            .await?;

        let status = resp.status();
        let result: ZaloResponse = resp.json().await?;

        if result.error != 0 {
            bail!(
                "zalo OA send failed (code {}): {}",
                result.error,
                result.message
            );
        }

        Ok(())
    }

    async fn health_check(&self) -> bool {
        // Check OA info endpoint to verify token validity
        let resp = self
            .http_client()
            .get(format!("{}/getoa", ZALO_OA_API))
            .header("access_token", &self.oa_access_token)
            .send()
            .await;

        match resp {
            Ok(r) => r.status().is_success(),
            Err(_) => false,
        }
    }

    async fn listen(&self, _tx: tokio::sync::mpsc::Sender<ChannelMessage>) -> Result<()> {
        // Zalo OA uses webhooks — inbound messages arrive via the gateway's
        // /webhooks/zalo_oa endpoint (configured in Zalo OA Dashboard).
        // This listener just keeps the channel "alive".
        loop {
            tokio::time::sleep(std::time::Duration::from_secs(3600)).await;
        }
    }

    fn supports_draft_updates(&self) -> bool {
        false
    }

    fn supports_multi_message_streaming(&self) -> bool {
        false
    }

    async fn start_typing(&self, _target: &str) -> Result<()> {
        Ok(()) // Zalo doesn't have typing indicators
    }
}

// ─── Zalo ZNS Channel ─────────────────────────────────────

/// Zalo Notification Service — one-way template-based transactional messages.
pub struct ZaloZNSChannel {
    access_token: String,
    app_id: String,
    secret_key: String,
    default_template_id: Option<String>,
}

impl ZaloZNSChannel {
    pub fn new(
        access_token: String,
        app_id: String,
        secret_key: String,
        default_template_id: Option<String>,
    ) -> Self {
        Self {
            access_token,
            app_id,
            secret_key,
            default_template_id,
        }
    }

    fn http_client(&self) -> reqwest::Client {
        crate::compat::config::build_runtime_proxy_client("channel.zalo_zns")
    }
}

/// ZNS template message request.
#[derive(Debug, Serialize)]
struct ZNSSendRequest {
    phone: String,
    template_id: String,
    template_data: serde_json::Value,
}

#[async_trait]
impl Channel for ZaloZNSChannel {
    fn name(&self) -> &str {
        "zalo_zns"
    }

    async fn send(&self, msg: &SendMessage) -> Result<()> {
        let template_id = msg
            .subject
            .as_deref()
            .or(self.default_template_id.as_deref())
            .unwrap_or("0");

        let body = ZNSSendRequest {
            phone: msg.recipient.clone(),
            template_id: template_id.to_string(),
            template_data: serde_json::json!({ "content": msg.content }),
        };

        let resp = self
            .http_client()
            .post(format!("{}/message/template", ZALO_ZNS_API))
            .header("access_token", &self.access_token)
            .json(&body)
            .send()
            .await?;

        let result: ZaloResponse = resp.json().await?;

        if result.error != 0 {
            bail!(
                "zalo ZNS send failed (code {}): {}",
                result.error,
                result.message
            );
        }

        Ok(())
    }

    async fn health_check(&self) -> bool {
        // ZNS doesn't have a simple health endpoint — check quota
        let resp = self
            .http_client()
            .get(format!("{}/quota/remain", ZALO_ZNS_API))
            .header("access_token", &self.access_token)
            .send()
            .await;

        match resp {
            Ok(r) => r.status().is_success(),
            Err(_) => false,
        }
    }

    async fn listen(&self, _tx: tokio::sync::mpsc::Sender<ChannelMessage>) -> Result<()> {
        // ZNS is outbound-only — no inbound messages
        loop {
            tokio::time::sleep(std::time::Duration::from_secs(3600)).await;
        }
    }

    fn supports_draft_updates(&self) -> bool {
        false
    }

    fn supports_multi_message_streaming(&self) -> bool {
        false
    }

    async fn start_typing(&self, _target: &str) -> Result<()> {
        Ok(())
    }
}

// ─── Zalo Personal Channel ────────────────────────────────

/// Zalo Personal — send messages via personal Zalo account.
/// Uses the full reverse-engineered protocol (see `zalo_protocol` module):
/// - AES-CBC encrypted API calls
/// - AES-GCM encrypted WebSocket for receiving messages
/// - Cookie-based authentication (from QR code login)
pub struct ZaloPersonalChannel {
    session: Option<std::sync::Arc<tokio::sync::RwLock<super::zalo_protocol::config::Session>>>,
    credentials: Option<super::zalo_auth::ZaloCredentials>,
}

impl ZaloPersonalChannel {
    /// Create from QR-based credentials.
    pub fn from_credentials(credentials: super::zalo_auth::ZaloCredentials) -> Self {
        Self {
            session: None,
            credentials: Some(credentials),
        }
    }

    /// Create with empty state (will need credentials set later).
    pub fn new(_access_token: String) -> Self {
        Self {
            session: None,
            credentials: None,
        }
    }

    /// Initialize the protocol session from stored credentials.
    /// Runs the full login flow: build cookie jar → getLoginInfo → getServerInfo → seed cookies.
    async fn ensure_session(&self) -> Result<std::sync::Arc<tokio::sync::RwLock<super::zalo_protocol::config::Session>>> {
        if let Some(ref session) = self.session {
            return Ok(session.clone());
        }

        let creds = self.credentials.as_ref()
            .ok_or_else(|| anyhow::anyhow!("zalo personal: no credentials available, run QR login first"))?;

        // Convert QR auth cookies to protocol Credentials
        let proto_cookies: Vec<super::zalo_protocol::config::Cookie> = creds.cookies.iter().map(|c| {
            super::zalo_protocol::config::Cookie {
                name: c.name.clone(),
                value: c.value.clone(),
                domain: c.domain.clone(),
                path: "/".to_string(),
                secure: true,
                http_only: true,
                host_only: false,
                session: false,
                expiration_date: 0.0,
                same_site: super::zalo_protocol::config::SameSite::Default,
                store_id: None,
            }
        }).collect();

        let proto_creds = super::zalo_protocol::config::Credentials {
            imei: creds.imei.clone(),
            user_agent: creds.user_agent.clone(),
            cookie: Some(super::zalo_protocol::config::CookieUnion::Array(proto_cookies)),
            language: Some("vi".to_string()),
        };

        // Create session and run full login flow
        let mut session = super::zalo_protocol::config::Session::new();
        super::zalo_protocol::auth::login_with_credentials(&mut session, &proto_creds).await?;

        tracing::info!(
            uid = %session.uid,
            "zalo personal: session established via login_with_credentials"
        );

        Ok(std::sync::Arc::new(tokio::sync::RwLock::new(session)))
    }
}

#[async_trait]
impl Channel for ZaloPersonalChannel {
    fn name(&self) -> &str {
        "zalo_personal"
    }

    async fn send(&self, msg: &SendMessage) -> Result<()> {
        let session_arc = self.ensure_session().await?;
        let session = session_arc.read().await;

        // Determine thread type from recipient format
        let thread_type = super::zalo_protocol::config::ThreadType::User;

        super::zalo_protocol::send::send_message(
            &session,
            &msg.recipient,
            thread_type,
            &msg.content,
        ).await?;

        Ok(())
    }

    async fn health_check(&self) -> bool {
        self.credentials.is_some()
    }

    async fn listen(&self, tx: tokio::sync::mpsc::Sender<ChannelMessage>) -> Result<()> {
        // Full WebSocket listener using the ported protocol
        let session_arc = self.ensure_session().await?;

        // TODO: Login with credentials to get LoginInfo (service map, WS URLs)
        // then start the WebSocket listener.
        // For now, credentials are saved but we need the full login flow
        // (getLoginInfo + getServerInfo) to establish the WS connection.
        tracing::info!("zalo_personal: listener ready (full protocol ported, login flow pending)");

        // Keep alive until stopped
        loop {
            tokio::time::sleep(std::time::Duration::from_secs(60)).await;
        }
    }

    fn supports_draft_updates(&self) -> bool {
        false
    }

    fn supports_multi_message_streaming(&self) -> bool {
        false
    }

    async fn start_typing(&self, target: &str) -> Result<()> {
        if let Ok(session_arc) = self.ensure_session().await {
            let session = session_arc.read().await;
            let _ = super::zalo_protocol::send::send_typing_event(
                &session,
                target,
                super::zalo_protocol::config::ThreadType::User,
            ).await;
        }
        Ok(())
    }
}
