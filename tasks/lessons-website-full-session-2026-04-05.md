# Lessons Learned — Website Full Session (2026-04-05)

## 1. NEVER replace CMS data.db wholesale
Overwriting data.db wipes all CMS customizations. Update content via SQL or admin. Always backup first: `cp data.db data.db.bak`.

## 2. Emdash seed schema evolves between versions
Old seed formats (appliesTo vs collections, missing displayName/slug on bylines, simple section format) break with newer emdash versions. Always test bootstrap before deploying.

## 3. Deploy dist/ only for code changes
Website code changes only need dist/ replaced. Data.db should persist on server. Only deploy data.db for initial setup.

## 4. Dark-first design principles
- Borders: semi-transparent colored (rgba) not solid gray
- Shadows: glow effects (box-shadow with color), not black drop shadows
- Header/footer: glassmorphism (backdrop-filter blur + semi-transparent bg)
- Background: subtle grid pattern with colored lines
- SVGs: dark-native (translucent fills, glowing strokes, no white backgrounds)

## 5. Layout i18n belongs in frontmatter, not CMS
Nav links, footer text, CTA buttons are UI strings, not CMS content. An i18n map object in Astro layout frontmatter is simpler and faster than CMS-driven navigation per locale.

## 6. Per-user pricing > per-workspace pricing
Per-workspace doesn't scale with team size. Per-user (Free/Team $9/Business $19) gives 90%+ margins.

## 7. Git history saves you
`git show COMMIT:path/to/file` recovers old content. The old seed was recoverable from commit 6f6b64f.

## 8. Astro escapes HTML by default
Use `set:html={variable}` when content contains HTML tags. Plain `{variable}` renders tags as text.

## 9. Emdash getEmDashCollection needs explicit locale
Without locale parameter, queries return ALL locale rows mixed together. Always pass `locale: "en"` for English listings.

## 10. Python scripts for bulk content operations
Translating 30 posts × 5 languages = 150 entries is too much for manual editing. A Python script with translation dictionaries generates valid JSON reliably.
