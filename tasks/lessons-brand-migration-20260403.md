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

## 5. Audit All Auth Pages

When branding login page, always check signup page too — they share the same visual pattern but are separate components. Easy to miss one.

## 6. Dark Theme Primary Must Match Brand

The dark theme had leftover purple (#7c3aed) from Vite template as --primary. Must update to brand accent (#4f46e5) or it looks inconsistent when toggling themes.

## 7. PWA Manifest for Mobile Branding

Adding manifest.json with theme_color and short_name ensures the app looks branded when added to home screen or shown in app switchers. Takes 2 minutes, big impact.

## 8. Clean Dead Scaffold Files

Vite generates App.css, react.svg, vite.svg on init. If unused (grep for imports), delete them — they confuse future audits and bloat the repo.
