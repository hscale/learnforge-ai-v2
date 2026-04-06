# Zalo Channels + Full Channel Config

**WHO:** AIKU Viet + Claude Code
**WHAT:** Added 3 Zalo channel adapters (OA, ZNS, Personal), expanded channel-types discovery API from 6→30 types, fixed config form to show required/optional fields per channel type
**WHEN:** 2026-04-06
**WHERE:**
- channels-gateway/src/channels/zalo.rs — new Zalo adapter (OA, ZNS, Personal) with webhook signature verification
- channels-gateway/src/channels/mod.rs — registered zalo module
- channels-gateway/src/admin/handlers.rs — expanded channel_types() from 6→30 entries
- app/src/pages/SettingsChannelsPage.tsx — embedded CHANNEL_CONFIG with required/optional fields, grouped optgroup dropdown
- app/src/workflow/bpms-editors.tsx — expanded channel picker with 12 options including Zalo
**WHY:** Original dropdown only showed 6 hardcoded channels. Email settings had no SMTP config fields. Zalo is critical for Vietnam market (target audience). Config fields were missing because gateway API wasn't connected yet and frontend had no fallback data.
**HOW:**
1. Created Zalo adapter with 3 channel types: OA (v3.0 API, bidirectional), ZNS (template notifications), Personal (social API)
2. Added HMAC-SHA256 webhook signature verification for Zalo OA inbound messages
3. Expanded gateway /admin/channel-types from 6 to 30 entries with required_config + optional_config arrays
4. Embedded CHANNEL_CONFIG map in frontend with all 30 types' required/optional fields as fallback
5. Changed dropdown from flat list to grouped optgroup (Popular, Asia, Social, Collaboration, Messaging, Integration)
6. Required fields marked with red asterisk, optional fields in collapsible <details> section

**FILES:** 5 files (3 in gateway, 2 in frontend)
**PRs:** #68 (zalo + all types), #69 (config fields fix)
**STATUS:** Deployed to production
