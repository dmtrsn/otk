# Holiday Themes implementation status

## New Year visual redesign — Nordic Nightfall (completed)

- Discarded the complete `Winter Glass & Warm Lights` visual layer instead of
  preserving its composition. The twin header frost wires and crystals,
  amorphous hero glass panel, scratch-like side bough, former light positions,
  three-crystal arrangement, far/mid/near snow treatment, footer bough, and
  stage-positioned hat were removed from emitted markup and active CSS. Older
  tree, garland, snowbank, bokeh, pinecone, berry, and bus-hat selectors remain
  retired as well.
- Preserved the database-backed Holiday Theme infrastructure without changing
  its contract: supported-theme selection, administrator enable/disable state,
  greeting and palette configuration, bounded effect options, fail-closed
  routing, generated same-origin palette CSS, server-rendered plugin dispatch,
  preview harness, and shared accessibility/security boundaries all remain in
  place. No other holiday template or visual system was changed.
- Rebuilt the homepage around one asymmetric `Nordic Nightfall` composition.
  The existing transport card remains the dominant product object; a cropped
  evergreen crescent enters from the upper-right behind it, five champagne
  micro-lights sit inside the foliage, one larger translucent champagne bauble
  and one smaller smoked-ruby bauble hang in the open edge space, and one large
  plus one small geometric crystal sit at low opacity on the opposite plane.
  Cool ice atmosphere and warm restrained illumination provide the primary
  contrast while the normal OTK hierarchy and negative space remain intact.
- The evergreen is a new internal SVG illustration made from an irregular
  curved stem, unique branch directions, subdued foliage masses, and layered
  curved pine-needle paths in three muted green tones. It does not reuse the
  former branch layout, repeated sprigs, CSS triangles, tiered tree, or
  procedural needle rectangles. There is no traditional header garland.
- The two new vector ornaments use restrained translucent gradients, fine
  champagne threads and caps, small reflected highlights, soft edge strokes,
  and bounded shadows. Their scale and overlap are intentionally unequal; the
  card hides part of the larger bauble so the objects feel integrated rather
  than arranged in a row.
- Rebuilt the Santa hat as a separate muted-red velvet and warm-white fur SVG.
  It is now structurally nested in the fixed outer `.bus-chip` square, after
  the configured inner icon, instead of being positioned relative to the
  whole hero. The square keeps its size and the administrator-owned icon keeps
  its source and dimensions. Icon fallback/preview JavaScript now replaces
  only icon nodes, so a failed configured icon cannot delete the attached hat.
- Replaced the old snow choreography with a quieter configured field using
  distant, veil, and very rare accent layers. The default twelve elements are
  distributed as eight tiny distant points, three fine flakes, and one accent;
  no runtime nodes, timers, canvas, or animation loop are used. Snow remains
  confined to the hero illustration and is absent from content and navigation.
- Kept the header visually normal. Its only seasonal mark is a two-pixel cool-
  to-champagne horizon along the lower edge. Header content and navigation stay
  at the existing control layer, dropdowns remain above it, and the mobile menu
  continues to render as the ordinary opaque menu sheet. Every decorative root
  and descendant is pointer-inert and hidden from assistive technology.
- Interior pages receive only the winter palette, greeting, header horizon,
  and a small cropped evergreen/two-light footer echo. They do not render the
  hero art, ornaments, snow, crystal watermark, or hat.
- Tablet and mobile are independently simplified: snow is capped at nine and
  five visible elements, the large crystal and ruby ornament are removed on
  narrow screens, highlight needles and two secondary lights disappear, the
  footer echo is shortened, and the hat gets breakpoint-specific size and
  offsets while remaining attached to the square. The composition creates no
  horizontal document overflow.
- Optional movement is limited to slow asynchronous opacity breathing and
  transform/opacity snow drift. `prefers-reduced-motion: reduce` hides the snow
  field and freezes all lights while preserving the evergreen, ornaments,
  crystals, hat, palette, and static illumination. Forced-colors keeps the
  existing decoration-hiding recovery behavior.
- Renderer/handler regression coverage now verifies theme resolution, the
  homepage-only hat flag, structural hat attachment, configured inner-icon and
  transport-card preservation, New Year-only markup, normal/other-theme
  isolation, navigation preservation, non-interactive decoration, the new
  bounded snow distribution, reduced-motion guards, retired marker removal,
  and icon fallback behavior that preserves attached decoration.
- Verification passed the focused Holiday Theme suite, the JavaScript syntax
  check, `make check`, the race-enabled `make test`, and `make build`. Headless
  Chrome review covered the homepage at 1919px, 1366px, 768px, and 500px; an
  open desktop submenu; the open mobile menu; the long interior page and
  footer; and reduced motion. The measured layouts had no horizontal overflow,
  holiday art blocked no navigation/account control, and reduced motion
  reported zero running animations.

## Previous New Year visual rebuild — Winter Glass & Warm Lights (superseded)

- Discarded the previous evergreen-polish composition instead of continuing to
  tune it. The full-width 44px garland rail, fifteen repeated sprigs, rebuilt
  tiered tree, ornaments, topper, foliage snow caps, large bokeh discs, and the
  duplicated tree/garland/footer drawing system were removed from both markup
  and CSS.
- Reframed New Year as a restrained `Winter Glass & Warm Lights` skin. The
  existing light OTK layout remains primary, while pale ice, winter navy,
  muted evergreen, warm champagne illumination, a translucent hero surface,
  and a few vector crystals provide the seasonal atmosphere. Theme colors use
  the existing administrator-backed palette aliases; red remains confined to
  the Santa hat.
- Replaced the full tree with one cropped, asymmetric inline-SVG evergreen
  bough entering from the right edge of the homepage transport-card scene. Its
  curved stems and batched irregular needle paths provide layered vector depth
  without mirrored tree tiers, repeated CSS triangles, or a node per needle.
  Four non-synchronized micro-lights are embedded in the bough; no ornaments
  or additional Christmas objects compete with the configured card.
- Replaced dense header foliage with two extremely shallow frost-line corner
  accents. The entire center navigation zone stays undecorated; header content
  and dropdowns retain their established layers, and the corner accents are
  removed at the tablet/mobile navigation breakpoint. The mobile menu remains
  the normal full-width white sheet above all page decoration.
- Kept one quiet footer echo: a single cropped vector bough in the upper-right
  corner with three warm lights and one small geometric crystal. Interior
  pages receive only the palette, calm header frost line, greeting, and footer
  echo; the hero glass, evergreen, snow, crystals, and hat remain homepage-only.
- Preserved and slightly reduced the polished Santa hat as an independent,
  pointer-inert SVG over the upper-right corner of the fixed outer icon square.
  It remains outside the administrator-owned icon markup and never changes the
  configured inner image. Dedicated tablet and mobile offsets keep the same
  attachment while reducing its width from 60px to 53px and then 44px.
- Retained the configured bounded snow field and far/mid/near SSR depth classes,
  but reduced particle opacity, speed, scale, and mobile visibility. Static
  geometric SVG crystals and the glass/ice glow carry more atmosphere than
  snowfall. Mobile removes the large background crystal, hides highlight
  needles, caps visible snow at six, and reduces the footer composition rather
  than shrinking the complete desktop scene.
- Motion remains limited to slow opacity-only, asynchronous light breathing
  and transform/opacity snowfall. `prefers-reduced-motion` removes snowfall and
  freezes every micro-light while preserving the hat, glass, evergreen, static
  lights, crystals, palette, and greeting. All decorative roots remain
  `aria-hidden`, pointer-inert, bounded, below controls, and hidden in forced
  colors.
- Renderer regression coverage now asserts the new header corners, hero glass,
  cropped bough, crystals, footer bough, configured snow depths, and Santa hat;
  verifies the previous garland/tree markers are absent; and continues to
  protect navigation, administrator card/icon configuration, other themes,
  effects-disabled rendering, non-home pages, reduced motion, and forced
  colors.
- Verification passed the focused Holiday Theme suite, `make check`, the
  race-enabled `make test`, `make build`, the JavaScript syntax check, and
  `git diff --check`. Headless Chrome review covered 1920, 1366, 980, 760, 500,
  and exact 320 CSS pixels, including the transport-card/hat composition,
  desktop dropdown, mobile menu, interior page, footer, and reduced motion.
  The exact 320px audit found no document-width overflow and no running New
  Year animation with reduced motion enabled.

## Focused New Year evergreen polish (completed)

- Restored a small vector Santa hat over the upper-right corner of the fixed
  homepage icon square. The hat is a separate pointer-inert New Year layer with
  a curved muted-red body, folded shading, irregular warm-white trim, soft
  pom-pom, and restrained shadow. It does not enter the administrator-owned
  icon markup, replace the configured image, resize the square, or move its
  contents; breakpoint-specific size and offsets preserve the same corner
  relationship down to narrow mobile.
- Replaced the sparse light wire with a dedicated 44px evergreen rail below the
  desktop header content. Fifteen varied sprig instances overlap along an
  irregular spine, using deep, medium, and highlighted needle layers plus four
  small asymmetric snow caps. Nine warm champagne micro-lights sit inside the
  foliage and use slow non-synchronized opacity breathing only when configured.
- Added two reusable SVG evergreen sprig primitives. Each combines organic
  foliage masses, individual round-ended needle texture, highlights, and a
  curved stem. The header garland, hero tree, and quieter footer corner reuse
  those primitives instead of maintaining unrelated drawing systems or adding
  a DOM node per needle.
- Rebuilt the hero evergreen as a cropped side-entering fir with seven
  progressively wider irregular branch tiers and six secondary depth branches.
  Overlap and small negative spaces create a natural tapered silhouette behind
  the existing transport card. Five embedded warm lights, three restrained
  ornaments, three uneven snow accents, and a very small warm topper remain
  subordinate to the card and page content.
- The normal header content has a clean band above the garland. Desktop
  navigation is at layer 3 and submenus at layer 5 while the rail remains at
  layer 1. At the existing mobile breakpoint the open navigation becomes a
  viewport-wide fixed panel at layer 6, fully covering the decorative rail;
  the logo, hamburger, account button, menu items, and dropdown controls remain
  unobscured. All decoration roots and descendants remain pointer-inert and
  hidden from assistive technology.
- Tablet/mobile deliberately simplify instead of shrinking the desktop scene:
  secondary garland sprigs and alternating lights disappear, hero branch tiers
  and depth branches are reduced, snow remains capped at the previous 12/8
  thresholds, and the hat scales to 54px then 47px while staying on the square.
- Reduced motion removes snowfall and all fairy-light breathing while retaining
  the complete static garland, tree, footer foliage, and hat. The implementation
  remains server-rendered, uses no holiday JavaScript or external assets, and
  keeps bounded SVG reuse, particles, filters, and opacity-only light motion.
- Renderer regression coverage now verifies the restored hat, reusable sprigs,
  new garland/tree markers, effects-disabled static composition, homepage-only
  placement, configured inner-icon preservation, pointer/motion safeguards, and
  explicit mobile navigation stacking. Other Holiday Themes and the unthemed
  output keep their existing isolated template paths.
- Verification passed `make check`, `make build`, the JavaScript syntax check,
  and `git diff --check`. Headless Chrome review covered the homepage at 1440,
  1366, 980, 760, 520, and exact 320 CSS pixels, the transport-card/hat area,
  open desktop submenu, open full-width mobile menu, footer foliage, and reduced
  motion. The browser reported no horizontal overflow or holiday-blocked
  controls; exact 320px reduced motion reported zero running animations.

## Previous focused New Year redesign — Modern Winter Evening (completed; subsequently refined)

The following records the preceding simplification pass. Statements about the
removed hat, thin wire, and line-built branch are superseded by the focused
evergreen polish above; its palette, layered snowfall, and content hierarchy
remain in force.

- The previous New Year composition was visually over-specified: a full-width
  evergreen garland crossed the header, while berries, two large warm glows,
  route sparkles, a card snow ridge, pinecone, footer snowbank, and a large red
  Santa hat all competed with the normal OTK hero and transport card. The
  repeated shadows and simultaneous decorative focal points made the otherwise
  functional theme feel closer to a holiday illustration than a professional
  seasonal brand skin.
- Removed the Santa hat completely instead of restyling the gimmick. Also
  removed the header foliage/berries, hero pinecone/berries, card snow ridge,
  free-floating diamond sparkles, duplicate glow discs, and full-width footer
  snowbank. Their markup, CSS selectors, keyframes, and responsive exceptions
  no longer remain.
- Retained the strongest existing ideas: a light readable page, deep winter
  blue identity, warm champagne illumination, geometric snowflakes, one
  restrained evergreen accent, and all decoration outside the administrator-
  controlled transport card and fixed adjacent icon square.
- The final default palette remains administrator-compatible and intentionally
  small: deep navy `#071F35`, cool blue `#174F73`, icy hero blue `#E8F0F4`,
  champagne gold `#C99C46`, warm surface white `#FFFFFF`, and text `#152536`.
  Scoped CSS aliases derive the main winter/gold colors from the generated
  palette tokens; the decorative warm-white snow is `#FBFDFF`, with restrained
  evergreen `#214B42` and soft needles `#5F8879`. No database migration was
  needed and customized administrator palettes remain authoritative.
- Replaced the generic snow list with one bounded configured set assigned to
  explicit `far`, `mid`, and `near` depth classes during SSR. At the default
  density of 12 this yields seven quiet far particles, three geometric middle
  flakes, and two larger near flakes. The layers vary position, scale, opacity,
  duration, delay, drift, and rotation; near flakes are few, faster, and use
  only a tiny local blur. CSS transforms and opacity provide all motion, with
  no timers, runtime node creation, canvas, or request-animation-frame loop.
- Replaced the full evergreen garland with an asymmetric thin wire carrying
  five shaped warm-white/champagne bulbs. Optional movement is a slow,
  non-synchronized 8.8–11.4 second breathing cycle rather than blinking. The
  footer uses one smaller evergreen corner echo with two warm points rather
  than repeating the header treatment.
- The homepage now owns the seasonal focal point: one translucent cool halo
  behind the existing route/card illustration, three static vector crystal
  variants, one modern line-built evergreen branch, and two contained branch
  lights. The normal transport-card markup, configured image/background,
  labels and colors, fixed outer icon square, and configured inner icon are not
  selected or overridden by New Year CSS.
- Desktop keeps the complete asymmetric scene. At tablet sizes the unrelated
  page-level ring is removed; at 760px snow is capped to 12 rendered particles;
  at 520px it is capped to eight, two header bulbs and secondary crystal/bokeh
  details are hidden, and the footer branch is simplified. Decorations remain
  clipped, pointer-inert, below menus and controls, and do not create horizontal
  overflow at an emulated exact 320 CSS pixels.
- Reduced-motion mode removes continuous snowfall and stops all bulb/branch
  breathing while preserving the static wire lights, refined crystals,
  evergreen compositions, cool halo, palette, and greeting. Browser inspection
  reported zero running animations with reduced motion enabled. Forced-colors
  continues to use the shared decoration-hiding safeguard.
- The development preview harness still renders through the production
  renderer and now also supports a short interior content-page view for visual
  acceptance. Automated regression coverage verifies all three snow depths,
  configured density, static effects-disabled output, safe decorative roots,
  removed legacy markers, global-versus-home placement, unchanged navigation,
  and administrator-owned card/icon output.
- Verification passed focused Holiday Theme tests, `make check`, `make test`,
  `make build`, the JavaScript syntax check, and `git diff --check`. Headless
  Chrome review covered the homepage at 1440, 1366, 980, 760, and 520 CSS
  pixels, exact 320px emulation, the interior content view, the full-page footer,
  desktop submenu/mobile-menu DOM states, and reduced motion. Reported checks
  found no horizontal overflow or decoration-blocked controls.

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
- At that phase, `Новый год` received a fuller warm winter-evening treatment;
  the focused Modern Winter Evening redesign above has since replaced its
  garland, hat, berries, pinecone, snowbank, and snowfall styling. The earlier
  removal of the direct `.transport-card` theme override remains in force, so
  administrator-controlled background and label styling stay authoritative.
- Added one reusable `holiday-fall-field` / `holiday-falling-piece` CSS
  primitive. Women's Day still uses the shared falling animation; New Year now
  keeps the same bounded positioning primitive but owns its depth-aware
  transform/opacity keyframe. No JavaScript timers, canvas, or accumulating DOM
  were added; the existing JavaScript remains limited to normal
  navigation/admin behavior.
- Desktop keeps the full edge/hero/footer compositions. Laptop and tablet rules
  reduce header and footer scale; mobile hides secondary floral/snow details,
  lowers particle counts, and simplifies rather than uniformly shrinking each
  scene. Decorative roots remain `aria-hidden`, pointer-inert, and below
  controls. Reduced motion removes falling fields and keeps the applicable
  static botanical, memorial, evergreen, snowflake, and light compositions.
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
