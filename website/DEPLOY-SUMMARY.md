# Deploy Summary — 2026-04-03 CMS + Blog Migration

## W5H

| Question | Answer |
|----------|--------|
| **What** | Migrated marketing pages (home, pricing, contact) to CMS-driven content via Emdash; added blog system, taxonomy archives, search, RSS feed |
| **Why** | Enable non-developer content editing via Emdash admin panel; add blog for SEO and content marketing |
| **Who** | AIKU Viet |
| **When** | 2026-04-03 |
| **Where** | `/Volumes/T7Shield/Work2026/bpms/website/` — deploys to isobpms.com (server 135.181.46.209) |
| **How** | Astro SSR pages calling Emdash CMS APIs (`getEmDashEntry`, `getEmDashCollection`, `getEntryTerms`) |

## Files Created

| File | Purpose |
|------|---------|
| `src/pages/posts/index.astro` | Blog listing page (3-column grid) |
| `src/pages/posts/[slug].astro` | Blog post detail (content + sidebar + related posts + comments) |
| `src/pages/tag/[slug].astro` | Tag archive page |
| `src/pages/category/[slug].astro` | Category archive page |
| `src/pages/pages/[slug].astro` | Dynamic CMS pages |
| `src/pages/search.astro` | Search page with LiveSearch |
| `src/pages/rss.xml.ts` | RSS 2.0 feed (latest 20 posts) |
| `src/components/PostCard.astro` | Reusable blog card component |
| `src/components/TagList.astro` | Tag pill links component |
| `src/utils/reading-time.ts` | Reading time calculator for Portable Text |

## Files Modified

| File | Change |
|------|--------|
| `src/pages/index.astro` | Static HomePage import replaced with CMS-driven getEmDashEntry + MarketingBlocks |
| `src/pages/pricing.astro` | Static PricingPage import replaced with CMS-driven getEmDashEntry + MarketingBlocks |
| `src/pages/contact.astro` | Static ContactPage import replaced with CMS content + server-side form |
| `src/pages/404.astro` | Actions changed: removed "Contact us", added "Read blog" + "Search" |

## Deploy Steps

1. Build the site: `npx astro build`
2. Upload build output to server: `tar czf /tmp/site.tar.gz -C dist . && scp /tmp/site.tar.gz root@135.181.46.209:/tmp/`
3. Deploy on server: `ssh root@135.181.46.209 "cd /opt/apps/bpms/frontend && rm -rf * && tar xzf /tmp/site.tar.gz"`
4. Verify: Open https://isobpms.com, /posts, /search, /rss.xml

## Prerequisites

- Emdash CMS must be configured and running (content collections: `pages`, `posts`, taxonomies: `tags`, `categories`)
- CMS pages "home", "pricing", "contact" should exist in Emdash admin for content to render (fallback empty states provided)
