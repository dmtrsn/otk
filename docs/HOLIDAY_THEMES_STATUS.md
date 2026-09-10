# Holiday Themes implementation status

## Additional holiday themes phase (completed)

- The pre-existing themes remain `Новый год` (`new-year`) and `Весна`
  (`spring`). Neither matched one of the six requested named holidays, so both
  were preserved and six new registry entries were added without changing the
  persistence schema.
- Added `День защитника Отечества` (`defenders-day`) with a dark-blue neutral
  palette, disciplined line geometry, restrained stars, and no combat imagery.
- Added `Международный женский день` (`womens-day`) with a light rose/spring
  palette, sparse floral sprigs, a card-side posy, and a small bounded petal
  drift.
- Added `День Победы` (`victory-day`) with a deep-red/warm-neutral palette,
  dignified star, ribbon, and laurel geometry. Its optional accent motion is
  disabled by default.
- Added `День России` (`russia-day`) with an airy blue palette and narrow
  white/blue/red wave strokes rather than a page-sized flag.
- Added `День знаний` (`knowledge-day`) with a warm early-autumn palette,
  notebook lines, a pencil, an open-book accent, and bounded falling leaves.
- Added `День народного единства` (`national-unity-day`) with a deeper civic
  blue/autumn palette and interlocking geometric links, deliberately distinct
  from the light wave-led Russia Day theme.
- Every new theme uses the existing editable greeting and palette controls.
  Code defaults provide the requested Russian greeting title when no saved row
  exists; the first administrator save uses the existing atomic upsert.
- The new themes use only the existing shared `effects_enabled` and `intensity`
  contract. Women's Day petals and Knowledge Day leaves reuse one CSS drift
  primitive; the civic themes reuse one slow opacity-only accent primitive.
  There is no holiday JavaScript, canvas loop, or second effect engine.
- All new decoration remains in the existing header/footer/home render hooks,
  is `aria-hidden`, pointer-inert, bounded, and outside the transport-card and
  adjacent-icon templates. New scoped theme CSS never targets `.transport-card`,
  `.bus-chip`, or `.bus-chip-image`; administrator-configured card imagery,
  colors, labels, visibility, label colors, and inner icon remain authoritative.
- Header/menu structure and branding markup are unchanged. Decorations stay
  below interactive header/menu content, simplify at existing breakpoints, and
  disappear in forced-colors mode.
- Responsive headless-Chrome checks at 1440, 1180, 980, 760, 520, and exact 320
  CSS pixels found no horizontal overflow and no blocked visible controls for
  any new theme. Exact 320px reduced-motion checks found zero running
  animations for all six themes.
- Focused service, handler, and renderer tests cover all new keys,
  default/custom greetings, administrator selection, public body identity,
  existing-theme resolution, invalid-key fallback, disable/retention behavior,
  decoration isolation, shared motion guards, navigation structure, and
  administrator-owned homepage card/icon output. The unchanged generic
  repository boundary remains covered by its existing decode/compile checks.

## Completed work

- Completed Phases 1–6. The database-backed admin configuration, public shell,
  New Year visuals, Spring visuals, and final hardening/documentation are done.
- Final review confirmed code-owned theme selection, atomic persistence,
  fail-closed public reads, escaped greeting text, allowlisted palette CSS,
  bounded DOM/effects, neutral admin pages, responsive isolation, and clean
  disabled output.
- Fixed reduced-motion rules that overrode SVG placement transforms and moved
  Spring blossoms. Both themes now retain their complete static composition
  with zero running animations.
- Added the configured text color to the generated `--muted` token and extended
  server validation to cover retained white panels, hero/link surfaces,
  soft-accent controls, header secondary text, and footer secondary text.
- Kept submitted color-picker values synchronized on admin validation errors,
  corrected completed-phase/effects copy, and added generic persistence-error
  coverage that verifies internal errors are not exposed.
- Kept the admin recovery surface usable for stale or wrong-typed persisted
  configuration: public rendering still fails closed, while the admin form
  warns and supplies safe defaults, retaining valid greeting fields.
- Added administrator operation and new-theme extension instructions to
  `README.md`.

## Important architecture decisions

- PostgreSQL state/configuration remains untrusted. `service.HolidayThemes`
  owns supported keys, defaults, normalization, contrast checks, typed options,
  role enforcement, and bounded audit metadata.
- Configuration/state saves remain one transaction. Public lookup failures,
  unknown keys, and invalid persisted values render the normal site; admin
  routes remain unthemed as the recovery surface.
- Public SSR uses a zero-value-safe `HolidayThemeView`, a same-origin generated
  palette stylesheet, and code-owned template variants selected only from the
  frontend plugin registry. There is no hydration or public holiday JavaScript.
- Every theme keeps code-owned markup and placement while sharing only the
  safe shell and applicable motion primitives. Decorations are `aria-hidden`,
  pointer-inert, bounded, responsive, reduced-motion safe, hidden in
  forced-colors mode, and layered below controls.

## Relevant files

- Domain/service/persistence: `internal/core/domain/models.go`,
  `internal/core/service/holiday_themes.go`,
  `internal/platform/database/holiday_theme_store.go`, and
  `internal/platform/database/migrations/004_holiday_themes.sql`
- HTTP/admin/rendering: `internal/delivery/web/admin_handlers.go`,
  `internal/delivery/web/holiday_handlers.go`,
  `internal/delivery/web/render.go`, and
  `internal/delivery/web/templates/admin-holiday-themes.gohtml`
- Visuals: `internal/delivery/web/templates/holiday/` and
  `internal/delivery/web/static/css/app.css`
- Tests/docs: `internal/core/service/holiday_themes_test.go`,
  `internal/platform/database/holiday_theme_store_test.go`,
  `internal/delivery/web/holiday_handlers_test.go`,
  `internal/delivery/web/render_test.go`, and `README.md`

## Tests executed

- `make check` (`gofmt`, `go vet ./...`, `go test ./...`) — passed.
- `make test` (`go test -race ./...`) — passed.
- `make build` (`CGO_ENABLED=0 go build -trimpath -o bin/otk-site ./cmd/server`)
  — passed.
- `node --check internal/delivery/web/static/js/app.js` and
  `git diff --check` — passed.
- Headless Chrome matrix for disabled/New Year/Spring at 1440, 1180, 980, 760,
  520, and exact 320 CSS pixels — no horizontal overflow; mobile controls were
  not blocked by decorations.
- Headless Chrome matrix for all six additional themes at 1440, 1180, 980, 760,
  520, and exact 320 CSS pixels — no horizontal overflow and no blocked visible
  controls; exact 320px reduced-motion checks reported zero running animations.
- Chrome reduced-motion, forced-colors, mobile-menu, long-greeting, and no-JS
  checks — zero holiday animations under reduced motion, preserved Spring SVG
  placement, hidden decorations in forced colors, usable menu stacking, and
  complete SSR theme output without JavaScript.

## Known issues / constraints

- No known Holiday Theme product defect remains.
- PostgreSQL integration tests were not run because no test database was
  available; repository packages compile, and service/handler fakes cover the
  repository boundary and error paths.
- The development-only manual preview harness `cmd/holidayreview/main.go`
  supports all eight themes. It remains separate from the production server.
- The pre-existing responsive navigation is hidden by CSS below 980px and
  opened by `app.js`; therefore literal site-wide mobile operation without
  JavaScript remains a baseline limitation. Holiday identity, palette,
  greeting, and static decoration themselves render without JavaScript.

## Exact next implementation phase

None. The original phases and the additional-themes phase are complete. The
next action is production acceptance/deployment; scheduling or other
capabilities require a new explicitly scoped implementation phase.
