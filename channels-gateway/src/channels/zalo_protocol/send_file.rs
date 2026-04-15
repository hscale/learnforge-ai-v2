//! Upload and send files via the Zalo Personal API.
//!
//! File uploads are async: the HTTP upload returns a fileId, but the fileUrl
//! arrives later via a WebSocket control event (cmd=601, act_type="file_done").

use anyhow::{bail, Result};
use serde::{Deserialize, Serialize};
use std::path::Path;

use super::client::*;
use super::config::*;
use super::models::Response;
use super::send_image::MAX_UPLOAD_SIZE;

/// File upload result from Zalo's file service.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct FileUploadResult {
    #[serde(default)]
    pub file_id: String,
    #[serde(default)]
    pub file_url: String, // populated from WS callback
    #[serde(default)]
    pub client_file_id: serde_json::Value,
    #[serde(default)]
    pub chunk_id: i32,
    #[serde(default)]
    pub finished: i32,

    // Set by caller.
    #[serde(skip)]
    pub total_size: usize,
    #[serde(skip)]
    pub file_name: String,
    #[serde(skip)]
    pub checksum: String, // MD5 hex
}

/// Upload a non-image file to Zalo's file service.
///
/// The upload response only contains fileId; the fileUrl arrives via WebSocket callback.
/// `upload_callback_rx` is a oneshot receiver that delivers the fileUrl from the WS listener.
pub async fn upload_file(
    sess: &Session,
    file_path: &Path,
    thread_id: &str,
    thread_type: ThreadType,
    upload_callback_rx: Option<tokio::sync::oneshot::Receiver<String>>,
) -> Result<FileUploadResult> {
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
        .unwrap_or("file")
        .to_string();
    let total_size = data.len();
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
        &format!("{}{}asyncfile/upload", file_url, path_prefix),
        Some(&[
            ("type", type_param.to_string()),
            ("params", enc_params),
        ]),
        true,
    );

    // Build multipart body
    let part = reqwest::multipart::Part::bytes(data.clone())
        .file_name(file_name.clone())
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
        bail!(
            "zalo_personal: file upload error code {}",
            envelope.error_code
        );
    }
    let enc_data = envelope
        .data
        .ok_or_else(|| anyhow::anyhow!("zalo_personal: empty file upload response"))?;

    let plain = decrypt_data_field(sess, &enc_data)?;
    let mut result: FileUploadResult = serde_json::from_slice(&plain)?;
    result.total_size = total_size;
    result.file_name = file_name;

    // Compute MD5 checksum
    let digest = md5::compute(&data);
    result.checksum = format!("{:x}", digest);

    // Wait for fileUrl from WebSocket callback
    if let Some(rx) = upload_callback_rx {
        if !result.file_id.is_empty() && result.file_id != "-1" {
            match tokio::time::timeout(std::time::Duration::from_secs(30), rx).await {
                Ok(Ok(url)) => result.file_url = url,
                Ok(Err(_)) => bail!("zalo_personal: upload callback channel closed"),
                Err(_) => bail!(
                    "zalo_personal: timeout waiting for file upload callback (fileId={})",
                    result.file_id
                ),
            }
        }
    }

    Ok(result)
}

/// Send a previously uploaded file as a message.
pub async fn send_file(
    sess: &Session,
    thread_id: &str,
    thread_type: ThreadType,
    upload: &FileUploadResult,
) -> Result<String> {
    let file_url = super::send::get_service_url(sess, "file")?;

    let ext = Path::new(&upload.file_name)
        .extension()
        .and_then(|e| e.to_str())
        .unwrap_or("");

    let client_file_id = match &upload.client_file_id {
        serde_json::Value::Number(n) => n.to_string(),
        serde_json::Value::String(s) => s.clone(),
        _ => String::new(),
    };

    let mut params = serde_json::json!({
        "fileId": upload.file_id,
        "checksum": upload.checksum,
        "checksumSha": "",
        "extention": ext, // Zalo typo: "extention" not "extension"
        "totalSize": upload.total_size,
        "fileName": upload.file_name,
        "clientId": client_file_id,
        "fType": 1,
        "fileCount": 0,
        "fdata": "{}",
        "fileUrl": upload.file_url,
        "zsource": -1,
        "ttl": 0,
    });
    match thread_type {
        ThreadType::Group => {
            params["grid"] = serde_json::json!(thread_id);
        }
        ThreadType::User => {
            params["toid"] = serde_json::json!(thread_id);
        }
    }

    let enc_data = encrypt_payload(sess, &params)?;

    let path_prefix = match thread_type {
        ThreadType::Group => "/api/group/",
        ThreadType::User => "/api/message/",
    };

    let send_url = make_url(
        sess,
        &format!("{}{}asyncfile/msg", file_url, path_prefix),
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
            "zalo_personal: file send error code {}",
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
