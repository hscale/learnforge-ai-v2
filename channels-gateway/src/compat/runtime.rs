#![allow(unused, dead_code)]

#[async_trait::async_trait]
pub trait Runtime: Send + Sync {
    async fn execute_command(&self, command: &str) -> anyhow::Result<String>;
}
