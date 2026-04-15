#![allow(unused, dead_code)]
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::path::PathBuf;

pub mod schema {
    use super::*;

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct VoiceWakeConfig {
        pub enabled: bool,
        pub provider: String,
        pub model_path: Option<String>,
        pub access_key: Option<String>,
        pub keywords: Vec<String>,
        pub sensitivity: f64,
        pub energy_threshold: f32,
        pub silence_timeout_ms: u32,
        pub max_capture_secs: u32,
        pub wake_word: String,
    }

    #[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
    pub enum LarkReceiveMode {
        #[default]
        Webhook,
        Websocket,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct MochatConfig {
        #[serde(default)]
        pub api_url: String,
        #[serde(default)]
        pub api_token: String,
        #[serde(default)]
        pub token: Option<String>,
        #[serde(default)]
        pub allowed_users: Vec<String>,
        #[serde(default = "MochatConfig::default_poll_interval")]
        pub poll_interval_secs: u64,
    }

    impl MochatConfig {
        fn default_poll_interval() -> u64 { 5 }
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct DingTalkConfig {
        pub app_key: Option<String>,
        pub app_secret: Option<String>,
        pub agent_id: Option<String>,
        pub token: Option<String>,
        pub aes_key: Option<String>,
        pub robot_code: Option<String>,
        pub client_id: String,
        pub client_secret: String,
        pub allowed_users: Vec<String>,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct TwitterConfig {
        pub api_key: Option<String>,
        pub api_secret: Option<String>,
        pub access_token: Option<String>,
        pub access_secret: Option<String>,
        pub bearer_token: String,
        pub allowed_users: Vec<String>,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct WeComConfig {
        pub corp_id: Option<String>,
        pub agent_id: Option<String>,
        pub secret: Option<String>,
        pub token: Option<String>,
        pub aes_key: Option<String>,
        pub webhook_key: String,
        pub allowed_users: Vec<String>,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct QQConfig {
        pub app_id: Option<String>,
        pub token: Option<String>,
        pub secret: Option<String>,
    }

    #[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
    pub enum WhatsAppWebMode {
        #[default]
        Multi,
        Legacy,
    }

    #[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
    pub enum WhatsAppChatPolicy {
        #[default]
        AllowAll,
        AllowList,
        DenyAll,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct LarkConfig {
        pub app_id: String,
        pub app_secret: String,
        pub verification_token: Option<String>,
        pub encrypt_key: Option<String>,
        pub receive_mode: LarkReceiveMode,
        pub allowed_users: Vec<String>,
        pub proxy_url: Option<String>,
        pub port: Option<u16>,
        pub mention_only: bool,
        pub use_feishu: bool,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct FeishuConfig {
        pub app_id: String,
        pub app_secret: String,
        pub verification_token: Option<String>,
        pub encrypt_key: Option<String>,
        pub receive_mode: LarkReceiveMode,
        pub allowed_users: Vec<String>,
        pub proxy_url: Option<String>,
        pub port: Option<u16>,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct TelegramConfig {
        pub token: Option<String>,
        pub allowed_users: Vec<String>,
        pub proxy_url: Option<String>,
        pub webhook_url: Option<String>,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct DiscordConfig {
        pub token: Option<String>,
        pub guild_id: Option<String>,
        pub channel_id: Option<String>,
        pub allowed_users: Vec<String>,
    }

    #[derive(Debug, Clone, Serialize, Deserialize, Default)]
    pub struct SlackConfig {
        pub bot_token: Option<String>,
        pub app_token: Option<String>,
        pub channel_id: Option<String>,
        pub allowed_users: Vec<String>,
    }
}

/// Build an HTTP client with proxy and custom timeout for channel use.
pub fn build_channel_proxy_client(_label: &str, _proxy_url: Option<&str>) -> reqwest::Client {
    reqwest::Client::builder()
        .timeout(std::time::Duration::from_secs(30))
        .build()
        .unwrap_or_default()
}

/// Build an HTTP client with proxy and custom timeouts.
pub fn build_channel_proxy_client_with_timeouts(
    _label: &str,
    _proxy_url: Option<&str>,
    _connect_timeout_secs: u64,
    _read_timeout_secs: u64,
) -> reqwest::Client {
    reqwest::Client::builder()
        .timeout(std::time::Duration::from_secs(_read_timeout_secs))
        .connect_timeout(std::time::Duration::from_secs(_connect_timeout_secs))
        .build()
        .unwrap_or_default()
}

/// Build runtime proxy client.
pub fn build_runtime_proxy_client(_label: &str) -> reqwest::Client {
    reqwest::Client::new()
}

/// Apply proxy to a WebSocket connector builder (no-op in standalone mode).
pub fn apply_channel_proxy_to_builder(
    _builder: reqwest::ClientBuilder,
    _label: &str,
    _proxy_url: Option<&str>,
) -> reqwest::ClientBuilder {
    _builder
}

/// Connect WebSocket with optional proxy.
pub async fn ws_connect_with_proxy(
    url: &str,
    _label: &str,
    _proxy_url: Option<&str>,
) -> anyhow::Result<(
    tokio_tungstenite::WebSocketStream<tokio_tungstenite::MaybeTlsStream<tokio::net::TcpStream>>,
    http::Response<Option<Vec<u8>>>,
)> {
    let (ws, resp) = tokio_tungstenite::connect_async(url).await?;
    Ok((ws, resp))
}

pub mod traits {
    pub trait ChannelConfig {
        fn name() -> &'static str;
        fn desc() -> &'static str;
    }
}

pub use traits::ChannelConfig;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum StreamMode {
    #[default]
    Off,
    Partial,
    MultiMessage,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct MediaPipelineConfig {
    pub enabled: bool,
    pub transcribe_audio: bool,
    pub describe_images: bool,
    pub summarize_video: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TranscriptionConfig {
    pub enabled: bool,
    pub default_provider: String,
    pub api_key: Option<String>,
    pub api_url: String,
    pub model: String,
    pub language: Option<String>,
    pub initial_prompt: Option<String>,
    pub max_duration_secs: u64,
    pub openai: Option<OpenAiSttConfig>,
    pub deepgram: Option<DeepgramSttConfig>,
    pub assemblyai: Option<AssemblyAiSttConfig>,
    pub google: Option<GoogleSttConfig>,
    pub local_whisper: Option<LocalWhisperConfig>,
    pub transcribe_non_ptt_audio: bool,
}

impl Default for TranscriptionConfig {
    fn default() -> Self {
        Self {
            enabled: false,
            default_provider: "groq".into(),
            api_key: None,
            api_url: "https://api.groq.com/openai/v1/audio/transcriptions".into(),
            model: "whisper-large-v3".into(),
            language: None,
            initial_prompt: None,
            max_duration_secs: 300,
            openai: None,
            deepgram: None,
            assemblyai: None,
            google: None,
            local_whisper: None,
            transcribe_non_ptt_audio: false,
        }
    }
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct OpenAiTtsConfig {
    pub api_key: Option<String>,
    pub api_url: Option<String>,
    pub model: String,
    pub voice: Option<String>,
    pub speed: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct ElevenLabsTtsConfig {
    pub api_key: Option<String>,
    pub voice_id: Option<String>,
    pub model_id: String,
    pub stability: f64,
    pub similarity_boost: f64,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct GoogleTtsConfig {
    pub api_key: Option<String>,
    pub language_code: String,
    pub voice_name: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct EdgeTtsConfig {
    pub binary_path: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct PiperTtsConfig {
    pub api_url: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct OpenAiSttConfig {
    pub api_key: Option<String>,
    pub model: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct DeepgramSttConfig {
    pub api_key: Option<String>,
    pub model: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct AssemblyAiSttConfig {
    pub api_key: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct GoogleSttConfig {
    pub api_key: Option<String>,
    pub language_code: String,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct LocalWhisperConfig {
    pub url: String,
    pub bearer_token: Option<String>,
    pub max_audio_bytes: usize,
    pub timeout_secs: u64,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct TtsConfig {
    pub enabled: bool,
    pub default_provider: String,
    pub default_voice: String,
    pub default_format: String,
    pub max_text_length: usize,
    pub openai: Option<OpenAiTtsConfig>,
    pub elevenlabs: Option<ElevenLabsTtsConfig>,
    pub google: Option<GoogleTtsConfig>,
    pub edge: Option<EdgeTtsConfig>,
    pub piper: Option<PiperTtsConfig>,
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct MqttConfig {
    pub broker_url: String,
    pub client_id: String,
    pub topics: Vec<String>,
    pub qos: u8,
    pub username: Option<String>,
    pub password: Option<String>,
    pub use_tls: bool,
    pub keep_alive_secs: u64,
}

impl Default for MqttConfig {
    fn default() -> Self {
        Self {
            broker_url: "mqtt://localhost:1883".into(),
            client_id: "channels-gateway".into(),
            topics: vec![],
            qos: 0,
            username: None,
            password: None,
            use_tls: false,
            keep_alive_secs: 60,
        }
    }
}

impl traits::ChannelConfig for MqttConfig {
    fn name() -> &'static str { "MQTT" }
    fn desc() -> &'static str { "MQTT SOP Listener" }
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct ProxyConfig {
    pub http_proxy: Option<String>,
    pub socks_proxy: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct GatewayConfig {
    pub enabled: bool,
    pub host: String,
    pub port: u16,
    pub token: Option<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct AgentConfig {
    pub system_prompt: Option<String>,
    pub max_turns: usize,
    pub max_tool_calls_per_turn: usize,
    pub context_window: usize,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct MemoryConfig {
    pub backend: String,
    pub auto_save: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct AutonomyConfig {
    pub level: String,
    pub auto_approve: Vec<String>,
    pub always_ask: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct SecurityConfig {
    pub workspace_only: bool,
    pub allowed_commands: Vec<String>,
    pub forbidden_paths: Vec<String>,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct ObservabilityConfig {
    pub prometheus: bool,
    pub otlp: bool,
}

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct ChannelsConfig {
    pub debounce_ms: u64,
    pub stream_mode: StreamMode,
    pub message_history_limit: usize,
    pub conversation_ttl_hours: u64,
    pub telegram: Option<schema::TelegramConfig>,
    pub discord: Option<schema::DiscordConfig>,
    pub slack: Option<schema::SlackConfig>,
    pub lark: Option<schema::LarkConfig>,
    pub feishu: Option<schema::FeishuConfig>,
}

/// Main Config struct — mirrors OpenClaw's Config with all fields channels may access.
#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct Config {
    pub workspace_dir: PathBuf,
    pub config_path: PathBuf,
    pub api_key: Option<String>,
    pub api_url: Option<String>,
    pub api_path: Option<String>,
    pub default_provider: Option<String>,
    pub default_model: Option<String>,
    pub default_temperature: f64,
    pub provider_timeout_secs: u64,
    pub provider_max_tokens: Option<u32>,
    pub extra_headers: HashMap<String, String>,
    pub proxy: ProxyConfig,
    pub observability: ObservabilityConfig,
    pub autonomy: AutonomyConfig,
    pub security: SecurityConfig,
    pub agent: AgentConfig,
    pub memory: MemoryConfig,
    pub channels_config: ChannelsConfig,
    pub gateway: GatewayConfig,
    pub transcription: TranscriptionConfig,
    pub tts: TtsConfig,
    pub media_pipeline: MediaPipelineConfig,
    pub mqtt: Option<MqttConfig>,
    pub voice_wake: Option<schema::VoiceWakeConfig>,
    pub locale: String,
    pub name: String,
}

impl Config {
    /// Build an HTTP client respecting proxy settings.
    pub fn build_http_client(&self) -> reqwest::Client {
        reqwest::Client::new()
    }

    /// Build a WebSocket-compatible HTTP client.
    pub fn build_channel_proxy_client(&self) -> reqwest::Client {
        reqwest::Client::new()
    }

    /// Get stream mode for channels.
    pub fn stream_mode(&self) -> StreamMode {
        self.channels_config.stream_mode
    }

    /// Save config (no-op in standalone mode).
    pub async fn save(&self) -> anyhow::Result<()> { Ok(()) }
}
