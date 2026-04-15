# channels-gateway

Standalone messaging channel gateway for the OpenClaw platform. Bridges 32 messaging platforms to the OpenClaw agent service via a unified `Channel` trait and HTTP internal API.

## Features

- **32 channel adapters** — Telegram, Discord, Slack, WhatsApp, Matrix, Signal, Email, Bluesky, Nostr, and 23 more
- **Multi-tenant SaaS** — per-tenant channel instances with PostgreSQL storage, admin REST API, encrypted secrets
- **No platform SDKs** — all adapters use raw HTTP/WebSocket for portability
- **Message debouncing** — accumulates rapid messages per sender before forwarding
- **Media pipeline** — audio transcription, image annotation, video tagging
- **Streaming modes** — single response, draft edits, or multi-message delivery
- **Internal API** — any OpenClaw service (agent, DuraDX, SaaS-Core) can send messages through any channel
- **Admin API** — REST CRUD for channel instances, health checks, channel-type discovery
- **Dual config mode** — TOML file (dev/self-hosted) or PostgreSQL database (SaaS)
- **UI component library** — reusable React components for channel management (`@clawr/channels-ui`)
- **Feature-gated** — heavy dependencies (Matrix SDK, MQTT, etc.) behind Cargo features

## Quick Start

```bash
# Build
cargo build --release

# Run with config
./target/release/channels-gateway -c channels-gateway.toml

# Run with defaults (no channels enabled)
./target/release/channels-gateway
```

## Configuration

Copy and edit `channels-gateway.toml`:

```toml
listen = "0.0.0.0"
port = 3200
agent_url = "http://127.0.0.1:3100"
debounce_ms = 1500

[channels.telegram]
enabled = true
token = "123456:ABC-DEF..."
allowed_senders = []  # empty = allow all

[channels.discord]
enabled = true
token = "bot-token-here"

[channels.slack]
enabled = true
token = "xoxb-..."
```

### Database Mode (Multi-Tenant SaaS)

```toml
config_mode = "database"
database_url = "postgres://user:pass@localhost/openclaw"
admin_auth_token = "your-secret-token"
encryption_key = "64-hex-char-aes256-key"
```

```bash
# Run migration first
psql $DATABASE_URL -f migrations/001_channel_instances.sql

# Start in database mode
DATABASE_URL="postgres://..." CONFIG_MODE=database ./channels-gateway
```

## API

### Core Endpoints

| Endpoint | Description |
|----------|-------------|
| `GET /health` | Health check |
| `GET /channels` | List active channels with health status |
| `POST /internal/send` | Send a message through a channel |
| `POST /webhooks/:channel` | Receive platform webhooks |

### Admin API (database mode only, requires Bearer token)

| Endpoint | Description |
|----------|-------------|
| `POST /admin/channels` | Create channel instance for a tenant |
| `GET /admin/channels?tenant_id=X` | List channels for a tenant |
| `GET /admin/channels/{id}` | Get channel details |
| `PUT /admin/channels/{id}` | Update channel config |
| `DELETE /admin/channels/{id}` | Delete channel instance |
| `GET /admin/channels/{id}/health` | Check channel health |
| `GET /admin/channel-types` | List supported channel types + required fields |

### Send a message (any service can call this)

```bash
curl -X POST http://localhost:3200/internal/send \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "telegram",
    "message": {
      "content": "Your video is ready!",
      "recipient": "12345678"
    }
  }'
```

## Channel Adapters

### Always Compiled

Telegram, Discord, Slack, WhatsApp, Webhook, Bluesky, Reddit, Twitter/X, Signal, Lark/Feishu, DingTalk, WeCom, Mattermost, Nextcloud Talk, Notion, iMessage, Gmail Push, IRC, Linq, Wati, Mochat, ClawdTalk, ACP Server, CLI

### Feature-Gated

| Feature | Channels | Extra Deps |
|---------|----------|------------|
| `mqtt` | MQTT | rumqttc |
| `matrix` | Matrix | matrix-sdk |
| `nostr` | Nostr | nostr-sdk |
| `whatsapp-web` | WhatsApp Web | wa-rs |
| `email` | Email (IMAP/SMTP) | lettre, async-imap, mail-parser |
| `qq` | QQ | rumqttc |

Enable with: `cargo build --features "mqtt,matrix"`

## Architecture

```
Platform (Telegram/Discord/etc.)
    │
    ▼
channels-gateway :3200
    ├── Channel.listen() — long-poll / WebSocket / webhook
    ├── MessageDebouncer — coalesce rapid messages
    ├── MediaPipeline — transcribe audio, tag images
    │
    ▼ POST /internal/messages
SaaS-Core :4000
    ├── JWT validation, tenant lookup
    ├── Rate limiting
    │
    ▼ POST /v1/chat
claude-rust (agent) :3100
    ├── Agent loop, tools, safety
    │
    ▼ response
SaaS-Core → channels-gateway
    │
    ▼ Channel.send()
Platform
```

Any OpenClaw service can call `POST /internal/send` to deliver messages — not just the agent. DuraDX workflow steps, SaaS-Core notifications, and scheduled tasks can all push messages through any channel.

## Project Structure

```
src/
├── main.rs          Entry point, config loading, channel registration
├── traits.rs        Gateway Channel trait (InboundMessage/OutboundMessage)
├── types.rs         Core message types, MediaAttachment, StreamMode
├── config.rs        TOML configuration
├── debounce.rs      Per-sender message debouncing
├── gateway.rs       Orchestrator — lifecycle, routing, agent forwarding
├── server.rs        Axum HTTP server (webhooks, internal API, health)
├── compat/          Stub types for standalone compilation
│   ├── config.rs    Config types (StreamMode, TTS, STT, etc.)
│   ├── providers.rs LLM provider stubs (ChatMessage, Provider trait)
│   ├── memory.rs    Memory trait stubs
│   ├── security.rs  PairingGuard, SecurityPolicy stubs
│   └── ...          agent, observability, sop, approval, tools, etc.
└── channels/        32 platform adapters + utilities
    ├── telegram.rs  Telegram Bot API (HTTP long-polling)
    ├── discord.rs   Discord Gateway (WebSocket)
    ├── slack.rs     Slack (Socket Mode / polling)
    ├── whatsapp.rs  WhatsApp Cloud API
    ├── ...          28 more adapters
    ├── media_pipeline.rs   Audio/image/video processing
    ├── transcription.rs    Speech-to-text (6 providers)
    ├── tts.rs              Text-to-speech (5 providers)
    └── mod.rs              Module registry with feature gates
```

## License

Part of the OpenClaw platform.
