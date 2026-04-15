#![allow(unused, dead_code)]
use serde::{Deserialize, Serialize};

pub mod agent {
    use super::*;

    #[derive(Debug, Clone)]
    pub enum TurnEvent {
        Chunk { delta: String },
        Thinking { delta: String },
        ToolCall { name: String, args: serde_json::Value },
        ToolResult { name: String, output: String },
    }

    pub struct Agent;

    impl Agent {
        pub async fn from_config(_config: &crate::compat::config::Config) -> anyhow::Result<Self> {
            Ok(Self)
        }

        pub async fn turn_streamed(
            &self,
            _message: &str,
            _tx: tokio::sync::mpsc::Sender<TurnEvent>,
        ) -> anyhow::Result<String> {
            Ok(String::new())
        }
    }
}

pub mod loop_ {
    pub use super::agent::*;
}

pub use agent::{Agent, TurnEvent};
