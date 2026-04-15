# W5H Summary — LearnForge AI v2

## What

Refactored LearnForge AI from a standalone 3-page toy app to a full isobpms enterprise platform module with TASCO branding. The v1 app (Go + SQLite + React 19) was rewritten as a proper platform module with PostgreSQL, GraphQL, auth, entity engine, workflow, i18n, permissions, AI chatbot, and dark mode — all inherited from the isobpms platform.

## Who

- **For:** TASCO Vietnam hackathon (Qwen AI Build Day)
- **Built by:** AIKU Viet

## When

- **Build:** April 15, 2026
- **Deadline:** April 17, 2026, 11:59 PM GMT+7
- **Pitch:** April 21, 2026

## Where

- **Frontend:** https://learnforge.isobpms.com
- **API:** https://learnforge-api.isobpms.com

## Why

The current v1 is a "kid toy" with 3 bare pages — it cannot compete against polished entries. By migrating to the isobpms platform, v2 gets auth, entity engine, GraphQL, workflow, i18n, permissions, AI chatbot, and dark mode for free. Enterprise-grade infrastructure with zero extra development cost.

## How

1. Clone the full isobpms platform as foundation
2. Add `internal/learnforge/` module (handler, pipeline, store adapted from SQLite to pgx, prompts, models)
3. Add 3 frontend pages (LearnForgePage, LFProgressPage, LFCoursePage)
4. Rebrand to TASCO (theme-aware logo, favicon, i18n)
5. Deploy to Hetzner (port 9093, nginx, systemd)

### Development Approach

Spec-driven development with 4 specs:
1. **platform-clone** — Clone and configure isobpms base
2. **learnforge-backend** — Port Go module from SQLite to PostgreSQL/pgx
3. **learnforge-frontend** — Port 3 React pages into platform shell
4. **deploy-verify** — Production deployment and E2E verification

### Token Usage

~200K tokens across planning + execution + E2E testing
