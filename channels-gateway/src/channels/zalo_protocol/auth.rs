//! Zalo cookie-based re-login: fetch login info + server info, seed cookies.

use anyhow::{bail, Result};
use reqwest::Url;
use std::collections::HashSet;

use super::client::{default_headers, get_encrypt_param, make_url};
use super::config::*;
use super::crypto::decode_aes_cbc;
use super::models::{LoginInfo, Response, ServerInfo};

/// Perform cookie-based re-login using saved credentials.
///
/// 1. Sets session IMEI, UserAgent, Language from credentials.
/// 2. Seeds the cookie jar from credentials.
/// 3. Fetches login info (encrypted) and server info concurrently.
/// 4. Seeds cookies for all service-map subdomains.
/// 5. Stores LoginInfo and Settings in the session.
pub async fn login_with_credentials(sess: &mut Session, cred: &Credentials) -> Result<()> {
    if !cred.is_valid() {
        bail!("zalo_personal: invalid credentials");
    }

    // Apply credentials to session
    sess.imei = cred.imei.clone();
    sess.user_agent = cred.user_agent.clone();
    sess.language = cred
        .language
        .as_deref()
        .filter(|l| !l.is_empty())
        .unwrap_or(DEFAULT_LANGUAGE)
        .to_string();

    // Seed cookie jar from credentials
    if let Some(cookie) = &cred.cookie {
        if cookie.is_valid() {
            cookie.build_cookie_jar(&sess.cookie_jar);
        }
    }

    // Fetch login info and server info concurrently
    let (login_result, server_result) = tokio::join!(
        fetch_login_info(sess),
        fetch_server_info(sess),
    );

    let login_info = login_result.map_err(|e| anyhow::anyhow!("zalo_personal: login: {}", e))?;
    let server_info =
        server_result.map_err(|e| anyhow::anyhow!("zalo_personal: server info: {}", e))?;

    // Store results in session
    sess.uid = login_info.uid.clone();
    sess.secret_key = login_info.zpw_enk.clone();
    sess.settings = server_info.settings.clone();
    sess.login_info = Some(login_info);

    // Seed cookies for every service-map host so API calls to subdomains carry zpw_sek.
    // reqwest's cookie jar does not propagate cookies across subdomains.
    if let Some(cookie) = &cred.cookie {
        if cookie.is_valid() {
            seed_service_map_cookies(sess, cookie);
        }
    }

    Ok(())
}

/// Seed the session cookie jar for every distinct host in the service map.
fn seed_service_map_cookies(sess: &Session, cookie: &CookieUnion) {
    let login_info = match &sess.login_info {
        Some(li) => li,
        None => return,
    };

    let sm = &login_info.zpw_service_map_v3;
    let all_urls: Vec<&String> = sm
        .chat
        .iter()
        .chain(sm.group.iter())
        .chain(sm.file.iter())
        .chain(sm.profile.iter())
        .chain(sm.group_poll.iter())
        .collect();

    let mut seen = HashSet::new();
    for raw in all_urls {
        if raw.is_empty() {
            continue;
        }
        let parsed = match Url::parse(raw) {
            Ok(u) => u,
            Err(_) => continue,
        };
        let host = match parsed.host_str() {
            Some(h) => h,
            None => continue,
        };
        let origin = format!("{}://{}", parsed.scheme(), host);
        if !seen.insert(origin.clone()) {
            continue;
        }

        // Seed cookies for this service-map host
        let target_url: Url = match origin.parse() {
            Ok(u) => u,
            Err(_) => continue,
        };
        let cookies = cookie.get_cookies();
        for c in cookies {
            let domain = c.domain.strip_prefix('.').unwrap_or(&c.domain);
            let cookie_str = format!(
                "{}={}; Domain={}; Path={}",
                c.name, c.value, domain, c.path
            );
            sess.cookie_jar.add_cookie_str(&cookie_str, &target_url);
        }
    }
}

/// Fetch and decrypt login info from Zalo API.
async fn fetch_login_info(sess: &Session) -> Result<LoginInfo> {
    let (mut params, enk) = get_encrypt_param(sess, "getlogininfo")?;
    params.insert("nretry".to_string(), "0".to_string());

    let query_pairs: Vec<(&str, String)> = params
        .iter()
        .map(|(k, v)| (k.as_str(), v.clone()))
        .collect();
    let url = make_url(
        sess,
        "https://wpa.chat.zalo.me/api/login/getLoginInfo",
        Some(&query_pairs),
        true,
    );

    let mut headers = default_headers(sess);
    // Manually inject cookies into the request header — reqwest's cookie jar
    // has subdomain matching issues that prevent cookies from being sent.
    let cookie_header = build_cookie_header_for(sess, "https://wpa.chat.zalo.me");
    if !cookie_header.is_empty() {
        if let Ok(val) = cookie_header.parse() {
            headers.insert("cookie", val);
        }
    }
    tracing::debug!(cookie_count = cookie_header.matches('=').count(), url = %url, "zalo login_info request");
    let resp = sess.client.get(&url).headers(headers).send().await?;
    let status = resp.status();
    let body_text = resp.text().await?;
    let preview: String = body_text.chars().take(300).collect();
    tracing::debug!(status = %status, body_len = body_text.len(), body_preview = %preview, "zalo login_info raw response");
    let base: Response<Option<String>> = serde_json::from_str(&body_text)
        .map_err(|e| {
            let err_preview: String = body_text.chars().take(200).collect();
            anyhow::anyhow!("error decoding response body: {} (body: {})", e, err_preview)
        })?;

    let data = match base.data {
        Some(d) => d,
        None => bail!("no encrypted data in response"),
    };

    // Decrypt response
    let unescaped = urlencoding::decode(&data)?;
    let plain = decode_aes_cbc(enk.as_bytes(), &unescaped)?;

    let obj: Response<LoginInfo> = serde_json::from_slice(&plain)?;
    Ok(obj.data)
}

/// Fetch server info (unencrypted) from Zalo API.
async fn fetch_server_info(sess: &Session) -> Result<ServerInfo> {
    let (params, _enk) = get_encrypt_param(sess, "getserverinfo")?;

    // For getserverinfo, only pass signkey + basic params (no encrypted body)
    let signkey = params.get("signkey").cloned().unwrap_or_default();
    let si_params: Vec<(&str, String)> = vec![
        ("signkey", signkey),
        ("imei", sess.imei.clone()),
        ("type", DEFAULT_API_TYPE.to_string()),
        ("client_version", DEFAULT_API_VERSION.to_string()),
        ("computer_name", DEFAULT_COMPUTER_NAME.to_string()),
    ];

    let url = make_url(
        sess,
        "https://wpa.chat.zalo.me/api/login/getServerInfo",
        Some(&si_params),
        false,
    );

    let headers = default_headers(sess);
    let resp = sess.client.get(&url).headers(headers).send().await?;
    let status = resp.status();
    let body_text = resp.text().await?;
    tracing::debug!(status = %status, body_len = body_text.len(), "zalo server_info raw response");

    #[derive(serde::Deserialize)]
    struct Wrapper {
        data: Option<ServerInfo>,
    }
    let result: Wrapper = serde_json::from_str(&body_text)
        .map_err(|e| {
            let err_preview: String = body_text.chars().take(200).collect();
            anyhow::anyhow!("server_info decode: {} (body: {})", e, err_preview)
        })?;
    result
        .data
        .ok_or_else(|| anyhow::anyhow!("no server info in response"))
}

/// Build a Cookie header string by reading cookies from the session's jar
/// for a specific URL. Works around reqwest's jar not auto-sending cookies
/// on some requests.
pub fn build_cookie_header_for(sess: &Session, url_str: &str) -> String {
    use reqwest::cookie::CookieStore;
    let url: reqwest::Url = match url_str.parse() {
        Ok(u) => u,
        Err(_) => return String::new(),
    };
    match sess.cookie_jar.cookies(&url) {
        Some(header_value) => header_value.to_str().unwrap_or("").to_string(),
        None => String::new(),
    }
}
