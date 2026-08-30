# Holiday Themes implementation status

## Completed work

- Completed Phases 1–4. The New Year theme now has its distinct public visual
  implementation; Spring visuals remain unimplemented.
- Added a Santa hat anchored to the homepage bus chip, palette-aware transport
  card/route styling, static route frost sparkles, and bounded hero-only snow.
- Added a shallow evergreen/light garland below the sticky header and a related
  but separate asymmetrical winter-branch divider above the footer.
- The configured greeting and palette continue through the Phase 3 shell. New
  Year-specific styling integrates both without changing their data contract.
- Effects use the validated configuration: `snow_density` controls a fixed
  4–24 DOM count, intensity changes opacity, optional light twinkle is
  low-frequency, and disabling effects removes motion/snow while retaining the
  complete static hat/garland/footer composition.
- Added breakpoint simplification, explicit reduced-motion static behavior,
  forced-colors decoration removal, and focused renderer/static tests.
- Restored the repository formatting gate by formatting the two previously
  reported Go files; no behavior changed in those formatting-only edits.

## Important architecture decisions

- No shared Holiday Theme architecture was changed. The `new-year` frontend
  registry entry now loads one code-owned plugin template which replaces the
  existing header/footer/home hooks.
- New Year markup is deliberately theme-specific inline SVG/HTML. It adds no
  JavaScript, asset request, animation dependency, generic particle component,
  persisted presentation data, or new configuration field.
- Every decoration has one `aria-hidden`/`data-holiday-decoration` root. Header
  controls and the mobile menu have a higher stacking layer; all decoration is
  pointer-inert, and snow is clipped to the homepage illustration.
- Mobile CSS reduces snow and ornaments without changing saved configuration.
  The existing zero-value/disabled and Spring output remain free of New Year
  markup.

## Relevant files

- Plugin registration: `internal/delivery/web/holiday_handlers.go`
- New Year hook implementations:
  `internal/delivery/web/templates/holiday/new-year.gohtml`
- Visual, responsive, forced-colors, and motion rules:
  `internal/delivery/web/static/css/app.css`
- Renderer/static coverage: `internal/delivery/web/render_test.go`
- Formatting-only gate cleanup: `internal/core/domain/models.go`,
  `internal/delivery/web/render.go`

## Tests executed

- `gofmt -l cmd internal` and `git diff --check` — passed.
- `go vet ./...` — passed.
- `go test ./...` — passed.
- `go test -race ./...` — passed.
- `CGO_ENABLED=0 go build -trimpath -o /tmp/otk-site-new-year ./cmd/server`
  — passed.
- Headless Chrome visual review: desktop 1440px, tablet 834px, mobile 500px,
  exact 320px device emulation, 1440px reduced motion, and isolated footer.
  At 320px, measured document/body scroll width equals the 320px viewport.
- Verified static and animated states, long scrolling composition, header/footer
  link clearance, and configured maximum (24) snow points. The application has
  no dark-mode variant or committed browser/screenshot harness.

## Known issues / constraints

- No known New Year visual defect remains. Browser captures were temporary
  acceptance artifacts, not a new repository test dependency.
- Spring still has only its shared palette/greeting shell and configuration; it
  intentionally has no visual markup yet.
- PostgreSQL integration tests remain unavailable, unchanged from earlier
  phases.

## Exact next implementation phase

**Phase 5 — Spring visual implementation only.** Add an independent botanical
plugin composition, placement/effects, responsive behavior, reduced-motion
fallbacks, and focused tests. Do not reuse or recolor the New Year markup.
