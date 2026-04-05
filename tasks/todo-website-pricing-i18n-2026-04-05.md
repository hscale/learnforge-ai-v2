# W5H Session Summary — Website Pricing & i18n Overhaul

**Date:** 2026-04-05

---

## Who

AIKU Viet (developer), Claude Code (AI assistant)

## What

Complete website overhaul — pricing model fix, multi-language support (6 languages), dark-first high-tech redesign, brand identity integration, and production deployment to isobpms.com.

## When

2026-04-05 (single session)

## Where

- **Source:** `/Volumes/T7Shield/Work2026/bpms/website/templates/marketing/`
- **Production:** `https://isobpms.com` (server 135.181.46.209, systemd `bpms-website`)
- **CMS:** Emdash CMS (Astro 6 SSR + SQLite)

## Why

- Old pricing ($49/workspace/month) was unsustainable — would burn money fast with no profit margin
- Website lacked proper branding (generic "Acme" template), dark theme, and multi-language support
- Hero visual was a random purple blob, not product-related
- Many footer links returned 404
- No language switcher for international audience

## How (Steps)

### 1. Pricing model redesign

Changed from $49/workspace to per-user pricing:

| Tier | Price | Limits |
|------|-------|--------|
| Free | $0 | 3 users, 2 modules |
| Team | $9/user/mo | highlighted |
| Business | $19/user/mo | all modules |
| Enterprise | custom | — |

Updated both marketing and marketing-cloudflare `seed.json` + `Pricing.astro` grid.

### 2. Database disaster & recovery

Accidentally replaced entire `data.db` with fresh seed (lost all CMS customizations). Recovered original seed from git history (`git show 6f6b64f:website/seed/seed.json`), merged with new pricing, fixed schema incompatibilities (bylines, taxonomies, sections format changes).

### 3. Brand identity

Deployed `favicon.svg`, `logo.svg`, `logo-white.svg` from `brand-assets/`. Replaced text logos in header/footer with SVG. Added favicon link tag.

### 4. Hero SVG

Replaced generic purple blob with animated workflow diagram (brand colors, animated particle flow, translucent nodes, "AI designed this workflow" badge, corner accent lines).

### 5. Dark-first high-tech redesign

- Default theme: dark (`#0a0e1a` background)
- Glassmorphism header (backdrop-filter blur)
- Green-tinted grid background
- Glow shadows on buttons/cards
- Brand colors: green `#7bc03b` primary in dark, navy `#132f5e` in light
- Indigo `#4f46e5` accent in dark mode

### 6. HTML rendering fix

Hero headline `<span class='highlight'>` was showing as raw text. Fixed with Astro `set:html` directive.

### 7. Cloudflare SSL fix

Added `security.allowedDomains` to `astro.config.mjs` for WebAuthn passkey registration behind Cloudflare Flexible SSL.

### 8. Multi-language (6 languages)

EN, VI, JA, KO, FR, ZH:

- 14 new translated page entries in `seed.json` (home, pricing, contact x 5 langs)
- 14 new Astro page files under `src/pages/{vi,ja,ko,fr,zh}/`
- Globe icon dropdown language switcher in header
- Full layout i18n: nav links, CTA, footer columns, theme buttons, rights text
- i18n map in `Base.astro` frontmatter with translations for all UI strings
- HTML `lang` attribute set per locale

### 9. 404 fixes

Removed dead footer links (changelog, about, blog, careers, docs, status), replaced with working links.

### 10. Footer cleanup

Removed "Powered by EmDash", replaced with "NetADX AI".

### 11. Multiple production deployments

dist/-only deploys (preserving `data.db`) via tar+scp+systemctl.

---

## Files Changed

| File | Change |
|------|--------|
| `website/templates/marketing/seed/seed.json` | pricing + 14 translated pages (+2267 lines) |
| `website/templates/marketing/src/layouts/Base.astro` | dark theme, i18n, brand, switchers (+502 lines) |
| `website/templates/marketing/src/components/blocks/Hero.astro` | set:html, highlight CSS |
| `website/templates/marketing/src/components/blocks/Pricing.astro` | auto-fit grid |
| `website/templates/marketing/public/hero-visual.svg` | animated workflow diagram |
| `website/templates/marketing/public/favicon.svg` | brand favicon |
| `website/templates/marketing/public/logo.svg` | brand logo |
| `website/templates/marketing/public/logo-white.svg` | white logo |
| `website/templates/marketing/astro.config.mjs` | security.allowedDomains |
| `website/templates/marketing/src/pages/vi/` | index, pricing, contact |
| `website/templates/marketing/src/pages/ja/` | index, pricing, contact |
| `website/templates/marketing/src/pages/ko/` | index, pricing, contact |
| `website/templates/marketing/src/pages/fr/` | index, pricing, contact |
| `website/templates/marketing/src/pages/zh/` | index, pricing, contact |
| `website/templates/marketing-cloudflare/seed/seed.json` | pricing update |
| `website/templates/marketing-cloudflare/src/components/blocks/Pricing.astro` | grid fix |
| `website/templates/marketing-cloudflare/src/components/blocks/Hero.astro` | set:html fix |

---

## Token Estimate

~500K+ tokens across main conversation + 3 sub-agents (route creation, seed translations, codebase exploration)

## Lessons Learned

- **Always back up `data.db` before reseeding** — CMS database is the source of truth once customized
- **Git history is your friend** — `git show <hash>:<path>` recovered the original seed after accidental overwrite
- **Astro `set:html`** — required for rendering HTML in CMS content; default `{}` interpolation escapes HTML
- **Cloudflare Flexible SSL** — breaks WebAuthn origin checks; need `security.allowedDomains` config
- **Deploy dist/ only** — never overwrite `data.db` on production; tar only the built assets
