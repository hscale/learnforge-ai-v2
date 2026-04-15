#![allow(unused, dead_code)]
use serde::{Deserialize, Serialize};
use std::collections::{HashMap, HashSet};
use std::path::PathBuf;
use std::sync::Arc;
use tokio::sync::Mutex;

pub mod pairing {
    use super::*;

    pub struct PairingGuard {
        require_pairing: bool,
        pairing_code: Arc<Mutex<Option<String>>>,
        paired_tokens: Arc<Mutex<HashSet<String>>>,
    }

    impl PairingGuard {
        pub fn new(require_pairing: bool, existing_tokens: &[String]) -> Self {
            Self {
                require_pairing,
                pairing_code: Arc::new(Mutex::new(None)),
                paired_tokens: Arc::new(Mutex::new(existing_tokens.iter().cloned().collect())),
            }
        }

        pub fn pairing_code(&self) -> Option<String> { None }
        pub fn require_pairing(&self) -> bool { self.require_pairing }
        pub async fn try_pair(&self, _code: &str, _token: &str) -> Result<Option<String>, u64> { Ok(Some("paired".to_string())) }
        pub async fn is_paired(&self, _token: &str) -> bool { true }
    }
}

pub use pairing::PairingGuard;

#[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
pub enum AutonomyLevel {
    ReadOnly,
    #[default]
    Supervised,
    Full,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CommandRiskLevel {
    Low,
    Medium,
    High,
}

#[derive(Debug, Clone)]
pub struct SecurityPolicy {
    pub autonomy: AutonomyLevel,
    pub workspace_dir: PathBuf,
    pub workspace_only: bool,
    pub allowed_commands: Vec<String>,
    pub forbidden_paths: Vec<String>,
    pub allowed_roots: Vec<PathBuf>,
    pub max_actions_per_hour: u32,
    pub max_cost_per_day_cents: u32,
    pub require_approval_for_medium_risk: bool,
    pub block_high_risk_commands: bool,
    pub shell_env_passthrough: Vec<String>,
    pub shell_timeout_secs: u64,
}

impl Default for SecurityPolicy {
    fn default() -> Self {
        Self {
            autonomy: AutonomyLevel::Supervised,
            workspace_dir: PathBuf::from("."),
            workspace_only: true,
            allowed_commands: vec![],
            forbidden_paths: vec![],
            allowed_roots: vec![],
            max_actions_per_hour: 100,
            max_cost_per_day_cents: 1000,
            require_approval_for_medium_risk: true,
            block_high_risk_commands: true,
            shell_env_passthrough: vec![],
            shell_timeout_secs: 120,
        }
    }
}
