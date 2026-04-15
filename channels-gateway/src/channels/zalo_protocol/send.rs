//! Send text messages and typing indicators via the Zalo Personal API.

use anyhow::{bail, Result};

use super::client::*;
use super::config::*;
use super::models::Response;

/// Send a text message to a user or group.
/// Returns the message ID on success.
pub async fn send_message(
    sess: &Session,
    thread_id: &str,
    thread_type: ThreadType,
    text: &str,
) -> Result<String> {
    if text.is_empty() {
        bail!("zalo_personal: message text cannot be empty");
    }

    let (service_key, api_path) = match thread_type {
        ThreadType::User => ("chat", "/api/message/sms"),
        ThreadType::Group => ("group", "/api/group/sendmsg"),
    };

    let base_url = get_service_url(sess, service_key)?;

    let ts = chrono::Utc::now().timestamp_millis();
    let mut payload = serde_json::json!({
        "message": text,
        "clientId": ts,
        "ttl": 0,
    });
    match thread_type {
        ThreadType::Group => {
            payload["grid"] = serde_json::json!(thread_id);
            payload["visibility"] = serde_json::json!(0);
        }
        ThreadType::User => {
            payload["toid"] = serde_json::json!(thread_id);
            payload["imei"] = serde_json::json!(&sess.imei);
        }
    }

    let enc_data = encrypt_payload(sess, &payload)?;
    let send_url = make_url(
        sess,
        &format!("{}{}", base_url, api_path),
        Some(&[("nretry", "0".to_string())]),
        true,
    );

    let form_body = build_form_body(&[("params", &enc_data)]);
    let mut headers = default_headers(sess);

    // Manually inject cookies for the chat service host
    let cookie_header = super::auth::build_cookie_header_for(sess, &base_url);
    if !cookie_header.is_empty() {
        if let Ok(val) = cookie_header.parse() {
            headers.insert("cookie", val);
        }
    }

    tracing::debug!(
        send_url = %send_url,
        cookie_count = cookie_header.matches('=').count(),
        thread_id = %thread_id,
        "zalo send_message request"
    );

    let resp = sess
        .client
        .post(&send_url)
        .headers(headers)
        .body(form_body)
        .send()
        .await?;

    let resp_text = resp.text().await?;
    tracing::debug!(body_len = resp_text.len(), body_preview = %resp_text.chars().take(200).collect::<String>(), "zalo send_message response");
    let envelope: Response<Option<String>> = serde_json::from_str(&resp_text)?;
    if envelope.error_code != 0 {
        bail!("zalo_personal: inner error code {}: {}", envelope.error_code, envelope.error_message);
    }

    let Some(data) = envelope.data else {
        return Ok(String::new());
    };

    let plain = decrypt_data_field(sess, &data)?;
    let result: serde_json::Value = serde_json::from_slice(&plain)?;
    let msg_id = result
        .get("msgId")
        .and_then(|v| match v {
            serde_json::Value::Number(n) => Some(n.to_string()),
            serde_json::Value::String(s) => Some(s.clone()),
            _ => None,
        })
        .unwrap_or_default();

    Ok(msg_id)
}

/// Send a typing indicator to a user or group.
/// Zalo typing lasts ~5s server-side; callers should re-send every 3-4s.
pub async fn send_typing_event(
    sess: &Session,
    thread_id: &str,
    thread_type: ThreadType,
) -> Result<()> {
    let (service_key, api_path) = match thread_type {
        ThreadType::User => ("chat", "/api/message/typing"),
        ThreadType::Group => ("group", "/api/group/typing"),
    };

    let base_url = get_service_url(sess, service_key)?;

    let mut payload = serde_json::json!({ "imei": &sess.imei });
    match thread_type {
        ThreadType::Group => {
            payload["grid"] = serde_json::json!(thread_id);
        }
        ThreadType::User => {
            payload["toid"] = serde_json::json!(thread_id);
            payload["destType"] = serde_json::json!(3);
        }
    }

    let enc_data = encrypt_payload(sess, &payload)?;
    let typing_url = make_url(
        sess,
        &format!("{}{}", base_url, api_path),
        None,
        true,
    );

    let form_body = build_form_body(&[("params", &enc_data)]);
    let headers = default_headers(sess);

    let resp = sess
        .client
        .post(&typing_url)
        .headers(headers)
        .body(form_body)
        .send()
        .await?;

    let envelope: Response<serde_json::Value> = resp.json().await?;
    if envelope.error_code != 0 {
        bail!("zalo_personal: typing error code {}", envelope.error_code);
    }

    Ok(())
}

/// Extract a service base URL from LoginInfo.
pub(super) fn get_service_url(sess: &Session, service: &str) -> Result<String> {
    let login_info = sess
        .login_info
        .as_ref()
        .ok_or_else(|| anyhow::anyhow!("zalo_personal: no login info in session"))?;

    let urls = match service {
        "chat" => &login_info.zpw_service_map_v3.chat,
        "group" => &login_info.zpw_service_map_v3.group,
        "file" => &login_info.zpw_service_map_v3.file,
        "profile" => &login_info.zpw_service_map_v3.profile,
        "group_poll" => &login_info.zpw_service_map_v3.group_poll,
        _ => bail!("zalo_personal: unknown service {}", service),
    };

    urls.first()
        .cloned()
        .ok_or_else(|| anyhow::anyhow!("zalo_personal: no service URL for {}", service))
}

