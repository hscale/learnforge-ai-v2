//! Zalo message types — DM and group messages with attachment handling.

use serde::{Deserialize, Serialize};

use super::config::{ThreadType, DEFAULT_UID_SELF};

/// Raw JSON message payload from Zalo WebSocket.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TMessage {
    #[serde(default)]
    pub msg_id: String,
    #[serde(default)]
    pub uid_from: String,
    #[serde(default)]
    pub id_to: String,
    #[serde(default, rename = "dName")]
    pub d_name: String,
    #[serde(default)]
    pub ts: String,
    #[serde(default)]
    pub content: Content,
    #[serde(default)]
    pub msg_type: String,
    #[serde(default)]
    pub cmd: i32,
    #[serde(default)]
    pub st: i32,
    #[serde(default)]
    pub at: i32,
}

/// Group message extends TMessage with group-specific fields.
#[derive(Debug, Clone, Serialize, Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct TGroupMessage {
    #[serde(flatten)]
    pub base: TMessage,
    #[serde(default)]
    pub mentions: Vec<TMention>,
}

/// An @mention in a group message.
#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TMention {
    pub uid: String, // user ID or "-1" for @all
    pub pos: i32,
    pub len: i32,
    #[serde(rename = "type")]
    pub mention_type: MentionType,
}

/// Mention type: individual vs @all.
#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
#[repr(i32)]
pub enum MentionType {
    Each = 0,
    All = 1,
}

impl Default for MentionType {
    fn default() -> Self {
        MentionType::Each
    }
}

pub const MENTION_ALL_UID: &str = "-1";

/// Content union: can be a plain string or an attachment JSON object.
#[derive(Debug, Clone, Default)]
pub struct Content {
    pub string: Option<String>,
    pub raw: Option<serde_json::Value>, // non-None when content is a JSON object (attachment)
}

impl Content {
    /// Get the plain text content, or empty string for non-text.
    pub fn text(&self) -> &str {
        self.string.as_deref().unwrap_or("")
    }

    /// Parse attachment metadata from non-text content.
    pub fn parse_attachment(&self) -> Option<Attachment> {
        let raw = self.raw.as_ref()?;
        serde_json::from_value(raw.clone()).ok()
    }

    /// Human-readable placeholder for non-text content.
    pub fn attachment_text(&self) -> String {
        match self.parse_attachment() {
            Some(att) if att.is_image() => {
                if !att.title.is_empty() {
                    format!("[User sent an image: {}]", att.title)
                } else {
                    "[User sent an image]".to_string()
                }
            }
            Some(att) if !att.href.is_empty() => {
                if !att.title.is_empty() {
                    format!("[User sent a file: {}]", att.title)
                } else {
                    "[User sent a file]".to_string()
                }
            }
            Some(_) => "[User sent a non-text message]".to_string(),
            None => String::new(),
        }
    }
}

impl Serialize for Content {
    fn serialize<S: serde::Serializer>(&self, serializer: S) -> Result<S::Ok, S::Error> {
        if let Some(s) = &self.string {
            s.serialize(serializer)
        } else {
            serializer.serialize_none()
        }
    }
}

impl<'de> Deserialize<'de> for Content {
    fn deserialize<D: serde::Deserializer<'de>>(deserializer: D) -> Result<Self, D::Error> {
        let value = serde_json::Value::deserialize(deserializer)?;
        match value {
            serde_json::Value::String(s) => Ok(Content {
                string: Some(s),
                raw: None,
            }),
            other => Ok(Content {
                string: None,
                raw: Some(other),
            }),
        }
    }
}

/// Attachment metadata from non-text content.
#[derive(Debug, Clone, Default, Serialize, Deserialize)]
pub struct Attachment {
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub href: String,
}

const IMAGE_EXTS: &[&str] = &[".jpg", ".jpeg", ".png", ".gif", ".webp"];

impl Attachment {
    /// Check if the attachment href points to an image file.
    pub fn is_image(&self) -> bool {
        if self.href.is_empty() {
            return false;
        }
        let path = self.href.split('?').next().unwrap_or(&self.href);
        let lower = path.to_lowercase();

        // Check file extension
        for ext in IMAGE_EXTS {
            if lower.ends_with(ext) {
                return true;
            }
        }
        // Check Zalo CDN path patterns (e.g. /jpg/, /png/)
        lower.contains("/jpg/")
            || lower.contains("/png/")
            || lower.contains("/gif/")
            || lower.contains("/webp/")
    }
}

// --- Message wrapper types ---

/// Trait for incoming Zalo messages (DM or group).
pub trait ZaloMessage {
    fn thread_type(&self) -> ThreadType;
    fn thread_id(&self) -> &str;
    fn is_self(&self) -> bool;
}

/// A DM message (type=0).
#[derive(Debug, Clone)]
pub struct UserMessage {
    pub data: TMessage,
    thread_id: String,
    is_self_sent: bool,
}

impl UserMessage {
    /// Create a UserMessage, resolving self-sent messages.
    pub fn new(self_uid: &str, mut data: TMessage) -> Self {
        let is_self_sent = data.uid_from == DEFAULT_UID_SELF;
        let thread_id = if is_self_sent {
            data.uid_from = self_uid.to_string();
            data.id_to.clone()
        } else {
            if data.id_to == DEFAULT_UID_SELF {
                data.id_to = self_uid.to_string();
            }
            data.uid_from.clone()
        };

        UserMessage {
            data,
            thread_id,
            is_self_sent,
        }
    }
}

impl ZaloMessage for UserMessage {
    fn thread_type(&self) -> ThreadType {
        ThreadType::User
    }
    fn thread_id(&self) -> &str {
        &self.thread_id
    }
    fn is_self(&self) -> bool {
        self.is_self_sent
    }
}

/// A group message (type=1).
#[derive(Debug, Clone)]
pub struct GroupMessage {
    pub data: TGroupMessage,
    thread_id: String,
    is_self_sent: bool,
}

impl GroupMessage {
    /// Create a GroupMessage, resolving self-sent messages.
    pub fn new(self_uid: &str, mut data: TGroupMessage) -> Self {
        let is_self_sent = data.base.uid_from == DEFAULT_UID_SELF;
        if is_self_sent {
            data.base.uid_from = self_uid.to_string();
        }
        let thread_id = data.base.id_to.clone();

        GroupMessage {
            data,
            thread_id,
            is_self_sent,
        }
    }
}

impl ZaloMessage for GroupMessage {
    fn thread_type(&self) -> ThreadType {
        ThreadType::Group
    }
    fn thread_id(&self) -> &str {
        &self.thread_id
    }
    fn is_self(&self) -> bool {
        self.is_self_sent
    }
}

/// Enum wrapper for dispatching DM vs group messages.
#[derive(Debug, Clone)]
pub enum Message {
    User(UserMessage),
    Group(GroupMessage),
}

impl Message {
    pub fn thread_type(&self) -> ThreadType {
        match self {
            Message::User(m) => m.thread_type(),
            Message::Group(m) => m.thread_type(),
        }
    }

    pub fn thread_id(&self) -> &str {
        match self {
            Message::User(m) => m.thread_id(),
            Message::Group(m) => m.thread_id(),
        }
    }

    pub fn is_self(&self) -> bool {
        match self {
            Message::User(m) => m.is_self(),
            Message::Group(m) => m.is_self(),
        }
    }
}
