# Changelog

## v2.0.0 (2026-04-15) — isobpms Platform Refactoring

- Clone full isobpms platform as foundation
- Add LearnForge module: 10-step AI course generation pipeline
- DashScope client with image gen + TTS support
- PostgreSQL store (adapted from SQLite)
- 3 frontend pages: LearnForgePage, LFProgressPage, LFCoursePage
- TASCO branding: theme-aware logo, favicon, i18n
- Human review gate for outline approval
- Deploy to Hetzner (port 9093, nginx, systemd)

## v1.0.0 (2026-04-15) — Initial Build

- Standalone Go + SQLite + React 19 app
- 10-step Qwen pipeline (parse, outline, review, lessons, quizzes, glossary, summaries, illustrations, audio, package)
- 3 pages: Upload, Progress, Course Preview
