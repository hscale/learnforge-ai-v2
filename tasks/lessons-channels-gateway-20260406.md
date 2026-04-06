# Lessons: Channels Gateway Integration

**Date:** 2026-04-06

## 1. "Text file busy" race condition (again)

The background SCP command raced with systemctl start during deploy. Must always follow this exact sequence: stop → reset-failed → killall → sleep 2 → rm binary → SCP → chmod → start. Never run deploy steps in background.

## 2. Sidecar pattern is clean for polyglot integration

Rust gateway + Go backend communicate via HTTP only, no shared memory/FFI. Each can be deployed and restarted independently. This keeps the deployment simple and avoids build-time coupling between languages.

## 3. Proxy pattern for admin API keeps frontend simple

Frontend talks to one origin (BPMS /metadata), BPMS proxies to gateway. No CORS issues, no separate auth, RBAC enforcement in one place. Avoids the complexity of having the frontend authenticate with two separate services.

## 4. ForwardMode config is better than hardcoded agent routing

Makes gateway reusable for non-AI contexts (BPM, CRM, helpdesk) without code changes. The enum (Agent|Webhook) lets operators choose the integration style at config time rather than compile time.

## 5. Graceful degradation when gateway is absent

When CHANNELS_GATEWAY_URL is empty, all channel features silently disable — sendEmail falls back to in-app notification, channel CRUD operations are not registered in the metadata handler. No errors, no broken UI, just features that don't appear.
