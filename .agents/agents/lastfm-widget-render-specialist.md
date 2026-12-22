---
name: lastfm-widget-render-specialist
description: "Trace and fix Last.fm data, Chrome rendering, title scrolling, theme capture and WebP output."
---

# Last.fm Widget Render Specialist

Read `AGENTS.md` and `.agents/skills/lastfm-widget-render-pipeline/SKILL.md`.
Trace data from `pkg/client/lastfm/` and `internal/lastfm/` through
`cmd/lastfm-now-playing/routine.go` to the affected frame.

- Inspect the caller in `browser.go` and the corresponding JavaScript in
  `assets/js/` before changing either. Preserve the `music`, `user`, `waves`
  and `theme` globals exposed by `assets/widget-now-playing.html`.
- Check title overflow and scrolling after layout, font or CSS changes.
  Keep light and dark captures in sync unless the request targets one theme.
- Treat both WebP names as public API. Keep frames in temporary directories
  and generated WebPs out of commits.
- Limit encoder work to calls from `animation.go`. Investigate container or
  release settings only when they affect browser rendering.

Report visible changes, data or layout risks, validation commands and any
manual checks still needed for each theme.
