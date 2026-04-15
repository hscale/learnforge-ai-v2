//! Fetch friends/contacts from the authenticated Zalo account.

use anyhow::{bail, Result};
use serde::{Deserialize, Serialize};

use super::client::*;
use super::models::Response;

/// A friend/contact record.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct FriendInfo {
    #[serde(rename = "userId")]
    pub user_id: String,
    #[serde(rename = "displayName")]
    pub display_name: String,
    #[serde(rename = "zaloName", default)]
    pub zalo_name: String,
    #[serde(default)]
    pub avatar: String,
}

/// Fetch the authenticated user's friend list from Zalo.
pub async fn fetch_friends(sess: &super::config::Session) -> Result<Vec<FriendInfo>> {
    let base_url = super::send::get_service_url(sess, "profile")?;

    let payload = serde_json::json!({
        "page": 1,
        "count": 20000,
        "incInvalid": 1,
        "avatar_size": 120,
        "actiontime": 0,
        "imei": &sess.imei,
    });

    let enc_data = encrypt_payload(sess, &payload)?;
    let req_url = make_url(
        sess,
        &format!("{}/api/social/friend/getfriends", base_url),
        Some(&[("params", enc_data.clone())]),
        true,
    );

    let mut headers = default_headers(sess);

    // Manually inject cookies for the profile service host
    let cookie_header = super::auth::build_cookie_header_for(sess, &base_url);
    if !cookie_header.is_empty() {
        if let Ok(val) = cookie_header.parse() {
            headers.insert("cookie", val);
        }
    }

    tracing::debug!(
        req_url = %req_url,
        cookie_count = cookie_header.matches('=').count(),
        "zalo fetch_friends request"
    );

    let resp = sess
        .client
        .get(&req_url)
        .headers(headers)
        .send()
        .await?;

    let resp_text = resp.text().await?;
    tracing::debug!(
        body_len = resp_text.len(),
        body_preview = %resp_text.chars().take(200).collect::<String>(),
        "zalo fetch_friends response"
    );

    let envelope: Response<Option<String>> = serde_json::from_str(&resp_text)?;
    if envelope.error_code != 0 {
        bail!(
            "zalo_personal: friends error code {}: {}",
            envelope.error_code,
            envelope.error_message
        );
    }

    let data = match envelope.data {
        Some(d) => d,
        None => bail!("zalo_personal: empty friends data"),
    };

    let plain = decrypt_data_field(sess, &data)?;

    let friends: Vec<FriendInfo> = serde_json::from_slice(&plain)?;
    Ok(friends)
}
