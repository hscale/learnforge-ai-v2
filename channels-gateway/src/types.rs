//! Core message types for the channels-gateway.
//!
//! Adapted from OpenClaw's channel traits — decoupled from OpenClaw runtime.

use serde::{Deserialize, Serialize};

/// A message received from a messaging platform.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct InboundMessage {
    /// Platform-specific message ID.
    pub id: String,
    /// Sender identifier (platform user ID or username).
    pub sender: String,
    /// Where to send replies (may differ from sender on some platforms).
    pub reply_target: String,
    /// Message text content.
    pub content: String,
    /// Channel name (e.g. "telegram", "discord", "slack").
    pub channel: String,
    /// Unix timestamp (seconds).
    pub timestamp: u64,
    /// Platform thread identifier for threaded replies.
    pub thread_ts: Option<String>,
    /// Thread scope for interruption grouping. `None` = top-level.
    pub interruption_scope_id: Option<String>,
    /// Media attachments (audio, images, video).
    #[serde(default)]
    pub attachments: Vec<MediaAttachment>,
}

/// A message to send through a messaging platform.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct OutboundMessage {
    /// Message text content.
    pub content: String,
    /// Recipient identifier (platform user/channel ID).
    pub recipient: String,
    /// Optional subject (for email-like channels).
    pub subject: Option<String>,
    /// Platform thread identifier for threaded replies.
    pub thread_ts: Option<String>,
    /// File attachments to send.
    #[serde(default)]
    pub attachments: Vec<MediaAttachment>,
}

impl OutboundMessage {
    /// Create a simple text message.
    pub fn new(content: impl Into<String>, recipient: impl Into<String>) -> Self {
        Self {
            content: content.into(),
            recipient: recipient.into(),
            subject: None,
            thread_ts: None,
            attachments: vec![],
        }
    }

    /// Set thread for threaded replies.
    pub fn in_thread(mut self, thread_ts: Option<String>) -> Self {
        self.thread_ts = thread_ts;
        self
    }

    /// Attach files to this message.
    pub fn with_attachments(mut self, attachments: Vec<MediaAttachment>) -> Self {
        self.attachments = attachments;
        self
    }
}

/// Classifies an attachment by MIME type or file extension.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum MediaKind {
    Audio,
    Image,
    Video,
    Unknown,
}

/// A single media attachment on a message.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MediaAttachment {
    /// Original file name (e.g. `voice.ogg`, `photo.jpg`).
    pub file_name: String,
    /// Raw bytes of the attachment.
    #[serde(with = "base64_bytes")]
    pub data: Vec<u8>,
    /// MIME type if known (e.g. `audio/ogg`, `image/jpeg`).
    pub mime_type: Option<String>,
}

impl MediaAttachment {
    /// Classify this attachment into a [`MediaKind`].
    pub fn kind(&self) -> MediaKind {
        if let Some(ref mime) = self.mime_type {
            let lower = mime.to_ascii_lowercase();
            if lower.starts_with("audio/") {
                return MediaKind::Audio;
            }
            if lower.starts_with("image/") {
                return MediaKind::Image;
            }
            if lower.starts_with("video/") {
                return MediaKind::Video;
            }
        }

        let ext = self
            .file_name
            .rsplit_once('.')
            .map(|(_, e)| e.to_ascii_lowercase())
            .unwrap_or_default();

        match ext.as_str() {
            "flac" | "mp3" | "mpeg" | "mpga" | "m4a" | "ogg" | "oga" | "opus" | "wav" | "webm" => {
                MediaKind::Audio
            }
            "png" | "jpg" | "jpeg" | "gif" | "bmp" | "webp" | "heic" | "tiff" | "svg" => {
                MediaKind::Image
            }
            "mp4" | "mkv" | "avi" | "mov" | "wmv" | "flv" => MediaKind::Video,
            _ => MediaKind::Unknown,
        }
    }
}

/// Streaming mode for response delivery.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
pub enum StreamMode {
    /// Single final response.
    Off,
    /// Draft message sent and updated in-place (Slack, Discord).
    Partial,
    /// Paragraph-boundary splits with delays between messages.
    MultiMessage,
}

/// Base64 serde helper for Vec<u8> in JSON.
mod base64_bytes {
    use base64::Engine;
    use serde::{Deserialize, Deserializer, Serializer};

    pub fn serialize<S: Serializer>(data: &[u8], serializer: S) -> Result<S::Ok, S::Error> {
        serializer.serialize_str(&base64::engine::general_purpose::STANDARD.encode(data))
    }

    pub fn deserialize<'de, D: Deserializer<'de>>(deserializer: D) -> Result<Vec<u8>, D::Error> {
        let s = String::deserialize(deserializer)?;
        base64::engine::general_purpose::STANDARD
            .decode(&s)
            .map_err(serde::de::Error::custom)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn media_kind_from_mime() {
        let audio = MediaAttachment {
            file_name: "file".into(),
            data: vec![],
            mime_type: Some("audio/ogg".into()),
        };
        assert_eq!(audio.kind(), MediaKind::Audio);

        let image = MediaAttachment {
            file_name: "file".into(),
            data: vec![],
            mime_type: Some("image/png".into()),
        };
        assert_eq!(image.kind(), MediaKind::Image);
    }

    #[test]
    fn media_kind_from_extension() {
        let audio = MediaAttachment {
            file_name: "voice.ogg".into(),
            data: vec![],
            mime_type: None,
        };
        assert_eq!(audio.kind(), MediaKind::Audio);

        let unknown = MediaAttachment {
            file_name: "data.bin".into(),
            data: vec![],
            mime_type: None,
        };
        assert_eq!(unknown.kind(), MediaKind::Unknown);
    }

    #[test]
    fn outbound_message_builder() {
        let msg = OutboundMessage::new("hello", "user123")
            .in_thread(Some("thread_1".into()));
        assert_eq!(msg.content, "hello");
        assert_eq!(msg.recipient, "user123");
        assert_eq!(msg.thread_ts, Some("thread_1".into()));
    }
}
