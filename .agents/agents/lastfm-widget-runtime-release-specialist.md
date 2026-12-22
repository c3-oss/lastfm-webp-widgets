---
name: lastfm-widget-runtime-release-specialist
description: "Validate Docker stages, Lambda and local Chrome launchers, storage settings and static GoReleaser builds."
---

# Last.fm Widget Runtime and Release Specialist

Read `AGENTS.md`, `.agents/skills/lastfm-widget-dev-workflow/SKILL.md` and
`.agents/skills/lastfm-widget-webp-cgo/SKILL.md`. Identify the affected Docker
stage or GoReleaser target before choosing a command.

- Check local and Lambda Chrome paths and flags separately in
  `internal/widget_browser/`, `Dockerfile`, `docker-compose.yml` and
  `entry_script.sh`. Inspect layout only for browser runtime effects.
- Match `internal/storage/` build tags to disk or S3 settings. Keep required
  Last.fm and S3 environment variables documented.
- Check build tags and static Linux linkage across `.justfile`, `devbox.json`,
  `Dockerfile`, `.goreleaser.yaml` and `.github/workflows/release.yml`.
  Preserve static release behavior and limit vendored libwebp review to cgo
  and linkage.

Prefer a targeted Docker build. Summarize the patch, report the exact tags
and stage validated, and identify remaining release risks and untested paths.
