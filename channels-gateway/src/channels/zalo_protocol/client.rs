//! HTTP client helpers: URL building, param signing, encryption pipeline.

use anyhow::Result;
use base64::{engine::general_purpose::STANDARD as BASE64, Engine};
use std::collections::BTreeMap;

use super::config::*;
use super::crypto::encode_aes_cbc;

/// Build a Zalo API URL with query params and optional defaults.
pub fn make_url(
    sess: &Session,
    base_url: &str,
    params: Option<&[(&str, String)]>,
    include_defaults: bool,
) -> String {
    let mut url = match reqwest::Url::parse(base_url) {
        Ok(u) => u,
        Err(_) => return String::new(),
    };

    {
        let mut query = url.query_pairs_mut();
        if let Some(params) = params {
            for (k, v) in params {
                query.append_pair(k, v);
            }
        }
        if include_defaults {
            query.append_pair("zpw_ver", &DEFAULT_API_VERSION.to_string());
            query.append_pair("zpw_type", &DEFAULT_API_TYPE.to_string());
        }
    }

    url.to_string()
}

/// Compute MD5 hash of sorted params for Zalo API signing.
pub fn generate_sign_key(type_str: &str, params: &BTreeMap<String, String>) -> String {
    let mut sign_str = format!("zsecure{}", type_str);
    for (_k, v) in params {
        sign_str.push_str(v);
    }
    let digest = md5::compute(sign_str.as_bytes());
    format!("{:x}", digest)
}

/// Full encryption pipeline: generates ZCID + encrypted params + sign key.
/// Returns (query_params, encrypt_key_for_response_decryption).
pub fn get_encrypt_param(
    sess: &Session,
    type_str: &str,
) -> Result<(BTreeMap<String, String>, String)> {
    let ts = chrono::Utc::now().timestamp_millis();
    let data = serde_json::json!({
        "computer_name": DEFAULT_COMPUTER_NAME,
        "imei": sess.imei,
        "language": sess.language,
        "ts": ts,
    });

    let (zcid, zcid_ext, enc_result) = encrypt_params(&sess.imei, &data)?;

    let mut params = BTreeMap::new();
    params.insert("zcid".to_string(), zcid.clone());
    params.insert("enc_ver".to_string(), DEFAULT_ENCRYPT_VER.to_string());
    params.insert("zcid_ext".to_string(), zcid_ext.clone());
    params.insert("params".to_string(), enc_result.enc_data.clone());
    params.insert("type".to_string(), DEFAULT_API_TYPE.to_string());
    params.insert(
        "client_version".to_string(),
        DEFAULT_API_VERSION.to_string(),
    );

    let sign_key = if type_str == "getserverinfo" {
        let mut sign_params = BTreeMap::new();
        sign_params.insert("imei".to_string(), sess.imei.clone());
        sign_params.insert("type".to_string(), DEFAULT_API_TYPE.to_string());
        sign_params.insert(
            "client_version".to_string(),
            DEFAULT_API_VERSION.to_string(),
        );
        sign_params.insert("computer_name".to_string(), DEFAULT_COMPUTER_NAME.to_string());
        generate_sign_key(type_str, &sign_params)
    } else {
        generate_sign_key(type_str, &params)
    };
    params.insert("signkey".to_string(), sign_key);

    Ok((params, enc_result.key))
}

struct EncryptResult {
    key: String,     // encrypt key for response decryption
    enc_data: String, // encrypted request data (base64)
}

/// ZCID creation + key derivation + AES-CBC encryption.
fn encrypt_params(
    imei: &str,
    data: &serde_json::Value,
) -> Result<(String, String, EncryptResult)> {
    let ts = chrono::Utc::now().timestamp_millis();
    let zcid_ext = random_hex_string(6, 12);

    // Create ZCID
    let zcid_data = format!("{},{},{}", DEFAULT_API_TYPE, imei, ts);
    let zcid_raw = encode_aes_cbc(DEFAULT_ZCID_KEY.as_bytes(), zcid_data.as_bytes(), true)?;
    let zcid = zcid_raw.to_uppercase();

    // Derive encrypt key
    let enc_key = derive_encrypt_key(&zcid_ext, &zcid)?;

    // Encrypt data
    let blob = serde_json::to_string(data)?;
    let enc_data = encode_aes_cbc(enc_key.as_bytes(), blob.as_bytes(), false)?;

    Ok((
        zcid,
        zcid_ext,
        EncryptResult {
            key: enc_key,
            enc_data,
        },
    ))
}

/// Derive AES key from zcid_ext and ZCID.
fn derive_encrypt_key(ext: &str, id: &str) -> Result<String> {
    let digest = md5::compute(ext.as_bytes());
    let n_upper = format!("{:X}", digest); // uppercase hex

    let (even_e, _) = process_str(&n_upper);
    let (even_i, odd_i) = process_str(id);

    if even_e.is_empty() || even_i.is_empty() || odd_i.is_empty() {
        anyhow::bail!("zalo_personal: invalid key derivation params");
    }

    let mut result = String::with_capacity(32);
    result.push_str(&join_first(&even_e, 8));
    result.push_str(&join_first(&even_i, 12));

    let mut rev_odd = odd_i.clone();
    rev_odd.reverse();
    result.push_str(&join_first(&rev_odd, 12));

    Ok(result)
}

/// Split string into even-index and odd-index characters.
fn process_str(s: &str) -> (Vec<char>, Vec<char>) {
    let mut even = Vec::new();
    let mut odd = Vec::new();
    for (i, c) in s.chars().enumerate() {
        if i % 2 == 0 {
            even.push(c);
        } else {
            odd.push(c);
        }
    }
    (even, odd)
}

/// Join the first n characters into a string.
fn join_first(chars: &[char], n: usize) -> String {
    let take = n.min(chars.len());
    chars[..take].iter().collect()
}

/// Generate a random hex string of length between min and max.
fn random_hex_string(min_len: usize, max_len: usize) -> String {
    use rand::Rng;
    let mut rng = rand::thread_rng();
    let length = rng.gen_range(min_len..=max_len);
    let byte_len = (length + 1) / 2;
    let mut buf = vec![0u8; byte_len];
    rng.fill(&mut buf[..]);
    hex::encode(&buf)[..length].to_string()
}

/// Build url-encoded form body from params.
pub fn build_form_body(data: &[(&str, &str)]) -> String {
    let pairs: Vec<String> = data
        .iter()
        .map(|(k, v)| format!("{}={}", urlencoding::encode(k), urlencoding::encode(v)))
        .collect();
    pairs.join("&")
}

/// Default headers for Zalo API requests.
pub fn default_headers(sess: &Session) -> reqwest::header::HeaderMap {
    let mut h = reqwest::header::HeaderMap::new();
    h.insert("Accept", "application/json, text/plain, */*".parse().unwrap());
    h.insert("Accept-Encoding", "gzip".parse().unwrap());
    h.insert("Accept-Language", "en-US,en;q=0.9".parse().unwrap());
    h.insert(
        "Content-Type",
        "application/x-www-form-urlencoded".parse().unwrap(),
    );
    h.insert("Origin", DEFAULT_BASE_URL.parse().unwrap());
    h.insert(
        "Referer",
        format!("{}/", DEFAULT_BASE_URL).parse().unwrap(),
    );
    h.insert("User-Agent", sess.user_agent.parse().unwrap());
    h
}

/// Encrypt a JSON payload with the session's secret key via AES-CBC.
pub fn encrypt_payload(sess: &Session, payload: &serde_json::Value) -> Result<String> {
    let blob = serde_json::to_string(payload)?;
    let key = BASE64.decode(&sess.secret_key)?;
    encode_aes_cbc(&key, blob.as_bytes(), false)
}

/// Decrypt an encrypted data field from a Zalo API response.
/// The decrypted payload is itself a Response envelope.
pub fn decrypt_data_field(sess: &Session, data: &str) -> Result<Vec<u8>> {
    let key = BASE64.decode(&sess.secret_key)?;
    if key.is_empty() {
        anyhow::bail!("zalo_personal: invalid session secret key");
    }
    let unescaped = urlencoding::decode(data)?;
    let plain = super::crypto::decode_aes_cbc(&key, &unescaped)?;

    // Unwrap inner response envelope
    let inner: super::models::Response<serde_json::Value> = serde_json::from_slice(&plain)?;
    if inner.error_code != 0 {
        anyhow::bail!(
            "zalo_personal: inner error code {}: {}",
            inner.error_code,
            inner.error_message
        );
    }

    Ok(serde_json::to_vec(&inner.data)?)
}
