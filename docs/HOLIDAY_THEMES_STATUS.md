# Holiday Themes implementation status

## Completed work

- Completed Phases 1 and 2: persistence/core service and admin configuration.
- Completed Phase 3: public activation shell, palette, greeting, and frontend
  extension infrastructure.
- Public SSR requests resolve `HolidayThemes.Active`; lookup/validation failures
  are logged and fail closed to the normal site. `/admin` requests never resolve
  or apply the public theme.
- Active public output receives a validated body class/data attribute, themed
  `theme-color`, versioned palette stylesheet link, typed effect metadata, and
  an escaped optional greeting below the header.
- `GET /holiday-theme.css` emits only a fixed CSS-property allowlist, uses the
  activation timestamp for its ETag/version, requires revalidation, and returns
  204 when disabled or invalid.
- Disabled output retains the original empty public body class, default meta
  color, base design-token values, and has no holiday link, greeting, or markup.
- Added shared non-interactive decoration and reduced-motion guards. No holiday
  visual decorations were implemented in this phase.

## Important architecture decisions

- `HolidayThemeView` is the zero-value-safe frontend model. It contains only
  normalized domain values plus code-owned presentation metadata; persisted
  JSON/CSS/HTML never reaches templates.
- `holidayThemeFrontendPlugins` is the visual registry. Each holiday owns its
  body class and may register its own template files. `NewRenderer` clones the
  base page template set per registered visual implementation, avoiding a
  central component/dispatcher with per-holiday conditionals.
- Base templates expose empty `holiday-header-decoration`,
  `holiday-footer-decoration`, and `holiday-home-decoration` hooks. A holiday
  plugin file replaces those hooks only in that holiday's cloned template set,
  so implementations may use substantially different markup.
- The generated palette overrides existing public color tokens where possible
  and adds semantic accent, hero-background, and footer-background tokens.
  Admin pages load only `app.css` defaults and remain a neutral recovery path.
- Decoration plugin roots must use `data-holiday-decoration`, be
  `aria-hidden`, and remain code-owned. Shared CSS disables pointer interaction
  and all decoration animation under `prefers-reduced-motion`.
- `HolidayThemes.Active` now exposes the singleton state `UpdatedAt`, ensuring
  activation changes version the public palette even when saved config values
  are unchanged.

## Relevant files

- Runtime/registry/CSS handler: `internal/delivery/web/holiday_handlers.go`
- Public server integration: `internal/delivery/web/server.go`
- View model and renderer variants: `internal/delivery/web/render.go`
- Shared visual hooks: `internal/delivery/web/templates/holiday/hooks.gohtml`
- Layout/global/home integration:
  `internal/delivery/web/templates/layout.gohtml`,
  `internal/delivery/web/templates/partials.gohtml`,
  `internal/delivery/web/templates/home.gohtml`
- Shared tokens, greeting, pointer, responsive, and reduced-motion rules:
  `internal/delivery/web/static/css/app.css`
- Cache-version timestamp: `internal/core/service/holiday_themes.go`
- Tests: `internal/delivery/web/holiday_handlers_test.go`,
  `internal/delivery/web/render_test.go`,
  `internal/core/service/holiday_themes_test.go`

## Tests executed

- `go test ./internal/delivery/web ./internal/core/service` — passed.
- `go test -race ./...` — passed.
- `go vet ./...` — passed.
- `CGO_ENABLED=0 go build -trimpath ./cmd/server` (output in `/tmp`) — passed.
- `make check` — stopped at the existing formatting gate. `gofmt -l cmd
  internal` still reports only the previously documented files:
  `internal/core/domain/models.go`, `internal/delivery/web/render.go`, and
  `internal/delivery/web/render_test.go`.

## Known issues / constraints

- No New Year or Spring decoration markup/assets/styles exist yet; active themes
  currently apply only palette, identity, greeting, and typed metadata.
- No browser/screenshot harness exists. Responsive, keyboard, zoom,
  forced-colors, and reduced-motion visual acceptance remains for each visual
  implementation phase.
- There is still no PostgreSQL integration-test setup.

## Exact next implementation phase

**Phase 4 — New Year visual implementation only.** Add a distinct code-owned
New Year plugin template (register its file in
`holidayThemeFrontendPlugins`) that replaces the header/footer/home hooks, then
add scoped assets/styles, bounded effects, responsive compositions, explicit
static reduced-motion behavior, and focused renderer/static tests. Complete the
New Year visual/accessibility/performance acceptance before starting Spring.
