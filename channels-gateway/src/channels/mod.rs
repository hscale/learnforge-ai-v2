//! Channel adapter implementations — ported from OpenClaw.
//!
//! All adapters have `crate::` imports redirected to `crate::compat`.
//! Feature-gated channels require additional dependencies enabled via Cargo features.

#![allow(unused, dead_code, unused_imports, unreachable_code, unused_variables, unused_mut,
         unused_assignments, unreachable_patterns, non_snake_case, clippy::all)]

// Core utilities (always compiled)
pub mod traits;
pub mod media_pipeline;
pub mod debounce;
pub mod session_backend;
pub mod session_store;
pub mod link_enricher;
pub mod stall_watchdog;

// Channels that compile with base dependencies
pub mod telegram;
pub mod discord;
pub mod discord_history;
pub mod slack;
pub mod webhook;
pub mod bluesky;
pub mod reddit;
pub mod twitter;
pub mod signal;
pub mod lark;
pub mod dingtalk;
pub mod wecom;
pub mod nextcloud_talk;
pub mod notion;
pub mod clawdtalk;
pub mod linq;
pub mod wati;
pub mod mochat;
pub mod acp_server;
pub mod cli;
pub mod imessage;
pub mod gmail_push;
pub mod mattermost;

// Feature-gated: need rumqttc
#[cfg(feature = "mqtt")]
pub mod mqtt;

// Feature-gated: need matrix-sdk
#[cfg(feature = "matrix")]
pub mod matrix;

// Feature-gated: need nostr-sdk
#[cfg(feature = "nostr")]
pub mod nostr;

// Feature-gated: need wa-rs crates
#[cfg(feature = "whatsapp-web")]
pub mod whatsapp_web;
#[cfg(feature = "whatsapp-web")]
pub mod whatsapp_storage;

// Email channel — feature-gated until async-imap / tokio-rustls trait mismatch is resolved.
// async-imap 0.10 requires futures_util::AsyncRead/AsyncWrite but tokio-rustls 0.26 only
// implements tokio::io::AsyncRead/AsyncWrite. Fix options:
//   1. Add tokio-util compat layer (TokioAsyncReadCompatExt) in connect_imap()
//   2. Pin tokio-rustls to 0.24 (matches async-imap's expected interface)
//   3. Use async-imap's built-in TLS support if available
#[cfg(feature = "email")]
pub mod email_channel;

// Feature-gated: need rumqttc for QQ
#[cfg(feature = "qq")]
pub mod qq;

// Feature-gated: need special audio deps

pub mod tts;

pub mod transcription;

pub mod voice_call;

#[cfg(feature = "voice-wake")]
pub mod voice_wake;

// Feature-gated: need rusqlite session storage

pub mod session_sqlite;

// Whatsapp native (HTTP-based, no special deps)
pub mod whatsapp;

// Zalo channels (OA, ZNS, Personal) — HTTP-based, no special deps
pub mod zalo;
pub mod zalo_auth;
pub mod zalo_protocol;

/// Derive a conversation-history key from a channel message.
///
/// The key groups messages into logical conversations. When `thread_ts` is present,
/// the thread root timestamp is included so each thread gets its own history.
pub fn conversation_history_key(msg: &traits::ChannelMessage) -> String {
    match &msg.thread_ts {
        Some(ts) => format!("{}:{}:{}", msg.channel, msg.reply_target, ts),
        None => format!("{}:{}", msg.channel, msg.reply_target),
    }
}

/// Prefix for Slack Block Kit messages.
pub const BLOCK_KIT_PREFIX: &str = "BLOCK_KIT:";

/// Strip tool call XML tags from response text before sending to platforms.
pub fn strip_tool_call_tags(text: &str) -> String {
    // Remove <tool_call>...</tool_call> and <tool_result>...</tool_result> tags
    let re = regex::Regex::new(r"</?(?:tool_call|tool_result|function_call|function_result)[^>]*>").unwrap();
    re.replace_all(text, "").trim().to_string()
}
