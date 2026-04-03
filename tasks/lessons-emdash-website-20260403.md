# Lessons Learned: Emdash Website Deployment

## What went well
- Emdash marketing template provided excellent scaffolding — adapted quickly with brand colors
- Astro 6 SSR builds fast (~7s) and produces small dist (~1.3MB without node_modules)
- SQLite as CMS database simplifies deployment — single file, no external DB needed
- i18n via TypeScript objects works cleanly — type-safe, IDE autocomplete, no runtime overhead

## What was tricky
1. **Node 22 requirement**: Astro 6 requires Node >= 22.12.0. Server had Node 18 from Debian repos. Had to install from nodesource.
2. **npm create emdash interactive**: The scaffolding tool is interactive (prompts), can't run non-interactively. Worked around by cloning the repo and using the marketing template directly.
3. **Astro + @astrojs/node version mismatch**: Initial install got astro 6.0.5 + @astrojs/node 10.0.4 which had an incompatible import (`getAbortControllerCleanup`). Pinning to matching versions (6.1.0 + 10.0.0) fixed it.
4. **Cloudflare SSL Flexible + WebAuthn**: The passkey setup failed with "Security error" because Astro saw HTTP origin (from Cloudflare→nginx→node chain). Required TWO fixes:
   - nginx: `X-Forwarded-Proto https` (hardcoded, not `$scheme`)
   - Astro: `security.allowedDomains` with `{ hostname, protocol }` objects (not strings — schema validation caught this)
5. **allowedDomains format**: Astro's `security.allowedDomains` expects `{ hostname: string, protocol: string }` objects, not URL strings. The build fails with a clear error if you pass strings.

## Key decisions
- Used Emdash CMS over static site generator because it provides admin panel for non-technical content editing
- Kept i18n in TypeScript files (not CMS) because Emdash doesn't natively support multilingual content
- Rendered all marketing content from translation files rather than CMS entries for consistency across languages
- Used URL-prefix routing (/vi/, /zh/) instead of subdomain or cookie-based locale detection for SEO

## Reusable patterns
- Cloudflare SSL Flexible + Astro SSR: always configure both nginx `X-Forwarded-Proto https` AND Astro `security.allowedDomains`
- For Emdash on non-Cloudflare-Workers hosting: use `@astrojs/node` adapter with `mode: "standalone"`, run via `node dist/server/entry.mjs`
- Deploy pattern: build locally, tar dist+data.db+package.json, upload, npm install --omit=dev on server, systemctl restart
