#![allow(unused, dead_code)]
use async_trait::async_trait;
use serde::{Deserialize, Serialize};

pub mod compatible {
    use super::*;

    #[derive(Debug, Clone, Copy)]
    pub enum AuthStyle {
        Bearer,
        Header,
        Query,
    }

    pub struct OpenAiCompatibleProvider {
        name: String,
        base_url: String,
        api_key: Option<String>,
        auth_style: AuthStyle,
    }

    impl OpenAiCompatibleProvider {
        pub fn new(
            name: &str,
            base_url: &str,
            api_key: Option<&str>,
            auth_style: AuthStyle,
        ) -> Self {
            Self {
                name: name.to_string(),
                base_url: base_url.to_string(),
                api_key: api_key.map(|s| s.to_string()),
                auth_style,
            }
        }

        pub fn supports_vision(&self) -> bool {
            false
        }
    }

    #[async_trait::async_trait]
    impl Provider for OpenAiCompatibleProvider {
        fn capabilities(&self) -> ProviderCapabilities {
            ProviderCapabilities::default()
        }
        async fn simple_chat(&self, _message: &str, _model: &str, _temperature: f64) -> anyhow::Result<String> {
            anyhow::bail!("stub")
        }
        async fn chat_with_system(&self, _system_prompt: Option<&str>, _message: &str, _model: &str, _temperature: f64) -> anyhow::Result<String> {
            anyhow::bail!("stub")
        }
        async fn chat_with_history(&self, _messages: &[ChatMessage], _model: &str, _temperature: f64) -> anyhow::Result<String> {
            anyhow::bail!("stub")
        }
    }
}

pub mod reliable {
    pub fn scope_provider_fallback(_provider: &str) {}
    pub fn take_last_provider_fallback() -> Option<String> { None }
}

pub mod traits {
    pub use super::*;
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct ChatMessage {
    pub role: String,
    pub content: String,
}

impl ChatMessage {
    pub fn user(content: impl Into<String>) -> Self {
        Self { role: "user".into(), content: content.into() }
    }
    pub fn assistant(content: impl Into<String>) -> Self {
        Self { role: "assistant".into(), content: content.into() }
    }
    pub fn system(content: impl Into<String>) -> Self {
        Self { role: "system".into(), content: content.into() }
    }
}

#[derive(Debug, Clone, Default)]
pub struct ChatResponse {
    pub text: Option<String>,
    pub tool_calls: Vec<ToolCall>,
    pub usage: Option<TokenUsage>,
    pub reasoning_content: Option<String>,
}

#[derive(Debug, Clone)]
pub struct ToolCall {
    pub id: String,
    pub name: String,
    pub arguments: String,
}

#[derive(Debug, Clone, Default)]
pub struct TokenUsage {
    pub input_tokens: Option<u64>,
    pub output_tokens: Option<u64>,
    pub cached_input_tokens: Option<u64>,
}

#[derive(Debug, Clone, Default)]
pub struct ProviderCapabilities {
    pub native_tool_calling: bool,
    pub vision: bool,
    pub prompt_caching: bool,
}

pub struct ChatRequest<'a> {
    pub system_prompt: Option<&'a str>,
    pub messages: &'a [ChatMessage],
    pub tools: Option<serde_json::Value>,
}

#[async_trait]
pub trait Provider: Send + Sync {
    fn capabilities(&self) -> ProviderCapabilities;
    async fn simple_chat(&self, message: &str, model: &str, temperature: f64) -> anyhow::Result<String>;
    async fn chat_with_system(&self, system_prompt: Option<&str>, message: &str, model: &str, temperature: f64) -> anyhow::Result<String>;
    async fn chat_with_history(&self, messages: &[ChatMessage], model: &str, temperature: f64) -> anyhow::Result<String>;
    fn supports_native_tools(&self) -> bool { false }
    fn supports_vision(&self) -> bool { false }
    fn supports_streaming(&self) -> bool { false }
}

/// Sanitize provider error messages (remove API keys, etc.)
pub fn sanitize_api_error(error: &str) -> String {
    error.to_string()
}
