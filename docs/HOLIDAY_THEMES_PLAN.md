# Holiday Theme system: architecture and implementation plan

## Scope and guiding decisions

This document plans the feature only. It does not authorize implementation.

The smallest design that fits the repository is a database-backed holiday
configuration service feeding the existing server-rendered views. Holiday
configuration is shared; holiday visuals are deliberately separate,
theme-specific implementations. Only one holiday theme can be active at a
time, and disabling the system restores the current site without changing or
deleting saved theme configuration.

Initial non-goals are automatic date scheduling, simultaneous theme stacking,
arbitrary administrator-supplied CSS/HTML/JavaScript, and a generic visual
page builder. These can be reconsidered later without changing the core data
contract.

## 1. Current architecture relevant to this feature

### Application and frontend stack

- The application is one Go 1.26.5 binary. `cmd/server/main.go` constructs the
  adapters and services explicitly.
- HTTP uses the standard library `net/http` `ServeMux`; there is no frontend
  framework, Node build, client router, or hydration step.
- Pages are server-rendered with `html/template`. `internal/delivery/web/render.go`
  creates a separately parsed template set for every page and passes a single
  `ViewData` model.
- Templates, CSS, JavaScript, the icon sprite, and favicon are embedded into the
  binary by `internal/delivery/web/assets.go`. `/static/` serves the embedded
  tree with a one-day cache header.
- Styling is one large hand-written stylesheet,
  `internal/delivery/web/static/css/app.css`. It already defines a useful set of
  root color variables (`--blue-*`, accent colors, text, surface, line, shadow)
  and responsive breakpoints at 1180, 980, 760, and 520 pixels. Some public
  colors are still hard-coded.
- Behavior is progressive enhancement in
  `internal/delivery/web/static/js/app.js`: mobile menus, dialogs, confirmations,
  accordions, uploads, editor helpers, and cookie notice. The existing admin
  `data-auto-submit` behavior can support a theme selector without new client
  state.
- The stylesheet already has a global `prefers-reduced-motion: reduce` rule, but
  each holiday effect must also have an explicit static/reduced alternative.

### Backend, database, and configuration

- The core is separated into `internal/core/domain`, `internal/core/ports`, and
  `internal/core/service`; PostgreSQL and web are outer adapters.
- PostgreSQL is accessed with `pgx/v5`. `internal/platform/database/database.go`
  embeds numbered SQL migrations and applies each once in a transaction.
- `internal/platform/database/Store` implements the repository ports directly.
- There is no database-backed general settings system. Runtime/infrastructure
  settings in `internal/config/config.go` come from environment variables;
  editable site content has dedicated tables and repositories. Holiday state
  belongs in the database, not in environment configuration and not in the
  `pages` CMS table.
- Administrative changes use domain validation, a service method, repository
  persistence, and `audit_log`. This feature should follow that path.

### Admin and HTTP patterns

- The CMS is SSR, not a separate application. Admin routes live in
  `internal/delivery/web/server.go`; handlers are split across admin/content
  files and render the same global layout.
- Admin lists are aggregated by `service.Admin.Section` into
  `domain.AdminOverview`, while focused content types have their own services
  (`Content`, `Catalog`). A focused `HolidayThemes` service is consistent with
  that pattern and prevents holiday validation from bloating `service.Admin`.
- Mutating admin operations are HTML `POST` forms protected by the existing
  CSRF middleware, followed by a `303 See Other` redirect. Validation errors
  return HTTP 422 and are rendered beside fields.
- `editor` and `admin` can edit ordinary content. Structural/high-impact
  operations already use `requireAdmin`; activating a site-wide visual theme
  should also be admin-only.
- There is no JSON REST API. A JSON API is not needed for this feature.
- The CSP permits same-origin styles and scripts but does not permit inline
  styles or scripts. Dynamic palette values therefore cannot be emitted in a
  `style` attribute or inline `<style>` block.

### Homepage and global layout

- `internal/delivery/web/templates/layout.gohtml` owns metadata, stylesheet and
  script links, body class, global header/footer, notices, and main content.
- `internal/delivery/web/templates/partials.gohtml` owns the sticky header,
  navigation, footer, and admin navigation.
- `internal/delivery/web/templates/home.gohtml` composes the homepage. Its hero
  is two columns: copy/actions and a CSS-built route/card illustration with
  dashed route rings, a transport card, balance chip, and bus chip. There is no
  standalone map image in the repository. A New Year hat should anchor to a
  stable element of this route-style hero (preferably the bus chip or card
  corner), not to an assumed external map asset.
- Below the hero are quick actions, card products, statistics, news, FAQ, and a
  support strip. Decorations must not change their semantic or interactive
  structure.

### Assets and tests

- Stable product-owned holiday assets should be embedded under
  `internal/delivery/web/static/img/holiday/`. The generic upload system stores
  administrator uploads on disk under `/uploads/`; it intentionally rejects
  SVG and should not be expanded merely to deliver code-owned decorations.
- Prefer compact, optimized SVG/HTML/CSS illustrations. Decorative images must
  use empty alternative text or `aria-hidden="true"`.
- Existing automated tests cover template parsing/execution, helpers, HTTP
  middleware, security utilities, and local storage. The standard checks are
  `make check` and `make test`; there is no browser or screenshot test harness.

## 2. Proposed Holiday Theme architecture

The request path should remain the same as today:

```text
PostgreSQL holiday settings
  -> HolidayThemeRepository
  -> service.HolidayThemes (defaults, authorization, validation, audit)
  -> web ViewData (normalized active theme only)
  -> existing layout/home templates
  -> base CSS + validated same-origin palette CSS + theme-specific markup/CSS
```

Use these boundaries:

1. **Configuration model:** stores enabled state, selected template, greeting,
   palette tokens, and theme-specific option values. It contains no template
   names, HTML fragments, CSS snippets, animation code, or placement
   coordinates.
2. **Supported-theme registry:** code defines the supported keys, display names,
   defaults, allowed palette fields, typed option schema, and validation. The
   database cannot activate an implementation unknown to the running binary.
3. **Visual implementation:** each holiday owns distinct template markup,
   assets, CSS selectors, keyframes, composition, and breakpoints. A small
   dispatcher chooses the implementation by the validated theme key.
4. **Shared integration shell:** only body/theme identity, greeting placement,
   palette stylesheet loading, non-interactive layering rules, and reduced
   motion rules are common.

Adding a future holiday requires a registry entry and a new visual partial/CSS
section (and assets when needed), but no database schema or route rewrite.
Conversely, changing greeting, palette, or effect settings requires no template
change.

The CMS itself should remain visually neutral. Theme state may be shown in its
form, but holiday palette/decorations should only be added to public renders;
this preserves a predictable recovery path if a public palette is misconfigured.

## 3. Data model

Add migration `004_holiday_themes.sql` with two small tables.

### `holiday_theme_state`

A singleton row controls activation without losing the selected theme's saved
configuration.

| Column | Type | Rule |
| --- | --- | --- |
| `id` | `smallint` | primary key, always `1` via check constraint |
| `enabled` | `boolean` | defaults to `false` for backward compatibility |
| `active_theme_key` | `varchar(64)` | nullable FK to `holiday_theme_configs.theme_key` |
| `updated_by` | `uuid` | nullable FK to `users`, `ON DELETE SET NULL` |
| `updated_at` | `timestamptz` | defaults to `now()` |

The migration inserts row `id = 1, enabled = false`. Disabled is the safe
default for existing and new installations. An enabled row must have a selected
key; enforce this with a check constraint.

### `holiday_theme_configs`

One row retains configuration for each theme.

| Column | Type | Rule |
| --- | --- | --- |
| `theme_key` | `varchar(64)` | primary key; stable code-facing identifier |
| `greeting_title` | `varchar(160)` | plain text, empty allowed |
| `greeting_text` | `varchar(500)` | plain text, empty allowed |
| `palette` | `jsonb` | object of known color-token keys only |
| `effect_config` | `jsonb` | object validated against the selected theme's schema |
| `updated_by` | `uuid` | nullable FK to `users`, `ON DELETE SET NULL` |
| `updated_at` | `timestamptz` | defaults to `now()` |

Seed disabled/default configurations for `new-year` and `spring`; the code
registry remains the source of truth and supplies defaults if a supported row
is absent. Save uses an upsert, so future code-defined themes need no migration.

The common palette should expose only a small semantic set such as primary,
primary-dark, accent, accent-soft, hero background, footer background, surface,
and text. Accept strict six-digit hex colors only. `effect_config` can differ by
theme, for example New Year snow density and light twinkle, versus Spring petal
drift and botanical growth. JSONB is appropriate only for this bounded,
code-validated variation; raw JSON is never shown as the admin interface or
passed directly to templates.

Do not add scheduling or asset URLs in the first version. Do not store derived
CSS. Dates, simultaneous themes, and configurable uploaded visual assets can be
separate future requirements.

## 4. Backend/API changes

- Add domain models for state, stored configuration, normalized palette, active
  public theme, and per-theme normalized options.
- Add a narrow `HolidayThemeRepository` port with methods to read state, load
  one/all configurations, and atomically save a configuration plus singleton
  state.
- Implement the port on the existing PostgreSQL `Store`. State/config updates
  must share a transaction so the public site never observes `enabled=true`
  with missing configuration.
- Add `service.HolidayThemes` for:
  - listing supported themes plus saved/default configurations for the admin;
  - resolving the active public theme;
  - admin-only save/enable/disable;
  - normalizing and validating plain text, palette colors, numeric intensities,
    booleans, and theme-specific options;
  - rejecting unknown theme or option keys;
  - writing `audit_log` entries with entity `holiday_theme`, action `update`,
    and metadata limited to theme key and enabled state.
- Wire the service in `cmd/server/main.go` and pass it to the web server.
- Add `GET /admin/holiday-themes` and `POST /admin/holiday-themes`, both behind
  `requireAdmin`. Use the existing form/422/PRG conventions.
- Add `GET /holiday-theme.css`. It returns only generated declarations for the
  fixed allowlist of CSS custom properties, with `Content-Type: text/css`, an
  ETag/version based on `updated_at`, and revalidation caching. When disabled,
  it should return no theme CSS (204 or an empty valid stylesheet).
- Keep the current CSP unchanged: the stylesheet is same-origin and no inline
  style/script is required.
- `baseData` should load the active theme for public pages. On a holiday lookup
  failure, log the error and render the normal unthemed site; a decorative
  feature must not take down page delivery. Do not decorate admin views.
- No public JSON endpoint and no user cookie/local-storage theme state are
  required. Activation is global and visible on the next SSR request.

## 5. Admin panel changes

Add an admin-only **Holiday themes** navigation entry and a focused form page.
The page should contain:

- a global enable switch;
- a supported-template selector;
- explicit current-state text (enabled/disabled and active template);
- greeting title and message fields with maxlength and rendered validation;
- color inputs plus editable hex values for the bounded common palette;
- a section of controls specific to the selected theme, with human-readable
  labels and conservative defaults;
- a clear reduced-motion note and a link opening the public homepage in a new
  tab for verification;
- one save action. Disabling must preserve all fields.

Use a GET selector (`?theme=new-year`) with the existing `data-auto-submit`
progressive enhancement, so choosing which configuration to edit does not
require a client-side state store. The POST must always revalidate all values;
browser color/input constraints are convenience only. Do not expose raw JSON,
CSS, template names, arbitrary effect counts, z-index, or coordinates.

The activation capability is deliberately restricted to `admin`. If business
requirements later allow editors, that is a one-line route/service policy
decision rather than a data-model change.

## 6. Frontend theme system

Extend `ViewData` with a normalized, zero-value-safe holiday view model. For a
public active theme, SSR should produce:

- a stable body class such as `holiday-theme holiday-theme-new-year` and a
  `data-holiday-theme` identifier;
- an updated `<meta name="theme-color">` from a validated palette value;
- a versioned `<link rel="stylesheet" href="/holiday-theme.css?...">` after
  `app.css`;
- an optional greeting block in a fixed semantic location below the header and
  before page content;
- theme-specific global and homepage partials only for the validated key.

The disabled zero value must emit exactly the normal body class, default meta
color, no palette stylesheet, no greeting, and no holiday markup. This is the
main backward-compatibility guarantee.

Palette CSS should override existing root tokens where possible and add only a
few semantic aliases where the current hard-coded public colors prevent the
required palette change. Do not rewrite unrelated admin styles. Text/background
pairs must meet WCAG contrast targets before save; do not attempt to calculate
or inject arbitrary CSS in templates.

There is no SSR hydration risk because the server emits final markup and theme
identity. Holiday JavaScript, if a theme genuinely needs it, must initialize
only from existing theme-scoped DOM, do nothing when absent, and treat JS as
optional. CSS is preferred for the initial effects.

## 7. Decoration/effect architecture

Create small holiday partials under `templates/holiday/` and parse them into all
page template sets through `NewRenderer`. Use a common dispatcher, but give each
holiday unique named global and homepage partials. Do not build a generic
"particle + corner image + recolor" component and call it multiple holidays.

All decorative layers must:

- be `aria-hidden="true"` or have empty `alt` text;
- use `pointer-events: none`, never cover focus rings, controls, menus, dialogs,
  notices, or selectable text, and stay below interactive content in stacking
  order;
- be clipped to bounded header/footer/hero containers, not create page-wide
  overflow, layout shift, or scrollbars;
- have fixed conservative DOM counts; never create unbounded particles or a
  `requestAnimationFrame` loop;
- animate only transform/opacity where practical;
- remain meaningful as static decoration with JavaScript disabled;
- stop or become static in `prefers-reduced-motion: reduce` rather than merely
  finishing very quickly;
- reduce or remove secondary ornaments at current mobile breakpoints.

The shared config may control `effects_enabled` and a small intensity enum
(`low`, `medium`), but each theme interprets its own typed options. Placement and
composition remain code-owned so they can be art-directed and tested.

## 8. Suggested initial holiday themes

### New Year (`new-year`)

- Palette: deep winter blue/green, warm gold lights, restrained red accent.
- Homepage composition: attach a purpose-built Santa hat to the existing hero
  bus chip or transport-card corner, using that element as the positioning
  anchor across breakpoints. Integrate frost/route sparkle with the existing
  dashed route rings rather than floating an unrelated image.
- Global composition: a shallow garland integrated into header/footer edges,
  kept outside navigation hit areas.
- Effects: bounded CSS snow in the hero only and optional low-frequency light
  twinkle. Reduced motion shows static snow points and unlit/static garland.

### Spring (`spring`)

- Palette: fresh leaf green, blossom rose/lilac, warm light background; retain
  dark readable body text.
- Homepage composition: botanical stems follow one route ring and small blooms
  attach to the card/quick-section boundary. This geometry is different from
  the New Year hat/garland composition.
- Global composition: sparse leaf or flower clusters grown from header/footer
  corners, never a recolored garland.
- Effects: optional gentle bloom reveal and a very small number of drifting
  petals confined to the hero. Reduced motion shows the final botanical state
  with no drifting.

Implement and approve New Year before starting Spring. This preserves the
repository rule that implementation phases are explicitly requested and makes
the second theme prove the extension boundary rather than encouraging a generic
recolored first pass.

## 9. Responsive and accessibility requirements

- Preserve current content order, landmarks, skip link, navigation behavior,
  keyboard access, focus visibility, and touch targets.
- Greeting text is real text, not text baked into an image. Use a heading only
  if it does not create a conflicting page heading hierarchy; otherwise use a
  labelled status/aside-style block without forced announcements.
- Decorative content must not be announced. Meaningful greeting content must
  not use `aria-hidden`.
- Verify WCAG 2.1 AA contrast: at least 4.5:1 for normal text and 3:1 for large
  text and relevant UI boundaries. Reject unsafe text/surface combinations in
  service validation, then manually check composed gradients and imagery.
- At 980px, 760px, and 520px, simplify ornament density and re-anchor homepage
  decoration to the resized hero elements. At 320px there must be no horizontal
  overflow or overlap with hero copy/actions.
- Header decorations must account for the top bar disappearing at 980px and the
  mobile menu becoming an absolute overlay. The menu must remain visually above
  decorations.
- Respect zoom to 200%, increased text length, multiline greetings, Windows
  high-contrast/forced-color usability, and text selection.
- `prefers-reduced-motion: reduce` must disable snow/petal travel, twinkle,
  swaying, and reveal motion with an explicit theme-scoped rule.

## 10. Testing strategy

### Automated

- Service unit tests with fake repositories: default disabled behavior,
  supported-key registry, unknown-key rejection, role enforcement, trimming and
  length limits, strict colors, contrast rejection, per-theme option bounds,
  enable/disable persistence, missing-row defaults, and audit metadata.
- Repository tests where a PostgreSQL test database is available: singleton
  constraints, FK behavior, JSON round trips, upsert, and atomic state/config
  save. Do not add a new database test dependency solely for this feature.
- Renderer tests for disabled, New Year, and Spring view models: all templates
  parse/execute; disabled output has no holiday link/markup; active output has
  the right class, greeting, partial, and escaped administrator text.
- Handler tests for admin authorization, CSRF-compatible POST parsing,
  validation/422, successful 303, CSS content type, disabled CSS, ETag, and
  rejection of CSS injection payloads.
- Static/theme tests or targeted assertions that every animated selector has a
  reduced-motion override and decorative wrappers are non-interactive.
- Run `make check` after every phase. Run `make test` (race detector) before
  completing each implementation theme and the final hardening phase.

### Manual/visual

- Desktop and responsive checks at 1180, 980, 760, 520, and 320 pixels for every
  theme and the disabled state.
- Keyboard-only header/menu, admin form, account, dialogs, links, and focus ring
  checks with decorations active.
- Reduced-motion, 200% zoom, long greeting, no-JavaScript, and forced-colors
  checks.
- Contrast review and readability over every themed background.
- Performance check for DOM count, SVG/image byte size, layout shift, and smooth
  scrolling on a mid-range mobile device. No decoration may delay core content
  or interaction.

## 11. Exact implementation phases

Only one phase should be implemented per explicit request.

### Phase 1 — Persistence and core service (next phase)

Add the disabled-by-default tables, domain types, repository port/store, theme
registry/defaults, validation, service methods, and focused unit tests. Do not
wire public templates or admin routes yet. The application must build and behave
unchanged.

### Phase 2 — Admin configuration

Wire the service, add admin-only GET/POST routes and form rendering, audit
updates, server-side error display, navigation, and admin form styles. Saving
and disabling configurations must work, but public pages remain visually
unchanged.

### Phase 3 — Public activation shell, palette, and greeting

Resolve active configuration into `ViewData`; add safe body/meta/link/greeting
integration and the generated palette CSS endpoint. Verify disabled output is
unchanged and admin pages stay neutral. Do not add holiday-specific decorations
yet.

### Phase 4 — New Year visual implementation

Add distinct New Year global/home partials, optimized assets if needed, scoped
styles, bounded effects, mobile compositions, and explicit reduced-motion
fallbacks. Complete visual/accessibility/performance acceptance for this theme.

### Phase 5 — Spring visual implementation

Add the independent botanical markup, assets, placement rules, animation, and
responsive/reduced-motion behavior. Confirm it reuses configuration and
activation infrastructure without copying or recoloring New Year components.

### Phase 6 — Cross-theme hardening and documentation

Run full automated/manual matrices, fix only holiday-related regressions,
document administrator usage and the code steps for adding another holiday,
and finalize production asset/performance review.

## 12. Files expected to be modified in each phase

Paths marked **new** do not currently exist.

### Phase 1

- `internal/platform/database/migrations/004_holiday_themes.sql` (**new**)
- `internal/core/domain/models.go`
- `internal/core/ports/ports.go`
- `internal/core/service/holiday_themes.go` (**new**)
- `internal/core/service/holiday_themes_test.go` (**new**)
- `internal/platform/database/holiday_theme_store.go` (**new**)

### Phase 2

- `cmd/server/main.go`
- `internal/delivery/web/server.go`
- `internal/delivery/web/render.go`
- `internal/delivery/web/admin_handlers.go`
- `internal/delivery/web/templates/admin-holiday-themes.gohtml` (**new**)
- `internal/delivery/web/templates/partials.gohtml`
- `internal/delivery/web/static/css/app.css`
- `internal/delivery/web/render_test.go`
- `internal/delivery/web/holiday_handlers_test.go` (**new**, if focused handler
  tests are clearer than extending `server_test.go`)

### Phase 3

- `internal/delivery/web/server.go`
- `internal/delivery/web/render.go`
- `internal/delivery/web/holiday_handlers.go` (**new**)
- `internal/delivery/web/templates/layout.gohtml`
- `internal/delivery/web/templates/partials.gohtml`
- `internal/delivery/web/static/css/app.css`
- `internal/delivery/web/render_test.go`
- `internal/delivery/web/holiday_handlers_test.go` (**new or extended**)

### Phase 4

- `internal/delivery/web/render.go`
- `internal/delivery/web/templates/layout.gohtml`
- `internal/delivery/web/templates/home.gohtml`
- `internal/delivery/web/templates/holiday/dispatch.gohtml` (**new**)
- `internal/delivery/web/templates/holiday/new-year.gohtml` (**new**)
- `internal/delivery/web/static/css/app.css`
- `internal/delivery/web/static/img/holiday/new-year/` (optional optimized
  embedded assets, **new**)
- `internal/delivery/web/render_test.go`
- `internal/core/service/holiday_themes_test.go`

### Phase 5

- `internal/delivery/web/templates/holiday/dispatch.gohtml`
- `internal/delivery/web/templates/holiday/spring.gohtml` (**new**)
- `internal/delivery/web/static/css/app.css`
- `internal/delivery/web/static/img/holiday/spring/` (optional optimized embedded
  assets, **new**)
- `internal/delivery/web/render_test.go`
- `internal/core/service/holiday_themes_test.go`

### Phase 6

- `README.md` (administrator operation summary)
- `docs/HOLIDAY_THEMES_PLAN.md` (only if implementation decisions changed)
- `docs/HOLIDAY_THEMES_STATUS.md`
- Holiday files from phases 1–5 only when a test exposes an in-scope defect

`internal/delivery/web/static/js/app.js` is intentionally absent from the
expected list. Add theme-scoped JavaScript only if a reviewed visual design
cannot meet its requirement with accessible, bounded CSS; it is not required by
the proposed initial effects.

## 13. Risks and edge cases

- **Unknown/stale theme key:** a database key unsupported by the binary must
  resolve to disabled, be logged, and never select a template dynamically.
- **Configuration/runtime mismatch during deployment:** registry defaults and
  disabled fallback allow old/new binary and migration ordering without a broken
  page. Apply migration before administrators can activate a theme.
- **CSP and injection:** never place saved colors in inline style, accept raw CSS,
  or convert arbitrary JSON keys into declarations. Generated CSS uses fixed
  property names and validated hex values only.
- **Palette readability:** native color inputs do not ensure contrast. Validate
  important pairs server-side and perform visual review for gradients and
  decorative overlays.
- **Partial database failure:** theme reads are non-critical and fail closed to
  the base theme. Theme saves fail atomically and show an error; they must not
  leave enabled state pointing at incomplete config.
- **Caching/stale CSS:** version the link, send an ETag, and require revalidation.
  Disabling must remove the link on the next page response.
- **Admin recovery:** public palette and decorations never style the CMS, so an
  administrator can always disable a problematic theme.
- **Mobile collisions:** anchors inside the current CSS-built hero move at 760
  and 520 pixels. Each theme needs explicit breakpoint positioning, not one
  desktop absolute coordinate.
- **Header/menu stacking:** global decorations must remain below the sticky
  header's controls and mobile menu and must not create a new blocking stacking
  context.
- **Motion and power use:** no full-page canvas, unbounded DOM generation, or
  continuous JavaScript loop. Bound element counts and stop motion under reduced
  motion or when effects are disabled.
- **Long/missing greeting:** empty text hides the greeting; maximum-length and
  multiline text must wrap without shifting decorations over controls.
- **No JavaScript:** SSR identity, palette, greeting, and static decorations must
  still work. Effects are enhancement only.
- **Uploads/assets:** current uploader rejects SVG and uploads are mutable external
  files. Keep implementation-owned decoration assets embedded initially.
- **Multiple administrators:** state/config save must be one transaction; last
  successful save wins and `updated_at`/audit identify the change. Optimistic
  locking can be added later if concurrent editing becomes a real issue.
- **Over-generalization:** the second theme is the architecture proof. Do not
  force Spring into New Year DOM merely to reuse selectors; share only the shell
  and primitives that are genuinely common.

## 14. Acceptance criteria

### Shared system

- The feature is disabled after migration and the public/admin output remains
  functionally backward compatible.
- An administrator can select, configure, enable, switch, and disable a supported
  theme through CSRF-protected SSR forms; an editor/user cannot.
- Disabling retains per-theme settings. At most one global theme is active.
- Greeting and palette changes appear on public SSR responses without restart or
  client storage.
- Unknown keys, malformed JSON, invalid colors, unsafe contrast, and out-of-range
  effect options are rejected or fail closed; no saved value becomes raw
  HTML/CSS/JavaScript.
- Theme changes create a useful audit entry without storing the full greeting or
  configuration payload in audit metadata.
- Admin pages remain unthemed and usable as a recovery surface.

### Visual implementation

- New Year and Spring have recognizably different markup, composition,
  placement, and animation—not recolored copies.
- The New Year hat is naturally anchored to the existing homepage route/card
  illustration, and header/footer garland never blocks navigation.
- Spring botanicals integrate with existing hero geometry and use their own
  placement/effect rules.
- Decorative elements are ignored by assistive technology, do not accept pointer
  events, do not obscure text/focus/controls, and cause no horizontal overflow.
- Layout remains usable at 320px and at the repository's existing breakpoints;
  text remains readable at 200% zoom.
- Reduced-motion users receive a static, complete design with no snow/petal
  travel, twinkle, sway, or reveal animation.
- Core text/UI contrast meets WCAG 2.1 AA and the site remains fully operable with
  JavaScript disabled.
- Effects have bounded DOM/asset cost, no continuous JS animation loop, no
  material layout shift, and no observable delay to core interaction.

### Verification

- New and updated unit/handler/renderer tests pass.
- `make check` passes in each phase; `make test` passes before each visual phase
  is accepted.
- Manual responsive, keyboard, reduced-motion, zoom, contrast, no-JS, and
  performance checks are recorded for disabled, New Year, and Spring states.
