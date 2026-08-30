# Holiday Themes implementation status

## Completed work

- Completed Phase 1: disabled-by-default persistence, domain/port contracts,
  PostgreSQL store, supported-theme registry, validation, core service, and
  focused unit tests.
- Completed Phase 2: admin-only management page, GET configuration selector,
  CSRF-protected POST save, server-side validation display, navigation entry,
  responsive form styles, color-picker/HEX synchronization, and focused
  handler tests.
- Added `new-year` and `spring` defaults. Public pages remain unchanged: no
  active-theme lookup, palette stylesheet, greeting, or decorations are wired.

## Important architecture decisions

- `holiday_theme_state` is the singleton activation row; it retains the last
  selected key even when disabled. `holiday_theme_configs` keeps one saved row
  per theme. `SaveHolidayTheme` upserts both in one transaction.
- The service registry is the authority for supported keys, display names,
  default palette, allowed effect keys, and option bounds. Unknown active keys
  fail closed to the disabled public-theme value.
- Persisted JSON maps are untrusted and remain inside the repository/service
  boundary. `ActiveHolidayTheme` exposes only normalized palette/effect types;
  raw CSS, HTML, scripts, template names, and placement data are absent.
- `HolidayThemes.Save` is admin-only, validates strict hex colors and required
  contrast pairs, then writes a bounded `holiday_theme:update` audit record
  containing only `theme_key` and `enabled`.
- `GET /admin/holiday-themes?theme=<key>` selects a code-supported
  configuration without changing it. Its POST saves that configuration and,
  when enabled, makes it the sole active theme. Disabling preserves every
  saved value and returns public pages to the normal appearance in Phase 3.
- The admin form submits only named, typed fields; it never exposes JSON, CSS,
  template identifiers, placement controls, or arbitrary effect values. The
  optional JavaScript only synchronizes a native color picker with its HEX
  field and gives the save button a loading state; HEX inputs remain usable
  without JavaScript.
- The CMS remains visually neutral. Do not resolve or apply holiday settings
  from `baseData` until Phase 3.

## Relevant files

- Migration: `internal/platform/database/migrations/004_holiday_themes.sql`
- Domain and port: `internal/core/domain/models.go`,
  `internal/core/ports/ports.go`
- Core service/tests: `internal/core/service/holiday_themes.go`,
  `internal/core/service/holiday_themes_test.go`
- PostgreSQL adapter: `internal/platform/database/holiday_theme_store.go`
- Application/web wiring: `cmd/server/main.go`,
  `internal/delivery/web/server.go`, `internal/delivery/web/admin_handlers.go`,
  `internal/delivery/web/render.go`
- Admin UI: `internal/delivery/web/templates/admin-holiday-themes.gohtml`,
  `internal/delivery/web/templates/partials.gohtml`,
  `internal/delivery/web/static/css/app.css`,
  `internal/delivery/web/static/js/app.js`
- Handler tests: `internal/delivery/web/holiday_handlers_test.go`

## Tests executed

- `go test ./internal/delivery/web ./internal/core/service` — passed.
- `go test -race ./...` — passed.
- `make test` — passed.
- `go vet ./...` — passed.
- `go build ./cmd/server` — passed.
- `make check` — stopped at its existing formatting gate. `gofmt -l cmd internal`
  reports only pre-existing differences in `internal/core/domain/models.go`,
  `internal/delivery/web/render.go`, and
  `internal/delivery/web/render_test.go`; all new Phase 2 Go files are formatted.

## Known issues / constraints

- Phase 2 wires `HolidayThemes` only into the admin route; public pages still
  do not consult it, so administrators cannot yet visually preview saved
  palette, greeting, or effect values on the public site.
- There is no PostgreSQL integration-test setup. Store behavior is covered by
  the migration/transaction implementation and service fake-repository tests.
- Preserve the existing unrelated formatting differences above.

## Exact next implementation phase

**Phase 3 — Public activation shell, palette, and greeting.** Resolve only the
validated active configuration into public `ViewData`; add the safe generated
palette stylesheet endpoint, body/meta/link/greeting integration, and disabled
fallback tests. Keep admin pages neutral and do not add theme-specific
decorations or effects yet.
