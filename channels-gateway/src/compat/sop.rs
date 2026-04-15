#![allow(unused, dead_code)]
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::path::Path;

pub mod types {
    use super::*;

    #[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
    pub enum SopPriority { Low, #[default] Normal, High, Critical }

    #[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize, Default)]
    pub enum SopExecutionMode { Auto, #[default] Supervised, StepByStep, PriorityBased, Deterministic }

    #[derive(Debug, Clone, Copy, PartialEq, Eq, Serialize, Deserialize)]
    pub enum SopTriggerSource { Mqtt, Webhook, Cron, Peripheral, Manual }

    #[derive(Debug, Clone, Serialize, Deserialize)]
    pub struct SopEvent {
        pub source: SopTriggerSource,
        pub topic: Option<String>,
        pub payload: Option<String>,
        pub timestamp: String,
    }
}

pub mod engine {
    use super::*;

    pub struct SopEngine;

    impl SopEngine {
        pub fn new() -> Self { Self }
        pub fn match_trigger(&self, _event: &types::SopEvent) -> Vec<()> { vec![] }
        pub fn can_start(&self, _name: &str) -> bool { true }
    }

    pub fn now_iso8601() -> String {
        chrono::Utc::now().to_rfc3339()
    }
}

pub mod dispatch {
    pub fn dispatch_sop_event(_event: &super::types::SopEvent) {}
    pub fn process_headless_results(_results: &[String]) {}
}

pub mod audit {
    pub struct SopAuditLogger;
    impl SopAuditLogger {
        pub fn new() -> Self { Self }
        pub fn log(&self, _msg: &str) {}
    }
}

pub use types::*;
pub use engine::SopEngine;
