# channels-gateway Architecture

## Overview

channels-gateway is a standalone Rust service that bridges messaging platforms to the OpenClaw agent. It runs independently and communicates via HTTP with other OpenClaw services.

## Component Diagram

```
                    ┌───────────────────────────────────────────────┐
                    │              channels-gateway :3200           │
                    │                                               │
                    │  ┌─────────┐ ┌─────────┐ ┌─────────┐        │
                    │  │Telegram │ │Discord  │ │ Slack   │ ...x32 │
                    │  │Adapter  │ │Adapter  │ │Adapter  │        │
                    │  └────┬────┘ └────┬────┘ └────┬────┘        │
                    │       │           │           │              │
                    │  ┌────▼───────────▼───────────▼────┐        │
                    │  │     Channel Trait Interface      │        │
                    │  │  send() / listen() / health()   │        │
                    │  └────────────────┬────────────────┘        │
                    │                   │                          │
                    │  ┌────────────────▼────────────────┐        │
                    │  │       Gateway Orchestrator       │        │
                    │  │  - spawn listeners per channel   │        │
                    │  │  - debounce rapid messages        │        │
                    │  │  - media pipeline                │        │
                    │  │  - forward to agent              │        │
                    │  │  - route responses back          │        │
                    │  └────────────────┬────────────────┘        │
                    │                   │                          │
                    │  ┌────────────────▼────────────────┐        │
                    │  │      Axum HTTP Server            │        │
                    │  │  GET  /health                    │        │
                    │  │  GET  /channels                  │        │
                    │  │  POST /internal/send             │        │
                    │  │  POST /webhooks/:channel         │        │
                    │  └────────────────────────────────┘        │
                    └───────────────────────────────────────────────┘
                                        │
                    ┌───────────────────┼───────────────────┐
                    │                   │                   │
                    ▼                   ▼                   ▼
            SaaS-Core :4000    claude-rust :3100     DuraDX :3001
            (tenant auth)      (agent loop)         (workflows)
```

## Message Flow

### Inbound (Platform → Agent)

```
1. Platform sends message (webhook, WebSocket, or polling detects it)
2. Channel adapter parses platform-specific format → InboundMessage
3. MessageDebouncer accumulates rapid messages (configurable window)
4. MediaPipeline processes attachments (transcribe audio, tag images)
5. Gateway forwards to agent: POST {agent_url}/v1/chat
6. Agent processes, returns response text
7. Gateway calls Channel.send() with response
8. Platform receives formatted reply
```

### Outbound (Any Service → Platform)

```
1. Service calls POST /internal/send with { channel, message }
2. Gateway looks up channel adapter by name
3. Channel.send() formats and delivers to platform API
4. Returns success/error
```

## Channel Adapter Pattern

Every adapter follows the same pattern:

```rust
pub struct TelegramChannel {
    token: String,
    client: reqwest::Client,
    // platform-specific state
}

#[async_trait]
impl Channel for TelegramChannel {
    fn name(&self) -> &str { "telegram" }

    async fn send(&self, message: &OutboundMessage) -> Result<()> {
        // Format for platform (chunk at 4096 chars, Markdown, etc.)
        // POST to platform API
    }

    async fn listen(&self, tx: mpsc::Sender<InboundMessage>) -> Result<()> {
        // Long-poll / WebSocket / webhook receive loop
        // Parse platform events → InboundMessage
        // tx.send(message) to gateway
    }
}
```

**Transport types across adapters:**

| Transport | Channels |
|-----------|----------|
| HTTP long-polling | Telegram, Reddit, Bluesky, Nextcloud Talk |
| WebSocket | Discord, Slack (Socket Mode), Lark, QQ |
| HTTP webhook | DingTalk, WeCom, Webhook, Gmail Push |
| TCP socket | IRC |
| SQLite polling | iMessage |
| Subprocess | Signal (via signal-cli-rest-api), CLI |

## Streaming Delivery

Three modes for how responses reach the user:

| Mode | Behavior | Best For |
|------|----------|----------|
| **Off** | Single final message | Email, SMS-like channels |
| **Partial** | Send draft, edit in-place as tokens arrive | Slack, Discord (feels like typing) |
| **MultiMessage** | Split at paragraph boundaries, send chunks with delays | Telegram (4096 char limit) |

## Debouncing

Users often send multiple rapid messages:
```
User: "hey"           (0ms)
User: "can you help"  (300ms later)
User: "with this bug" (600ms later)
```

Without debouncing, each triggers a separate agent call. The `MessageDebouncer` accumulates messages per sender within a configurable window (default 1500ms) and emits one combined message:

```
Agent receives: "hey\ncan you help\nwith this bug"
```

## Compatibility Layer

Channel adapters were ported from an existing codebase. They reference types from that runtime (Config, Provider, Memory, etc.). The `src/compat/` module provides stub implementations so channels compile standalone.

As OpenClaw services mature, these stubs will be replaced with real integrations:

| Stub | Replace With |
|------|-------------|
| `compat::providers` | AI API Gateway client |
| `compat::memory` | Memorix client |
| `compat::config` | SaaS-Core tenant config |
| `compat::security` | SaaS-Core auth/RBAC |
| `compat::observability` | Prometheus/OTLP |

## Configuration

TOML-based with per-channel sections:

```toml
listen = "0.0.0.0"
port = 3200
agent_url = "http://127.0.0.1:3100"
debounce_ms = 1500

[channels.telegram]
enabled = true
token = "BOT_TOKEN"
allowed_senders = ["12345"]

[channels.slack]
enabled = false
token = "xoxb-..."
```

Environment variables override config file values.

## Deployment

### Standalone binary

```bash
cargo build --release
./target/release/channels-gateway -c channels-gateway.toml
```

### With Docker

```dockerfile
FROM rust:1.87-slim AS builder
WORKDIR /app
COPY . .
RUN cargo build --release

FROM debian:bookworm-slim
COPY --from=builder /app/target/release/channels-gateway /usr/local/bin/
CMD ["channels-gateway"]
```

### Production topology

```
nginx (TLS termination)
  → channels-gateway :3200 (webhook receiver + internal API)
  → SaaS-Core :4000 (tenant routing)
  → claude-rust :3100 (agent)
  → AI API Gateway :8090 (LLM providers)
```
