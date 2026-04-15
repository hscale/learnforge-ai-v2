//! Zalo session configuration, credentials, and cookie handling.

use reqwest::cookie::Jar;
use serde::{Deserialize, Serialize};
use std::sync::Arc;

use super::models::{LoginInfo, Settings};

// --- Constants ---

pub const DEFAULT_USER_AGENT: &str =
    "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:133.0) Gecko/20100101 Firefox/133.0";
pub const DEFAULT_LANGUAGE: &str = "vi";
pub const DEFAULT_API_TYPE: u32 = 30;
pub const DEFAULT_API_VERSION: u32 = 671;
pub const DEFAULT_COMPUTER_NAME: &str = "Web";
pub const DEFAULT_UID_SELF: &str = "0";
pub const DEFAULT_ENCRYPT_VER: &str = "v2";
pub const DEFAULT_ZCID_KEY: &str = "3FC4F0D2AB50057BCE0D90D9187A22B1";
pub const DEFAULT_BASE_URL: &str = "https://chat.zalo.me";
pub const MAX_REDIRECTS: usize = 10;

/// Thread type: DM vs group.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[repr(u8)]
pub enum ThreadType {
    User = 0,
    Group = 1,
}

/// Authenticated Zalo session state.
pub struct Session {
    pub uid: String,
    pub imei: String,
    pub user_agent: String,
    pub language: String,
    pub secret_key: String, // base64-encoded zpw_enk

    pub login_info: Option<LoginInfo>,
    pub settings: Option<Settings>,
    pub cookie_jar: Arc<Jar>,
    pub client: reqwest::Client,
}

impl Session {
    /// Create a fresh unauthenticated session.
    pub fn new() -> Self {
        let jar = Arc::new(Jar::default());
        let client = reqwest::Client::builder()
            .cookie_provider(jar.clone())
            .timeout(std::time::Duration::from_secs(60))
            .redirect(reqwest::redirect::Policy::limited(MAX_REDIRECTS))
            .build()
            .expect("failed to build reqwest client");

        Session {
            uid: String::new(),
            imei: String::new(),
            user_agent: DEFAULT_USER_AGENT.to_string(),
            language: DEFAULT_LANGUAGE.to_string(),
            secret_key: String::new(),
            login_info: None,
            settings: None,
            cookie_jar: jar,
            client,
        }
    }
}

/// Generate a Zalo-style IMEI from user agent.
/// Format: uuid-md5(userAgent)
pub fn generate_imei(user_agent: &str) -> String {
    let u = uuid::Uuid::new_v4().to_string();
    let digest = md5::compute(user_agent.as_bytes());
    format!("{}-{:x}", u, digest)
}

// --- Credentials ---

/// Zalo login credentials (IMEI + cookies + user agent).
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Credentials {
    pub imei: String,
    pub cookie: Option<CookieUnion>,
    #[serde(rename = "userAgent")]
    pub user_agent: String,
    pub language: Option<String>,
}

impl Credentials {
    pub fn is_valid(&self) -> bool {
        !self.imei.is_empty()
            && !self.user_agent.is_empty()
            && self.cookie.as_ref().map_or(true, |c| c.is_valid())
    }
}

// --- Cookie types ---

/// SameSite cookie attribute.
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
#[serde(rename_all = "lowercase")]
pub enum SameSite {
    #[default]
    #[serde(rename = "")]
    Default,
    Lax,
    Strict,
    None,
}

/// A Zalo authentication cookie.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Cookie {
    pub domain: String,
    pub expiration_date: f64,
    pub host_only: bool,
    pub http_only: bool,
    pub name: String,
    pub path: String,
    pub same_site: SameSite,
    pub secure: bool,
    pub session: bool,
    #[serde(skip_serializing_if = "Option::is_none")]
    pub store_id: Option<String>,
    pub value: String,
}

/// J2Cookie format.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct J2Cookie {
    pub url: String,
    pub cookies: Vec<Cookie>,
}

/// Cookie union: can be a plain array or J2Cookie format.
#[derive(Debug, Clone)]
pub enum CookieUnion {
    Array(Vec<Cookie>),
    J2(J2Cookie),
}

impl CookieUnion {
    pub fn is_valid(&self) -> bool {
        match self {
            CookieUnion::Array(arr) => !arr.is_empty(),
            CookieUnion::J2(j) => !j.cookies.is_empty(),
        }
    }

    pub fn get_cookies(&self) -> &[Cookie] {
        match self {
            CookieUnion::Array(arr) => arr,
            CookieUnion::J2(j) => &j.cookies,
        }
    }

    /// Populate a reqwest cookie jar from the stored cookies.
    /// Each cookie is set as host-only (no Domain attribute) on its target URL.
    /// This ensures reqwest sends cookies to the exact host.
    pub fn build_cookie_jar(&self, jar: &Jar) {
        let cookies = self.get_cookies();

        for c in cookies {
            let domain = c.domain.strip_prefix('.').unwrap_or(&c.domain);
            // Set as host-only cookie (no Domain= attribute) — reqwest sends
            // these to the exact URL host, avoiding domain matching issues.
            let cookie_str = format!("{}={}; Path=/; Secure; HttpOnly", c.name, c.value);
            if let Ok(domain_url) = format!("https://{}", domain).parse::<reqwest::Url>() {
                jar.add_cookie_str(&cookie_str, &domain_url);
            }
        }
    }
}

impl Serialize for CookieUnion {
    fn serialize<S: serde::Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        match self {
            CookieUnion::Array(arr) => arr.serialize(serializer),
            CookieUnion::J2(j) => j.serialize(serializer),
        }
    }
}

impl<'de> Deserialize<'de> for CookieUnion {
    fn deserialize<D: serde::Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        let value = serde_json::Value::deserialize(deserializer)?;
        match &value {
            serde_json::Value::Array(_) => {
                let arr: Vec<Cookie> =
                    serde_json::from_value(value).map_err(serde::de::Error::custom)?;
                Ok(CookieUnion::Array(arr))
            }
            serde_json::Value::Object(_) => {
                let j: J2Cookie =
                    serde_json::from_value(value).map_err(serde::de::Error::custom)?;
                Ok(CookieUnion::J2(j))
            }
            serde_json::Value::Null => Ok(CookieUnion::Array(vec![])),
            _ => Err(serde::de::Error::custom("expected array, object, or null")),
        }
    }
}
