//! AES-CBC and AES-GCM encryption for the Zalo Personal protocol.
//!
//! Zalo protocol quirks:
//! - AES-CBC uses a ZERO IV (all zeroes) — intentional, not a bug.
//! - AES-GCM uses a 16-byte nonce (non-standard; standard GCM uses 12).

use aes::cipher::{BlockDecryptMut, BlockEncryptMut, KeyIvInit};
use anyhow::{bail, Result};
use base64::{engine::general_purpose::STANDARD as BASE64, Engine};

type Aes256CbcEnc = cbc::Encryptor<aes::Aes256>;
type Aes256CbcDec = cbc::Decryptor<aes::Aes256>;
type Aes128CbcEnc = cbc::Encryptor<aes::Aes128>;
type Aes128CbcDec = cbc::Decryptor<aes::Aes128>;

/// Encrypt data with AES-CBC using a zero IV (Zalo protocol quirk).
/// If `enc_hex` is true, returns hex-encoded ciphertext; otherwise base64.
pub fn encode_aes_cbc(key: &[u8], data: &[u8], enc_hex: bool) -> Result<String> {
    let padded = pkcs7_pad(data, 16);
    let iv = [0u8; 16]; // zero IV

    // We handle padding ourselves (pkcs7_pad above), so we just encrypt block-by-block.
    let mut ct = padded.clone();
    match key.len() {
        16 => {
            let enc = Aes128CbcEnc::new(key.into(), &iv.into());
            // encrypt_padded_mut with NoPadding — data is already padded
            let len = ct.len();
            enc.encrypt_padded_mut::<aes::cipher::block_padding::NoPadding>(&mut ct, len)
                .map_err(|e| anyhow::anyhow!("zalo_personal crypto: cbc encrypt: {}", e))?;
        }
        32 => {
            let enc = Aes256CbcEnc::new(key.into(), &iv.into());
            let len = ct.len();
            enc.encrypt_padded_mut::<aes::cipher::block_padding::NoPadding>(&mut ct, len)
                .map_err(|e| anyhow::anyhow!("zalo_personal crypto: cbc encrypt: {}", e))?;
        }
        _ => bail!("zalo_personal crypto: unsupported key length {}", key.len()),
    };

    if enc_hex {
        Ok(hex::encode(&ct))
    } else {
        Ok(BASE64.encode(&ct))
    }
}

/// Decrypt base64-encoded AES-CBC ciphertext with zero IV.
pub fn decode_aes_cbc(key: &[u8], data: &str) -> Result<Vec<u8>> {
    let ciphertext = BASE64.decode(data)?;
    let iv = [0u8; 16]; // zero IV

    let mut buf = ciphertext.clone();
    let plain = match key.len() {
        16 => {
            let dec = Aes128CbcDec::new(key.into(), &iv.into());
            dec.decrypt_padded_mut::<aes::cipher::block_padding::NoPadding>(&mut buf)
                .map_err(|e| anyhow::anyhow!("zalo_personal crypto: cbc decrypt: {}", e))?
                .to_vec()
        }
        32 => {
            let dec = Aes256CbcDec::new(key.into(), &iv.into());
            dec.decrypt_padded_mut::<aes::cipher::block_padding::NoPadding>(&mut buf)
                .map_err(|e| anyhow::anyhow!("zalo_personal crypto: cbc decrypt: {}", e))?
                .to_vec()
        }
        _ => bail!("zalo_personal crypto: unsupported key length {}", key.len()),
    };

    pkcs7_unpad(&plain)
}

/// Decrypt with AES-GCM using a 16-byte nonce (non-standard).
/// Standard GCM uses 12-byte nonces; Zalo uses 16.
pub fn decode_aes_gcm(key: &[u8], iv: &[u8], aad: &[u8], ct: &[u8]) -> Result<Vec<u8>> {
    use aes_gcm::aead::generic_array::GenericArray;
    use aes_gcm::aead::{Aead, KeyInit, Payload};
    use aes_gcm::{AesGcm, Nonce};

    // Zalo uses 16-byte nonce — we need AesGcm with NonceSize=U16
    type Aes128Gcm16 = AesGcm<aes::Aes128, aes_gcm::aead::consts::U16>;
    type Aes256Gcm16 = AesGcm<aes::Aes256, aes_gcm::aead::consts::U16>;

    if iv.len() != 16 {
        bail!("zalo_personal crypto: expected 16-byte nonce, got {}", iv.len());
    }

    let nonce = GenericArray::from_slice(iv);
    let payload = Payload { msg: ct, aad };

    let plain = match key.len() {
        16 => {
            let cipher = Aes128Gcm16::new(GenericArray::from_slice(key));
            cipher.decrypt(nonce, payload)
                .map_err(|e| anyhow::anyhow!("zalo_personal crypto: gcm decrypt: {}", e))?
        }
        32 => {
            let cipher = Aes256Gcm16::new(GenericArray::from_slice(key));
            cipher.decrypt(nonce, payload)
                .map_err(|e| anyhow::anyhow!("zalo_personal crypto: gcm decrypt: {}", e))?
        }
        _ => bail!("zalo_personal crypto: unsupported key length {}", key.len()),
    };

    Ok(plain)
}

/// PKCS#7 padding.
pub fn pkcs7_pad(data: &[u8], block_size: usize) -> Vec<u8> {
    let pad_len = block_size - (data.len() % block_size);
    let mut out = Vec::with_capacity(data.len() + pad_len);
    out.extend_from_slice(data);
    out.extend(std::iter::repeat(pad_len as u8).take(pad_len));
    out
}

/// PKCS#7 unpadding.
pub fn pkcs7_unpad(data: &[u8]) -> Result<Vec<u8>> {
    if data.is_empty() {
        bail!("zalo_personal crypto: invalid PKCS#7 data (empty)");
    }
    let pad_len = *data.last().unwrap() as usize;
    if pad_len == 0 || pad_len > 16 || pad_len > data.len() {
        bail!("zalo_personal crypto: invalid PKCS#7 padding (pad_len={})", pad_len);
    }
    // Verify all padding bytes
    if !data[data.len() - pad_len..].iter().all(|&b| b == pad_len as u8) {
        bail!("zalo_personal crypto: invalid PKCS#7 padding bytes");
    }
    Ok(data[..data.len() - pad_len].to_vec())
}
