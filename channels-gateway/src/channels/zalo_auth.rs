//! Zalo Personal QR-code authentication flow.
//!
//! Reverse-engineered protocol based on zcago/goclaw Go implementation.
//! Flow: load login page → get version → generate QR → poll waiting-scan →
//! poll waiting-confirm → check session → get user info → extract cookies.

use anyhow::{bail, Result};
use reqwest::cookie::Jar;
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::sync::Arc;
use tokio::sync::RwLock;
use tracing::{debug, info, warn};
use uuid::Uuid;

const ZALO_ID_URL: &str = "https://id.zalo.me/account?continue=https%3A%2F%2Fzalo.me%2Fpc";
const ZALO_QR_LOGIN_INFO: &str = "https://id.zalo.me/account/logininfo";
const ZALO_QR_VERIFY_CLIENT: &str = "https://id.zalo.me/account/verify-client";
const ZALO_QR_GENERATE: &str = "https://id.zalo.me/account/authen/qr/generate";
const ZALO_QR_WAITING_SCAN: &str = "https://id.zalo.me/account/authen/qr/waiting-scan";
const ZALO_QR_WAITING_CONFIRM: &str = "https://id.zalo.me/account/authen/qr/waiting-confirm";
const ZALO_CHECK_SESSION: &str =
    "https://id.zalo.me/account/checksession?continue=https%3A%2F%2Fchat.zalo.me%2Findex.html";
const ZALO_USER_INFO: &str = "https://jr.chat.zalo.me/jr/userinfo";

const DEFAULT_USER_AGENT: &str =
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0";

// ─── Public types ────────────────────────────────────────

/// Credentials saved after successful QR login.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ZaloCredentials {
    pub imei: String,
    pub user_agent: String,
    pub cookies: Vec<ZaloCookie>,
    pub user_id: Option<String>,
    pub display_name: Option<String>,
}

/// A single cookie extracted from the HTTP client jar.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ZaloCookie {
    pub name: String,
    pub value: String,
    pub domain: String,
}

/// QR auth session state returned to the frontend.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QRAuthSession {
    pub session_id: String,
    pub status: QRAuthStatus,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub qr_code_base64: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub credentials: Option<ZaloCredentials>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub error: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub display_name: Option<String>,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub avatar: Option<String>,
}

/// State machine for QR auth flow.
#[derive(Debug, Clone, Serialize, Deserialize, PartialEq)]
#[serde(rename_all = "snake_case")]
pub enum QRAuthStatus {
    /// QR code generated, waiting for user to scan.
    WaitingScan,
    /// User scanned, waiting for confirmation tap.
    WaitingConfirm,
    /// Login successful, credentials available.
    Success,
    /// Login failed or expired.
    Failed,
}

// ─── Internal session data (not exposed) ─────────────────

/// Per-session data including the HTTP client with cookie jar.
struct SessionData {
    client: reqwest::Client,
    cookie_jar: Arc<Jar>,
    imei: String,
    user_agent: String,
    version: String,
    qr_code: String, // the "code" field from QR generate response
    session: QRAuthSession,
}

// ─── Zalo API response types ─────────────────────────────

#[derive(Debug, Deserialize)]
struct ZaloResponse<T> {
    error_code: i32,
    #[serde(default)]
    error_message: Option<String>,
    #[serde(default)]
    data: Option<T>,
}

#[derive(Debug, Default, Deserialize)]
struct QRGeneratedData {
    #[serde(default)]
    code: String,
    #[serde(default)]
    image: String, // base64 PNG with data URI prefix
}

#[derive(Debug, Default, Deserialize)]
struct QRScannedData {
    #[serde(default)]
    avatar: Option<String>,
    #[serde(default)]
    display_name: Option<String>,
}

#[derive(Debug, Default, Deserialize)]
struct QRUserInfo {
    #[serde(default)]
    logged: bool,
    #[serde(default)]
    info: Option<UserInfoInner>,
}

#[derive(Debug, Default, Deserialize)]
struct UserInfoInner {
    #[serde(default)]
    name: Option<String>,
    #[serde(default)]
    avatar: Option<String>,
}

// ─── ZaloAuthManager ─────────────────────────────────────

/// Manages active QR auth sessions with persistent HTTP clients.
pub struct ZaloAuthManager {
    sessions: RwLock<HashMap<String, SessionData>>,
}

impl ZaloAuthManager {
    pub fn new() -> Self {
        Self {
            sessions: RwLock::new(HashMap::new()),
        }
    }

    /// Start a new QR auth session.
    /// Returns session info with QR code base64 PNG for display.
    pub async fn start_qr_auth(&self) -> Result<QRAuthSession> {
        let session_id = Uuid::new_v4().to_string();

        // Generate IMEI (device fingerprint) — MD5 of random UUID.
        let imei = format!("{:x}", md5::compute(Uuid::new_v4().to_string().as_bytes()));
        let user_agent = DEFAULT_USER_AGENT.to_string();

        // Create HTTP client with shared cookie jar.
        let cookie_jar = Arc::new(Jar::default());
        let client = reqwest::Client::builder()
            .cookie_provider(cookie_jar.clone())
            .user_agent(&user_agent)
            .build()?;

        // Step 1: Load login page to get cookies and extract JS version.
        info!(session_id = %session_id, "zalo_auth: loading login page");
        let page_html = client.get(ZALO_ID_URL).send().await?.text().await?;

        let version = extract_js_version(&page_html).unwrap_or_else(|| {
            warn!("zalo_auth: could not extract JS version from login page, using fallback");
            "1.0.0".to_string()
        });
        debug!(session_id = %session_id, version = %version, "zalo_auth: extracted JS version");

        // Step 2: Hit logininfo + verify-client (sets cookies, like Go impl).
        let form_base = [
            ("v", version.as_str()),
            ("continue", "https://zalo.me/pc"),
        ];

        let _ = client
            .post(ZALO_QR_LOGIN_INFO)
            .form(&form_base)
            .send()
            .await;

        let _ = client
            .post(ZALO_QR_VERIFY_CLIENT)
            .form(&[
                ("v", version.as_str()),
                ("type", "device"),
                ("continue", "https://zalo.me/pc"),
            ])
            .send()
            .await;

        // Step 3: Generate QR code.
        info!(session_id = %session_id, "zalo_auth: generating QR code");
        let qr_resp = client
            .post(ZALO_QR_GENERATE)
            .header("Content-Type", "application/x-www-form-urlencoded")
            .header("Sec-Fetch-Dest", "empty")
            .header("Sec-Fetch-Mode", "cors")
            .header("Sec-Fetch-Site", "same-origin")
            .header(
                "Referer",
                "https://id.zalo.me/account?continue=https%3A%2F%2Fzalo.me%2Fpc",
            )
            .form(&form_base)
            .send()
            .await?;

        let qr_body: ZaloResponse<QRGeneratedData> = qr_resp.json().await?;

        let qr_data = match qr_body.data {
            Some(d) if !d.image.is_empty() && !d.code.is_empty() => d,
            _ => bail!(
                "zalo_auth: failed to generate QR code (error_code={}, msg={:?})",
                qr_body.error_code,
                qr_body.error_message
            ),
        };

        // Strip data URI prefix if present, return raw base64 PNG.
        let qr_base64 = qr_data
            .image
            .strip_prefix("data:image/png;base64,")
            .unwrap_or(&qr_data.image)
            .to_string();

        let session = QRAuthSession {
            session_id: session_id.clone(),
            status: QRAuthStatus::WaitingScan,
            qr_code_base64: Some(qr_base64),
            credentials: None,
            error: None,
            display_name: None,
            avatar: None,
        };

        let data = SessionData {
            client,
            cookie_jar,
            imei,
            user_agent,
            version,
            qr_code: qr_data.code,
            session: session.clone(),
        };

        self.sessions.write().await.insert(session_id, data);

        Ok(session)
    }

    /// Poll and advance the QR auth state machine.
    /// Call repeatedly from the frontend until status is `success` or `failed`.
    pub async fn poll_status(&self, session_id: &str) -> Result<QRAuthSession> {
        // Read current status.
        let current_status = {
            let sessions = self.sessions.read().await;
            let data = sessions
                .get(session_id)
                .ok_or_else(|| anyhow::anyhow!("session not found: {}", session_id))?;
            data.session.status.clone()
        };

        match current_status {
            QRAuthStatus::WaitingScan => self.poll_waiting_scan(session_id).await,
            QRAuthStatus::WaitingConfirm => self.poll_waiting_confirm(session_id).await,
            QRAuthStatus::Success | QRAuthStatus::Failed => {
                // Terminal states — just return current session.
                let sessions = self.sessions.read().await;
                Ok(sessions.get(session_id).unwrap().session.clone())
            }
        }
    }

    /// Get current session state without advancing.
    pub async fn get_session(&self, session_id: &str) -> Option<QRAuthSession> {
        self.sessions
            .read()
            .await
            .get(session_id)
            .map(|d| d.session.clone())
    }

    /// Clean up expired/completed sessions.
    pub async fn cleanup_session(&self, session_id: &str) {
        self.sessions.write().await.remove(session_id);
    }

    // ─── Internal poll helpers ───────────────────────────

    async fn poll_waiting_scan(&self, session_id: &str) -> Result<QRAuthSession> {
        // Extract what we need under a read lock.
        let (client, version, code) = {
            let sessions = self.sessions.read().await;
            let data = sessions
                .get(session_id)
                .ok_or_else(|| anyhow::anyhow!("session not found"))?;
            (
                data.client.clone(),
                data.version.clone(),
                data.qr_code.clone(),
            )
        };

        // Use a short timeout — Zalo's waiting-scan is a long-poll endpoint
        // that blocks for 30-60s. We don't want to block the HTTP handler.
        // Each frontend poll makes one attempt; if it times out, we return
        // the current state unchanged.
        let resp = tokio::time::timeout(
            std::time::Duration::from_secs(8),
            client
                .post(ZALO_QR_WAITING_SCAN)
                .header("Content-Type", "application/x-www-form-urlencoded")
                .header("Sec-Fetch-Dest", "empty")
                .header("Sec-Fetch-Mode", "cors")
                .header("Sec-Fetch-Site", "same-origin")
                .header(
                    "Referer",
                    "https://id.zalo.me/account?continue=https%3A%2F%2Fzalo.me%2Fpc",
                )
                .form(&[
                    ("v", version.as_str()),
                    ("code", code.as_str()),
                    ("continue", "https://zalo.me/pc"),
                ])
                .send(),
        )
        .await;

        // If timed out, return current state — still waiting for scan
        let resp = match resp {
            Ok(Ok(r)) => r,
            Ok(Err(e)) => {
                debug!(session_id = %session_id, error = %e, "zalo_auth: waiting-scan request failed");
                let sessions = self.sessions.read().await;
                return Ok(sessions.get(session_id).unwrap().session.clone());
            }
            Err(_) => {
                // Timeout — normal for long-poll, just return current state
                debug!(session_id = %session_id, "zalo_auth: waiting-scan timed out, still waiting");
                let sessions = self.sessions.read().await;
                return Ok(sessions.get(session_id).unwrap().session.clone());
            }
        };

        let body: ZaloResponse<QRScannedData> = resp.json().await?;

        let mut sessions = self.sessions.write().await;
        let data = sessions
            .get_mut(session_id)
            .ok_or_else(|| anyhow::anyhow!("session not found"))?;

        if body.error_code == 8 {
            // Not scanned yet — stay in waiting_scan.
            debug!(session_id = %session_id, "zalo_auth: still waiting for scan");
            return Ok(data.session.clone());
        }

        if body.error_code != 0 {
            data.session.status = QRAuthStatus::Failed;
            data.session.error = Some(format!(
                "scan error code {}: {}",
                body.error_code,
                body.error_message.unwrap_or_default()
            ));
            return Ok(data.session.clone());
        }

        // Scanned! Move to waiting_confirm.
        info!(session_id = %session_id, "zalo_auth: QR scanned, waiting for confirm");
        data.session.status = QRAuthStatus::WaitingConfirm;
        if let Some(ref scanned) = body.data {
            data.session.display_name = scanned.display_name.clone();
            data.session.avatar = scanned.avatar.clone();
        }

        Ok(data.session.clone())
    }

    async fn poll_waiting_confirm(&self, session_id: &str) -> Result<QRAuthSession> {
        let (client, version, code) = {
            let sessions = self.sessions.read().await;
            let data = sessions
                .get(session_id)
                .ok_or_else(|| anyhow::anyhow!("session not found"))?;
            (
                data.client.clone(),
                data.version.clone(),
                data.qr_code.clone(),
            )
        };

        // Short timeout for long-poll endpoint
        let resp = tokio::time::timeout(
            std::time::Duration::from_secs(8),
            client
                .post(ZALO_QR_WAITING_CONFIRM)
                .header("Content-Type", "application/x-www-form-urlencoded")
                .header("Sec-Fetch-Dest", "empty")
                .header("Sec-Fetch-Mode", "cors")
                .header("Sec-Fetch-Site", "same-origin")
                .header(
                    "Referer",
                    "https://id.zalo.me/account?continue=https%3A%2F%2Fzalo.me%2Fpc",
                )
                .form(&[
                    ("v", version.as_str()),
                    ("code", code.as_str()),
                    ("gToken", ""),
                    ("gAction", "CONFIRM_QR"),
                    ("continue", "https://zalo.me/pc"),
                ])
                .send(),
        )
        .await;

        let resp = match resp {
            Ok(Ok(r)) => r,
            Ok(Err(e)) => {
                debug!(session_id = %session_id, error = %e, "zalo_auth: waiting-confirm request failed");
                let sessions = self.sessions.read().await;
                return Ok(sessions.get(session_id).unwrap().session.clone());
            }
            Err(_) => {
                debug!(session_id = %session_id, "zalo_auth: waiting-confirm timed out, still waiting");
                let sessions = self.sessions.read().await;
                return Ok(sessions.get(session_id).unwrap().session.clone());
            }
        };

        let body: ZaloResponse<serde_json::Value> = resp.json().await?;

        if body.error_code == 8 {
            // Not confirmed yet — stay in waiting_confirm.
            let sessions = self.sessions.read().await;
            let data = sessions
                .get(session_id)
                .ok_or_else(|| anyhow::anyhow!("session not found"))?;
            debug!(session_id = %session_id, "zalo_auth: still waiting for confirm");
            return Ok(data.session.clone());
        }

        let mut sessions = self.sessions.write().await;
        let data = sessions
            .get_mut(session_id)
            .ok_or_else(|| anyhow::anyhow!("session not found"))?;

        if body.error_code == -13 {
            data.session.status = QRAuthStatus::Failed;
            data.session.error = Some("QR login declined by user".to_string());
            return Ok(data.session.clone());
        }

        if body.error_code != 0 {
            data.session.status = QRAuthStatus::Failed;
            data.session.error = Some(format!(
                "confirm error code {}: {}",
                body.error_code,
                body.error_message.unwrap_or_default()
            ));
            return Ok(data.session.clone());
        }

        // Confirmed! Now check session + get user info.
        info!(session_id = %session_id, "zalo_auth: QR confirmed, checking session");

        // Check session — follows redirects, sets more cookies.
        let check_resp = data
            .client
            .get(ZALO_CHECK_SESSION)
            .header(
                "Referer",
                "https://id.zalo.me/account?continue=https%3A%2F%2Fzalo.me%2Fpc",
            )
            .send()
            .await;

        if let Err(e) = check_resp {
            warn!(session_id = %session_id, error = %e, "zalo_auth: check session failed");
            // Non-fatal — continue to get user info anyway.
        }

        // Get user info.
        let user_info_resp = data
            .client
            .get(ZALO_USER_INFO)
            .header("Referer", "https://chat.zalo.me/")
            .send()
            .await;

        let (user_id, display_name) = match user_info_resp {
            Ok(resp) => {
                let info: Result<ZaloResponse<QRUserInfo>, _> = resp.json().await;
                match info {
                    Ok(body) => {
                        if let Some(ref ui) = body.data {
                            if !ui.logged {
                                warn!(session_id = %session_id, "zalo_auth: user info says not logged in");
                            }
                            let name = ui.info.as_ref().and_then(|i| i.name.clone());
                            (None, name) // Zalo user info doesn't return uid here
                        } else {
                            (None, None)
                        }
                    }
                    Err(e) => {
                        warn!(session_id = %session_id, error = %e, "zalo_auth: parse user info failed");
                        (None, None)
                    }
                }
            }
            Err(e) => {
                warn!(session_id = %session_id, error = %e, "zalo_auth: get user info failed");
                (None, None)
            }
        };

        // Extract cookies from jar.
        let cookies = extract_cookies_from_jar(&data.cookie_jar);

        let display = display_name.or_else(|| data.session.display_name.clone());

        let credentials = ZaloCredentials {
            imei: data.imei.clone(),
            user_agent: data.user_agent.clone(),
            cookies,
            user_id,
            display_name: display.clone(),
        };

        data.session.status = QRAuthStatus::Success;
        data.session.credentials = Some(credentials);
        data.session.display_name = display;
        // Clear QR code from response (no longer needed).
        data.session.qr_code_base64 = None;

        info!(session_id = %session_id, "zalo_auth: QR login successful");
        Ok(data.session.clone())
    }
}

// ─── Helpers ─────────────────────────────────────────────

/// Extract JS version from the Zalo login page HTML.
/// Looks for: `https://stc-zlogin.zdn.vn/main-<VERSION>.js`
fn extract_js_version(html: &str) -> Option<String> {
    let re = regex::Regex::new(r"https://stc-zlogin\.zdn\.vn/main-([\d.]+)\.js").ok()?;
    re.captures(html)
        .and_then(|caps| caps.get(1))
        .map(|m| m.as_str().to_string())
}

/// Extract cookies from the reqwest cookie jar for known Zalo domains.
fn extract_cookies_from_jar(jar: &Jar) -> Vec<ZaloCookie> {
    use reqwest::cookie::CookieStore;

    let domains = [
        "https://id.zalo.me",
        "https://chat.zalo.me",
        "https://zalo.me",
        "https://jr.chat.zalo.me",
        "https://wpa.chat.zalo.me",
    ];

    let mut cookies = Vec::new();
    for domain_str in &domains {
        if let Ok(url) = domain_str.parse::<url::Url>() {
            // CookieStore::cookies() returns Option<HeaderValue> — a single
            // "Cookie" header like "name1=val1; name2=val2".
            if let Some(header_value) = jar.cookies(&url) {
                let header_str = header_value.to_str().unwrap_or("");
                let domain = url.host_str().unwrap_or("").to_string();
                for pair in header_str.split("; ") {
                    if let Some((name, value)) = pair.split_once('=') {
                        cookies.push(ZaloCookie {
                            name: name.to_string(),
                            value: value.to_string(),
                            domain: domain.clone(),
                        });
                    }
                }
            }
        }
    }

    // Deduplicate by (name, domain).
    cookies.sort_by(|a, b| (&a.name, &a.domain).cmp(&(&b.name, &b.domain)));
    cookies.dedup_by(|a, b| a.name == b.name && a.domain == b.domain);

    cookies
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_extract_js_version() {
        let html = r#"<script src="https://stc-zlogin.zdn.vn/main-1.47.3.js"></script>"#;
        assert_eq!(extract_js_version(html), Some("1.47.3".to_string()));
    }

    #[test]
    fn test_extract_js_version_missing() {
        let html = "<html><body>no version here</body></html>";
        assert_eq!(extract_js_version(html), None);
    }
}
