# Lessons — Zalo Channels + Full Channel Config

**Date:** 2026-04-06

1. **Always embed config field metadata in frontend as fallback** — can't rely on gateway API being connected during first setup. The gateway's /admin/channel-types is the source of truth, but frontend needs a static mirror.

2. **Use optgroup for large select lists** — 30+ flat options are unusable. Grouped by category (Popular/Asia/Social/etc.) makes selection fast.

3. **Distinguish required vs optional config** — showing all fields flat confuses users. Required fields with asterisk + optional in collapsible section is the right UX.

4. **Zalo has 3 distinct channel types, not one** — OA (bidirectional customer chat), ZNS (transactional templates), Personal (social messaging). Each has different auth and capabilities. Don't collapse into one "Zalo" entry.

5. **Webhook signature verification is critical for Zalo** — X-ZEvent-Signature header, HMAC-SHA256 with OA_Secret_Key. Must respond within 2 seconds.
