# channels-gateway API Reference

Base URL: `http://localhost:3200`

## Endpoints

### GET /health

Health check.

**Response:** `200 OK` with body `ok`

---

### GET /channels

List all registered channels with their health status.

**Response:**
```json
{
  "channels": [
    {
      "name": "telegram",
      "healthy": true,
      "supports_drafts": false,
      "supports_multi_message": true
    },
    {
      "name": "discord",
      "healthy": true,
      "supports_drafts": true,
      "supports_multi_message": true
    }
  ]
}
```

---

### POST /internal/send

Send a message through a specific channel. Can be called by any OpenClaw service.

**Request:**
```json
{
  "channel": "telegram",
  "message": {
    "content": "Hello from OpenClaw!",
    "recipient": "12345678",
    "subject": null,
    "thread_ts": null,
    "attachments": []
  }
}
```

**Response:**
```json
{ "status": "sent" }
```

**Errors:**
- `400` — Unknown channel or send failure

**Example — DuraDX workflow notifies user:**
```bash
curl -X POST http://channels-gateway:3200/internal/send \
  -H "Content-Type: application/json" \
  -d '{
    "channel": "slack",
    "message": {
      "content": "Workflow *video-pipeline* completed. Output: https://...",
      "recipient": "C01234567",
      "thread_ts": "1234567890.123456"
    }
  }'
```

---

### POST /webhooks/:channel

Receive inbound webhooks from messaging platforms. The raw body is forwarded to the channel's webhook handler.

**Path params:**
- `channel` — channel name (e.g. `telegram`, `slack`, `dingtalk`)

**Request:** Platform-specific JSON payload

**Response:**
```json
{ "ok": true }
```

**Example — Telegram webhook:**
```
POST /webhooks/telegram
Content-Type: application/json

{
  "update_id": 123456,
  "message": {
    "message_id": 1,
    "from": { "id": 12345, "first_name": "Alice" },
    "chat": { "id": 12345 },
    "text": "Hello bot"
  }
}
```

## Message Types

### InboundMessage (platform → gateway)

```json
{
  "id": "msg_123",
  "sender": "user_456",
  "reply_target": "chat_789",
  "content": "Hello!",
  "channel": "telegram",
  "timestamp": 1712345678,
  "thread_ts": null,
  "interruption_scope_id": null,
  "attachments": []
}
```

### OutboundMessage (gateway → platform)

```json
{
  "content": "Here is your answer...",
  "recipient": "chat_789",
  "subject": null,
  "thread_ts": "thread_123",
  "attachments": []
}
```

### MediaAttachment

```json
{
  "file_name": "voice.ogg",
  "data": "<base64-encoded bytes>",
  "mime_type": "audio/ogg"
}
```
