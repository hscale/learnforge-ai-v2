# W5H Summary: ISO BPMS Marketing Website (Emdash CMS)

## Who
- AIKU Viet (developer), NetADX AI (company)

## What
- Rebuilt isobpms.com marketing website using Emdash CMS (Astro 6 SSR)
- Added AI Core section as foundation (AI-first positioning)
- Added multilanguage support: EN, VI, ZH, JA, KO (5 languages × 3 pages = 15 routes)
- Fixed WebAuthn passkey security error (Cloudflare SSL Flexible + proxy trust)

## When
- 2026-04-03

## Where
- Production: https://isobpms.com (server 135.181.46.209)
- CMS Admin: https://isobpms.com/_emdash/admin
- Repository: /Volumes/T7Shield/Work2026/bpms/website/

## Why
- Need a public marketing/landing site separate from the app (app.isobpms.com)
- Position ISO BPMS as AI-first BPM platform
- Reach global audience (Vietnamese, Chinese, Japanese, Korean markets)

## How

### Steps Executed
1. Researched Emdash CMS (Cloudflare's Astro-based WordPress successor)
2. Scaffolded Emdash project in `website/` directory using marketing template
3. Installed Node 22 (required by Astro 6) locally and on server
4. Created brand-themed Base layout with ISO BPMS logos (light/dark variants)
5. Created 6 block components: Hero, Features, Modules, Testimonials, FAQ, Pricing
6. Created hero-visual.svg showing BPM workflow diagram
7. Created seed.json with ISO BPMS marketing content
8. Built and deployed initial site to server 209
9. Configured nginx reverse proxy (port 4000) + systemd service
10. Added AI Core block component with 6 AI capabilities
11. Created i18n system with 5 translation files (~400 keys each)
12. Created LanguageSwitcher component with flag dropdowns
13. Created shared page components (HomePage, PricingPage, ContactPage)
14. Created 15 locale route pages (5 langs × 3 pages)
15. Fixed WebAuthn passkey error:
    - nginx: hardcoded X-Forwarded-Proto to "https"
    - astro.config: added security.allowedDomains for proxy trust

### Architecture
```
isobpms.com → Cloudflare (SSL Flex) → nginx :80 → Node :4000 (Astro SSR)
app.isobpms.com → existing React app (unchanged)
app-api.isobpms.com → existing Go API (unchanged)
```

### Server Files
```
/opt/apps/bpms/website/          Emdash site (dist/, data.db, node_modules/)
/etc/nginx/sites-available/isobpms.com
/etc/systemd/system/bpms-website.service
/var/log/bpms/website.log
```

### Token Usage (estimated)
- Research & exploration: ~15K tokens
- File creation (30+ files): ~40K tokens  
- Build & deploy commands: ~10K tokens
- WebAuthn debug & fix: ~8K tokens
- i18n translations (5 langs): ~25K tokens
- Total estimated: ~98K tokens

### Tech Stack
- Emdash CMS v0.1.0 (Astro 6, Node 22, SQLite)
- @astrojs/node adapter (standalone SSR)
- Phosphor Icons, Inter + Noto Sans CJK fonts
- Brand: Navy #132f5e, Green #7bc03b, Indigo #4f46e5
