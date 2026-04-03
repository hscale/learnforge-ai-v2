# Changelog

## 2026-04-03

### Added
- **CMS-driven pages**: `index.astro`, `pricing.astro`, and `contact.astro` now fetch content from Emdash CMS via `getEmDashEntry` with cache hints, replacing static component imports
- **Contact form**: Server-side POST handling with field validation (name, email, message required), error states, and success confirmation with "Send another message" flow
- **Blog system**: Full blog listing (`/posts`), post detail (`/posts/[slug]`), with reading time calculation, related posts (same category), comments, sidebar widget area, and prose typography
- **Taxonomy archives**: Tag (`/tag/[slug]`) and category (`/category/[slug]`) archive pages with 3-column responsive post grids and post counts
- **Dynamic CMS pages**: Catch-all `/pages/[slug]` route rendering Emdash Portable Text content with prose styles
- **Search page**: `/search` with Emdash `LiveSearch` component searching across posts and pages collections
- **RSS feed**: `/rss.xml` generating RSS 2.0 with Atom self-link, latest 20 posts, 1-hour cache
- **PostCard component**: Reusable blog card with 16:10 image aspect ratio, hover transform, meta line (author/date/reading time), excerpt line-clamp, and tag pills
- **TagList component**: Pill-style tag links with accent colors, hover effects, and dark mode support
- **Reading time utility**: `src/utils/reading-time.ts` with Portable Text text extraction and words-per-minute calculation

### Changed
- **404 page**: Actions updated from "Go home + Contact us" to "Go home + Read blog + Search"
- **index.astro**: Replaced static `HomePage` component import with CMS-driven `getEmDashEntry("pages", "home")` + `MarketingBlocks`
- **pricing.astro**: Replaced static `PricingPage` component import with CMS-driven `getEmDashEntry("pages", "pricing")` + `MarketingBlocks`
- **contact.astro**: Replaced static `ContactPage` component import with CMS-driven content + server-side form handling

### Unchanged
- Base layout (`src/layouts/Base.astro`) — header, footer, theme switcher, i18n, mobile menu all preserved
- MarketingBlocks component and all block sub-components (Hero, Features, Testimonials, Pricing, FAQ, Modules)
- LanguageSwitcher component
- Localized page variants (`/vi`, `/zh`, `/ja`, `/ko`) — untouched
- All CSS custom properties, brand colors, and dark mode variables
- Existing static assets (logos, favicon, manifest)
