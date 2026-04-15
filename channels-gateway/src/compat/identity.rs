#![allow(unused, dead_code)]
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize, Default)]
pub struct AieosIdentity {
    pub identity: Option<serde_json::Value>,
    pub psychology: Option<serde_json::Value>,
    pub linguistics: Option<serde_json::Value>,
    pub motivations: Option<serde_json::Value>,
    pub capabilities: Option<serde_json::Value>,
    pub physicality: Option<serde_json::Value>,
    pub history: Option<serde_json::Value>,
    pub interests: Option<serde_json::Value>,
}
