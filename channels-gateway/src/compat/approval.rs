#![allow(unused, dead_code)]
use std::collections::HashSet;
use tokio::sync::Mutex;

#[derive(Debug, Clone)]
pub enum ApprovalResponse { Yes, No, Always }

#[derive(Debug, Clone)]
pub struct ApprovalRequest {
    pub tool_name: String,
    pub arguments: serde_json::Value,
}

pub struct ApprovalManager {
    auto_approve: HashSet<String>,
    always_ask: HashSet<String>,
    non_interactive: bool,
    session_allowlist: Mutex<HashSet<String>>,
}

impl ApprovalManager {
    pub fn from_config(_config: &super::config::AutonomyConfig) -> Self {
        Self {
            auto_approve: HashSet::new(),
            always_ask: HashSet::new(),
            non_interactive: false,
            session_allowlist: Mutex::new(HashSet::new()),
        }
    }
    pub fn for_non_interactive(_config: &super::config::AutonomyConfig) -> Self {
        Self {
            auto_approve: HashSet::new(),
            always_ask: HashSet::new(),
            non_interactive: true,
            session_allowlist: Mutex::new(HashSet::new()),
        }
    }
}
