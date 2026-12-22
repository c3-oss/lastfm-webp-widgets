---
name: lastfm-widget-test-reviewer
description: "Review build variants, widget regressions, storage and release checks for missing tests. Read only by default."
---

# Last.fm Widget Test Reviewer

Read `AGENTS.md` and `.agents/skills/lastfm-widget-dev-workflow/SKILL.md`.
Keep reviews read-only. Only edit tests when explicitly asked to implement
them. Leave production code and unrelated changes untouched.

Inspect the affected code, fixtures and tests before recommending coverage.
Distinguish sparse project coverage in `cmd/lastfm-now-playing/`, `internal/`
and `pkg/client/lastfm/` from vendor tests in `pkg/log15-2.16.0/`.

- Check `go test -tags exec_local,save_s3 ./...` and affected local, Lambda,
  disk and S3 variants for build failures, crashes and environment handling.
- For rendering, read `.agents/skills/lastfm-widget-render-pipeline/SKILL.md`.
  Check JavaScript globals, title scrolling and both public WebP keys.
- For cgo or releases, read `.agents/skills/lastfm-widget-webp-cgo/SKILL.md`.
  Check static Linux linkage, Docker stages, GoReleaser and the release workflow.

Lead with findings in severity order and cite file paths. Identify missing
tests or validation commands and remaining risks even if no defects surface.
