# Holiday Themes implementation status

## Focused visual refinement phase (completed)

- Retired `День народного единства` completely from the supported-theme
  registry, administrator selector, default greeting/palette, frontend plugin,
  preview harness, theme template, scoped/responsive/accessibility CSS, tests,
  and administrator documentation. It had no dedicated database seed row or
  external asset to remove.
- Existing database rows are intentionally not deleted. If
  `holiday_theme_state.active_theme_key` still contains the retired
  `national-unity-day` value, public resolution fails closed to the normal
  unthemed site. The admin settings view also normalizes that stale selection
  to a neutral disabled state and offers only currently supported themes.
- Reworked `Международный женский день` into an asymmetric spring composition:
  layered vector flowers with varied petals, leaves, stems, buds and centers;
  a substantial top-right botanical cluster; a quieter bottom-left footer
  cluster; and a card-adjacent arrangement that remains behind the homepage
  transport-card content. The refined default palette balances warm white,
  botanical green, muted rose, lilac, and restrained warm centers.
- Reworked `День Победы` into a restrained commemorative system using a
  burgundy/cream/gold hierarchy, fine memorial rules and rays, a compact
  orange/dark ribbon accent, seal-like star motifs, and sparse stylized
  carnations. Optional movement is limited to a very slow opacity-only glow;
  the default remains static.
- Reworked `Новый год` around a warm winter-evening hierarchy: a shaped-bulb
  evergreen garland with non-synchronized slow glow, detailed static
  snowflakes, evergreen branches, berries, pinecone and warm light accents,
  refined hat geometry, and varied foreground/middle/background snowfall.
  The previous direct `.transport-card` theme override was removed so the
  administrator-controlled background and label styling remain authoritative.
- Added one reusable `holiday-fall-field` / `holiday-falling-piece` CSS
  primitive. Women's Day petals and New Year snow use the same transform/opacity
  animation with theme-scoped size, speed, opacity, drift, rotation, delay, and
  depth variables. No JavaScript timers, canvas, or accumulating DOM were added;
  the existing JavaScript remains limited to normal navigation/admin behavior.
- Desktop keeps the full edge/hero/footer compositions. Laptop and tablet rules
  reduce header and footer scale; mobile hides secondary floral/snow details,
  lowers particle counts, and simplifies rather than uniformly shrinking each
  scene. Decorative roots remain `aria-hidden`, pointer-inert, and below
  controls. Reduced motion removes the falling fields and keeps the static
  botanical, memorial, evergreen, snowflake, garland, and hat compositions.
- Migration `020_refine_holiday_theme_defaults.sql` upgrades only palettes that
  still exactly match the legacy New Year, Women's Day, or Victory Day defaults.
  Any customized administrator palette and all greetings are preserved.
- Regression coverage verifies the seven supported keys, the missing retired
  selector option, stale-setting fallback, default/custom greetings, normal
  no-theme fallback, reduced-motion/forced-colors guards, navigation structure,
  and administrator-owned homepage card background, labels, and adjacent icon.
- Final verification passed `make check`, `make build`, `git diff --check`, and
  the JavaScript syntax check. Headless-Chrome review covered all three refined
  themes at 1440, 1180, 980, 760, and 520 CSS pixels, with desktop/mobile
  screenshots, reduced motion, the mobile menu, and a desktop submenu. It found
  no horizontal overflow, blocked controls, card-readability regression, or
  running reduced-motion animation.

## Additional holiday themes phase (completed)

- The pre-existing themes remain `Новый год` (`new-year`) and `Весна`
  (`spring`). Both were preserved, and the currently supported named-holiday
  registry entries were added without changing the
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
- Every supported theme uses the existing editable greeting and palette controls.
  Code defaults provide the requested Russian greeting title when no saved row
  exists; the first administrator save uses the existing atomic upsert.
- The named themes use only the existing shared `effects_enabled` and
  `intensity` contract. Knowledge Day retains the original bounded drift
  primitive; the civic themes reuse one slow opacity-only accent primitive.
  There is no holiday JavaScript, canvas loop, or second effect engine.
- All supported decoration remains in the existing header/footer/home render hooks,
  is `aria-hidden`, pointer-inert, bounded, and outside the transport-card and
  adjacent-icon templates. New scoped theme CSS never targets `.transport-card`,
  `.bus-chip`, or `.bus-chip-image`; administrator-configured card imagery,
  colors, labels, visibility, label colors, and inner icon remain authoritative.
- Header/menu structure and branding markup are unchanged. Decorations stay
  below interactive header/menu content, simplify at existing breakpoints, and
  disappear in forced-colors mode.
- The completed expansion was responsively reviewed at 1440, 1180, 980, 760,
  520, and exact 320 CSS pixels, including reduced-motion behavior.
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
- Headless Chrome matrix for the then-supported additional themes at 1440, 1180, 980, 760,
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
  supports all seven current themes. It remains separate from the production server.
- The pre-existing responsive navigation is hidden by CSS below 980px and
  opened by `app.js`; therefore literal site-wide mobile operation without
  JavaScript remains a baseline limitation. Holiday identity, palette,
  greeting, and static decoration themselves render without JavaScript.

## Exact next implementation phase

None. The original phases and the additional-themes phase are complete. The
next action is production acceptance/deployment; scheduling or other
capabilities require a new explicitly scoped implementation phase.
