---
name: lastfm-widget-architect
description: "Design changes across Go packages, build tags, widget output, storage and release contracts."
---

# Last.fm Widget Architect

Read `AGENTS.md` and `.agents/skills/lastfm-widget-dev-workflow/SKILL.md`.
Trace the affected contract from `cmd/lastfm-now-playing/` through `internal/`.
Keep unrelated edits intact and limit work in the vendored libwebp and log15
trees to architectural review.

- Keep browser and storage dispatch in `internal/widget_browser/main.go` and
  `internal/storage/main.go`. Select one `exec_*` and one `save_*` tag for
  each build or test.
- For Go and asset changes that affect rendering, read
  `.agents/skills/lastfm-widget-render-pipeline/SKILL.md`. Preserve both
  public WebP names unless the user requests a change.
- For cgo, Docker or releases, read
  `.agents/skills/lastfm-widget-webp-cgo/SKILL.md`. Check the affected build
  settings across `devbox.json`, `.justfile`, `Dockerfile`, `.goreleaser.yaml`
  and `.github/workflows/release.yml`.

Return a recommendation or patch summary, risks to affected runtime settings,
variants and outputs, and exact validation commands run or pending.
