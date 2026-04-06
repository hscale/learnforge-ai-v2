# W5H: Channels Gateway Integration

**Date:** 2026-04-06

## WHO
- AIKU Viet (developer)
- Claude Code (AI assistant)

## WHAT
Integrated channels-gateway (Rust sidecar, 32 messaging platforms) into BPMS as an omnichannel messaging layer.

## WHEN
2026-04-06

## WHERE
- `channels-gateway/src/` (config.rs, gateway.rs, server.rs) — Rust gateway
- `backend/internal/` (channel/, config/, engine/, graphql/) — Go backend
- `app/src/` (pages/, components/, workflow/, i18n/) — React frontend

## WHY
BPMS workflow actions (sendEmail, sendNotification) were stubbed as in-app-only notifications. Channels gateway provides 32 real platform adapters (Telegram, Slack, Discord, Email, WhatsApp, etc.) with debouncing, health checks, and multi-tenant encryption.

## HOW

### Phase 1: Gateway enhancements
- Added ForwardMode enum (Agent|Webhook) + forward_url config
- Added forward_to_webhook() method
- Enhanced SendRequest with tenant_id/channel_type

### Phase 2: Backend integration
- Added ChannelsConfig (CHANNELS_GATEWAY_URL env)
- Added SendChannelAction workflow handler
- Added channel/service.go proxy to gateway admin API
- Added channel_webhook_handler.go for inbound messages
- Added ChannelMessageReceived event type
- Added 6 metadata operations (channels, channelTypes, createChannel, updateChannel, deleteChannel, testChannel)

### Phase 3: Frontend
- SettingsChannelsPage.tsx (CRUD + health check UI)
- sendChannel action node + channelMessage trigger node in workflow builder
- Property editors for channel nodes
- Settings nav item
- 9 i18n keys EN+VI

## FILES CHANGED
17 files total (12 modified, 5 new):
- Gateway (Rust): 3 files modified
- Backend (Go): 7 files modified, 3 new files
- Frontend (React): 5 files modified, 1 new file
- Total: ~800 lines added

## STEPS
6 phases executed sequentially, all compiled clean.

## STATUS
Deployed to production (app.isobpms.com). Gateway not yet activated (needs CHANNELS_GATEWAY_URL env on server).
