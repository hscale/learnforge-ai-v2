//! Upload and send images via the Zalo Personal API.

use anyhow::{bail, Result};
use serde::{Deserialize, Serialize};

use super::client::*;
use super::config::*;
use super::models::Response;

/// Image upload result from Zalo's file service.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct ImageUploadResult {
    #[serde(default)]
    pub normal_url: String,
    #[serde(default, rename = "hdUrl")]
    pub hd_url: String,
    #[serde(default)]
    pub thumb_url: String,
    #[serde(default)]
    pub photo_id: serde_json::Value, // Zalo may return string or number
    #[serde(default)]
    pub client_file_id: serde_json::Value,
    #[serde(default)]
    pub chunk_id: i32,
    #[serde(default)]
    pub finished: FlexBool,

    // Set by caller (not from API response).
    #[serde(skip)]
    pub width: u32,
    #[serde(skip)]
    pub height: u32,
    #[serde(skip)]
    pub total_size: usize,
}

/// FlexBool handles JSON fields that may be bool or number (0/1).
#[derive(Debug, Clone, Default, Serialize)]
pub struct FlexBool(pub bool);

impl<'de> Deserialize<'de> for FlexBool {
    fn deserialize<D: serde::Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        let value = serde_json::Value::deserialize(deserializer)?;
        match value {
            serde_json::Value::Bool(b) => Ok(FlexBool(b)),
            serde_json::Value::Number(n) => Ok(FlexBool(n.as_i64().unwrap_or(0) != 0)),
            _ => Ok(FlexBool(false)),
        }
    }
}

/// Maximum file size for Zalo uploads (25 MB).
pub(super) const MAX_UPLOAD_SIZE: u64 = 25 * 1024 * 1024;

/// Upload an image file to Zalo's file service.
pub async fn upload_image(
    sess: &Session,
    file_path: &std::path::Path,
    thread_id: &str,
    thread_type: ThreadType,
) -> Result<ImageUploadResult> {
    let file_url = super::send::get_service_url(sess, "file")?;

    let metadata = tokio::fs::metadata(file_path).await?;
    if metadata.len() > MAX_UPLOAD_SIZE {
        bail!(
            "zalo_personal: file too large: {} bytes (max {})",
            metadata.len(),
            MAX_UPLOAD_SIZE
        );
    }

    let data = tokio::fs::read(file_path).await?;
    let file_name = file_path
        .file_name()
        .and_then(|n| n.to_str())
        .unwrap_or("image.jpg")
        .to_string();

    let total_size = data.len();
    let (width, height) = image_dimensions(&data);

    let ts = chrono::Utc::now().timestamp_millis();
    let mut upload_params = serde_json::json!({
        "totalChunk": 1,
        "fileName": file_name,
        "clientId": ts,
        "totalSize": total_size,
        "imei": sess.imei,
        "isE2EE": 0,
        "jxl": 0,
        "chunkId": 1,
    });
    match thread_type {
        ThreadType::Group => {
            upload_params["grid"] = serde_json::json!(thread_id);
        }
        ThreadType::User => {
            upload_params["toid"] = serde_json::json!(thread_id);
        }
    }

    let enc_params = encrypt_payload(sess, &upload_params)?;

    let (path_prefix, type_param) = match thread_type {
        ThreadType::Group => ("/api/group/", "11"),
        ThreadType::User => ("/api/message/", "2"),
    };

    let upload_url = make_url(
        sess,
        &format!("{}{}photo_original/upload", file_url, path_prefix),
        Some(&[
            ("type", type_param.to_string()),
            ("params", enc_params),
        ]),
        true,
    );

    // Build multipart body
    let part = reqwest::multipart::Part::bytes(data)
        .file_name(file_name)
        .mime_str("application/octet-stream")?;
    let form = reqwest::multipart::Form::new().part("chunkContent", part);

    let mut headers = default_headers(sess);
    headers.remove("Content-Type"); // multipart sets its own

    let resp = sess
        .client
        .post(&upload_url)
        .headers(headers)
        .multipart(form)
        .send()
        .await?;

    let envelope: Response<Option<String>> = resp.json().await?;
    if envelope.error_code != 0 {
        bail!("zalo_personal: upload error code {}", envelope.error_code);
    }
    let enc_data = envelope
        .data
        .ok_or_else(|| anyhow::anyhow!("zalo_personal: empty upload response"))?;

    let plain = decrypt_data_field(sess, &enc_data)?;
    let mut result: ImageUploadResult = serde_json::from_slice(&plain)?;
    result.width = width;
    result.height = height;
    result.total_size = total_size;

    Ok(result)
}

/// Send a previously uploaded image as a message.
pub async fn send_image(
    sess: &Session,
    thread_id: &str,
    thread_type: ThreadType,
    upload: &ImageUploadResult,
    caption: &str,
) -> Result<String> {
    let file_url = super::send::get_service_url(sess, "file")?;

    let ts = chrono::Utc::now().timestamp_millis();
    let mut params = serde_json::json!({
        "photoId": upload.photo_id,
        "clientId": ts.to_string(),
        "desc": caption,
        "width": upload.width,
        "height": upload.height,
        "rawUrl": upload.normal_url,
        "hdUrl": upload.hd_url,
        "thumbUrl": upload.thumb_url,
        "hdSize": upload.total_size.to_string(),
        "zsource": -1,
        "ttl": 0,
        "jcp": "{\"convertible\":\"jxl\"}",
    });
    match thread_type {
        ThreadType::Group => {
            params["grid"] = serde_json::json!(thread_id);
            params["oriUrl"] = serde_json::json!(&upload.normal_url);
        }
        ThreadType::User => {
            params["toid"] = serde_json::json!(thread_id);
            params["normalUrl"] = serde_json::json!(&upload.normal_url);
        }
    }

    let enc_data = encrypt_payload(sess, &params)?;

    let path_prefix = match thread_type {
        ThreadType::Group => "/api/group/",
        ThreadType::User => "/api/message/",
    };

    let send_url = make_url(
        sess,
        &format!("{}{}photo_original/send", file_url, path_prefix),
        Some(&[("nretry", "0".to_string())]),
        true,
    );

    let form_body = build_form_body(&[("params", &enc_data)]);
    let headers = default_headers(sess);

    let resp = sess
        .client
        .post(&send_url)
        .headers(headers)
        .body(form_body)
        .send()
        .await?;

    let envelope: Response<Option<String>> = resp.json().await?;
    if envelope.error_code != 0 {
        bail!(
            "zalo_personal: image send error code {}",
            envelope.error_code
        );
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

/// Extract image dimensions. Returns (0, 0) if format is unrecognized.
fn image_dimensions(data: &[u8]) -> (u32, u32) {
    // Try to read image dimensions from header bytes without full decode.
    // PNG: bytes 16-23 contain width/height as big-endian u32.
    if data.len() > 24 && &data[0..4] == b"\x89PNG" {
        let w = u32::from_be_bytes([data[16], data[17], data[18], data[19]]);
        let h = u32::from_be_bytes([data[20], data[21], data[22], data[23]]);
        return (w, h);
    }
    // JPEG: parse SOF markers. Simple approach: use image crate if available,
    // otherwise return 0,0 and let Zalo handle it.
    (0, 0)
}

/// Check if a file path has an image extension.
pub fn is_image_file(file_path: &std::path::Path) -> bool {
    let ext = file_path
        .extension()
        .and_then(|e| e.to_str())
        .unwrap_or("")
        .to_lowercase();
    matches!(ext.as_str(), "jpg" | "jpeg" | "png" | "webp")
}
