# Lessons Learned — Brand Migration (2026-04-03)

## 1. SCP Fails on Running Binary

When deploying a Go binary to production, the OS locks the file while the process runs. SCP will fail with a "text file busy" error.

**Solution:** `systemctl stop bpms-api` → `scp` binary → `chmod +x` → `systemctl start bpms-api`

## 2. SSH Credentials Location

Production server (135.181.46.209) credentials are stored in `../operations/ssh-scripts/ssh-209.sh`, not inline in CLAUDE.md. Always source credentials from that script rather than hardcoding or guessing.

## 3. Brand Asset Structure

Follow the parent brand (`netadx.ai/brand-assets/`) directory structure for consistency across products:

```
brand-assets/
  logo/
  colors/
  templates/svg/
  README.md
  brand-config.json
  *-brand.css
```

## 4. Inline SVG for Small Logos

For sidebar and login branding, inline SVG directly in JSX is better than importing an SVG file — avoids extra HTTP requests and works cleanly with React's rendering pipeline. Use the favicon SVG viewBox (`0 0 64 64`) scaled to the needed display size.
