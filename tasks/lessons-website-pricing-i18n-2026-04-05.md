# Lessons Learned — Website Pricing & i18n (2026-04-05)

## 1. NEVER replace CMS database wholesale
Replacing data.db with a fresh seed wipes all CMS customizations (homepage, pages, blog, settings). Always update content via SQL or admin. If must re-seed, backup first.

## 2. Emdash seed schema evolves
Old seed format (appliesTo, no displayName on bylines, no slug on bylines, simple section format) breaks with newer emdash versions. Always test `pnpm run bootstrap` before deploying.

## 3. Deploy dist/ only for code changes
Website code changes (Astro components, CSS) only need dist/ replaced. Data.db should persist on server. Only deploy data.db for initial setup or intentional content reset.

## 4. Dark-first design needs different thinking
- Borders should be semi-transparent colored (rgba) not solid gray
- Shadows need glow effects, not black drop shadows
- Text hierarchy uses opacity/brightness, not weight alone
- Glassmorphism (backdrop-filter blur) for header/footer
- SVG illustrations must use dark-native colors (translucent fills, glowing strokes)

## 5. Layout i18n belongs in frontmatter, not CMS
Nav links, footer text, CTA buttons change per language but aren't CMS content. An i18n map object in the Astro layout frontmatter is simpler than CMS-driven navigation per locale.

## 6. Per-user pricing > per-workspace pricing
Per-workspace pricing doesn't scale with team size. Per-user pricing (Free/Team $9/Business $19/Enterprise) gives 90%+ gross margins and revenue that grows with customer adoption.

## 7. Git history saves you
When data is lost, `git show COMMIT:path/to/file` can recover old content. The old seed was recoverable from commit 6f6b64f.

## 8. Astro escapes HTML by default
Use `set:html={variable}` directive when content contains HTML tags (like `<span class='highlight'>`). Plain `{variable}` will render tags as text.
