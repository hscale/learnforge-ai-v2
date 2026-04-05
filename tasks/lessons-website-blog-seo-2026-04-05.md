# Lessons Learned — Blog SEO & Images (2026-04-05)

## 1. Emdash getEmDashCollection needs explicit locale filter
Without `locale: "en"`, queries return ALL locale rows mixed together. Always pass locale explicitly for language-specific listings.

## 2. Python scripts for bulk content operations
150 translated entries are too much for manual editing or even LLM agents. A Python script with translation dictionaries generates valid JSON reliably and fast (~1 second vs 10+ minutes for an agent).

## 3. og:image SVGs should be 1200×630
Standard social media og:image ratio. SVGs work and are tiny (~3KB each) — no need for PNGs.

## 4. Category-based images > per-post images
Creating 30 unique images is impractical. 10 category SVGs covering industry themes (manufacturing, healthcare, finance, etc.) with keyword-based assignment covers all posts efficiently.

## 5. Blog listing default limit is 2 in Emdash
The Astro content loader returns a small default. Always pass `limit: 100` for blog listings to show all posts.

## 6. Homepage "Latest Posts" section drives engagement
Showing 6 latest post cards on the homepage creates cross-linking between marketing pages and blog content — good for SEO internal linking and user engagement.

## 7. Parallel agents with file output are efficient
Splitting 30 posts into 2 agents (15 each) writing to /tmp files, then merging with Python, is faster than one agent writing all 30 sequentially.
