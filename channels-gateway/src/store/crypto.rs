//! AES-256-GCM encryption for sensitive channel configuration fields.

use aes_gcm::{
    aead::{Aead, KeyInit, OsRng},
    Aes256Gcm, AeadCore, Nonce,
};
use anyhow::{Context, Result};

/// Encrypt plaintext using AES-256-GCM.
///
/// Returns a byte vector with the 12-byte nonce prepended to the ciphertext.
pub fn encrypt(plaintext: &str, key: &[u8; 32]) -> Result<Vec<u8>> {
    let cipher = Aes256Gcm::new(key.into());
    let nonce = Aes256Gcm::generate_nonce(&mut OsRng);

    let ciphertext = cipher
        .encrypt(&nonce, plaintext.as_bytes())
        .map_err(|e| anyhow::anyhow!("encryption failed: {e}"))?;

    let mut output = Vec::with_capacity(12 + ciphertext.len());
    output.extend_from_slice(&nonce);
    output.extend_from_slice(&ciphertext);
    Ok(output)
}

/// Decrypt ciphertext that was produced by [`encrypt`].
///
/// Expects the first 12 bytes to be the nonce, followed by the GCM ciphertext + tag.
pub fn decrypt(ciphertext: &[u8], key: &[u8; 32]) -> Result<String> {
    if ciphertext.len() < 12 {
        anyhow::bail!("ciphertext too short — must be at least 12 bytes (nonce)");
    }

    let (nonce_bytes, encrypted) = ciphertext.split_at(12);
    let nonce = Nonce::from_slice(nonce_bytes);
    let cipher = Aes256Gcm::new(key.into());

    let plaintext = cipher
        .decrypt(nonce, encrypted)
        .map_err(|e| anyhow::anyhow!("decryption failed: {e}"))?;

    String::from_utf8(plaintext).context("decrypted data is not valid UTF-8")
}

/// Read the encryption key from the `ENCRYPTION_KEY` environment variable.
///
/// The variable must contain exactly 64 hex characters (representing 32 bytes).
/// Returns `None` if the variable is unset or malformed.
pub fn key_from_env() -> Option<[u8; 32]> {
    let hex_str = std::env::var("ENCRYPTION_KEY").ok()?;
    let hex_str = hex_str.trim();

    if hex_str.len() != 64 {
        tracing::warn!(
            "ENCRYPTION_KEY must be exactly 64 hex characters, got {}",
            hex_str.len()
        );
        return None;
    }

    let bytes = hex::decode(hex_str).ok()?;
    let mut key = [0u8; 32];
    key.copy_from_slice(&bytes);
    Some(key)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn round_trip() {
        let key: [u8; 32] = [0xAB; 32];
        let message = "super-secret-bot-token-12345";

        let encrypted = encrypt(message, &key).expect("encrypt");
        assert_ne!(encrypted, message.as_bytes());
        assert!(encrypted.len() > 12);

        let decrypted = decrypt(&encrypted, &key).expect("decrypt");
        assert_eq!(decrypted, message);
    }

    #[test]
    fn wrong_key_fails() {
        let key1: [u8; 32] = [0xAA; 32];
        let key2: [u8; 32] = [0xBB; 32];

        let encrypted = encrypt("hello", &key1).expect("encrypt");
        let result = decrypt(&encrypted, &key2);
        assert!(result.is_err());
    }

    #[test]
    fn too_short_ciphertext_fails() {
        let key: [u8; 32] = [0xCC; 32];
        let result = decrypt(&[0u8; 5], &key);
        assert!(result.is_err());
    }
}
