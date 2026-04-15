//! Zalo API response types and server configuration models.

use serde::{Deserialize, Serialize};
use std::collections::HashMap;

/// Base64-encoded secret key from Zalo login.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SecretKey(pub String);

impl SecretKey {
    pub fn bytes(&self) -> Option<Vec<u8>> {
        use base64::{engine::general_purpose::STANDARD, Engine};
        STANDARD.decode(&self.0).ok()
    }
}

/// LoginInfo from getLoginInfo response (AES-CBC encrypted).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct LoginInfo {
    pub uid: String,
    pub zpw_enk: String,
    #[serde(default)]
    pub zpw_ws: Vec<String>,
    #[serde(default)]
    pub zpw_service_map_v3: ZpwServiceMapV3,
}

/// Zalo service endpoint URLs.
#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct ZpwServiceMapV3 {
    #[serde(default)]
    pub chat: Vec<String>,
    #[serde(default)]
    pub group: Vec<String>,
    #[serde(default)]
    pub file: Vec<String>,
    #[serde(default)]
    pub profile: Vec<String>,
    #[serde(default)]
    pub group_poll: Vec<String>,
}

/// ServerInfo from getServerInfo response.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ServerInfo {
    // Zalo has a typo: "setttings" (3 t's) vs "settings" — handled by custom deserializer
    #[serde(alias = "setttings")]
    pub settings: Option<Settings>,
}

/// Server-provided configuration.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Settings {
    pub features: Features,
    pub keepalive: KeepaliveSettings,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Features {
    pub socket: SocketSettings,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SocketSettings {
    pub ping_interval: i64,
    #[serde(default)]
    pub retries: HashMap<String, SocketRetryConfig>,
    #[serde(default, alias = "close_and_retry_codes")]
    pub close_and_retry: Vec<i32>,
    #[serde(default)]
    pub rotate_error_codes: Vec<i32>,
}

/// Retry config per close code. `times` can be a single int or array in JSON.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct SocketRetryConfig {
    pub max: Option<i32>,
    #[serde(deserialize_with = "deserialize_one_or_many")]
    pub times: Vec<i32>,
}

/// Deserialize a JSON value that is either a single int or an array of ints.
fn deserialize_one_or_many<'de, D>(deserializer: D) -> Result<Vec<i32>, D::Error>
where
    D: serde::Deserializer<'de>,
{
    let value = serde_json::Value::deserialize(deserializer)?;
    match value {
        serde_json::Value::Array(arr) => arr
            .into_iter()
            .map(|v| {
                v.as_i64()
                    .map(|n| n as i32)
                    .ok_or_else(|| serde::de::Error::custom("expected integer in array"))
            })
            .collect(),
        serde_json::Value::Number(n) => Ok(vec![n.as_i64().unwrap_or(0) as i32]),
        _ => Err(serde::de::Error::custom("expected int or array of ints")),
    }
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct KeepaliveSettings {
    #[serde(default, alias = "alway_keepalive")]
    pub always_keepalive: u32,
    #[serde(default)]
    pub keepalive_duration: u32,
}

// --- Zalo API response types ---

/// Generic Zalo API response envelope.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Response<T> {
    pub error_code: i32,
    #[serde(default)]
    pub error_message: String,
    pub data: T,
}

/// QR code generation response data.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QRGeneratedData {
    pub code: String,
    pub image: String, // base64-encoded PNG with data URI prefix
}

/// QR waiting-scan response data.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QRScannedData {
    pub avatar: String,
    pub display_name: String,
}

/// QR getUserInfo response data.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct QRUserInfo {
    pub logged: bool,
    pub info: UserInfo,
}

/// Basic Zalo user info.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct UserInfo {
    pub name: String,
    pub avatar: String,
}
