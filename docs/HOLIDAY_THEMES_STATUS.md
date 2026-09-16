# Holiday Themes implementation status

## Current New Year implementation — screenshot rebuild (2026-09-17)

The attached screenshot from the September 17 request supersedes every older
New Year visual plan and acceptance record below. See
[the rebuild report](NEW_YEAR_SCREENSHOT_REBUILD.md) for implementation, files,
responsive decisions, verification and limitations.

The normal OTK design is retained with newly drawn fir framing, card-edge snow,
one hat on the real icon square, small cream/red parcels, one cone and restrained
right-header/footer foliage. Old snowfall, crystals, background plane, light
strand, baubles and lower-section frost were removed. There is no animation.
Migration 021 restores OTK colors only for the untouched previous default;
custom settings and the Holiday Themes architecture remain intact.

All subsequent New Year sections are historical, not current design authority.


## Current New Year redesign checkpoint — Winter Atelier

The authoritative current state is [NEW_YEAR_REDESIGN_STATUS.md](NEW_YEAR_REDESIGN_STATUS.md).
All ten redesign phases are COMPLETE. Phase 10 final visual acceptance includes
two fresh Chrome passes, a scoped cleanup audit and passing build/test checks.
See [final acceptance](NEW_YEAR_REDESIGN_ACCEPTANCE.md) for findings, coverage
and limits. Accepted static artwork is unchanged.
Earlier New Year entries below are historical and do not override the current
[design brief](NEW_YEAR_REDESIGN_DESIGN.md).

## New Year Phase 10 — final visual acceptance (completed)

- Reviewed desktop 1920, laptop 1366, tablet 768, narrow 390/320, real dropdown
  and mobile navigation, transport stage, header/footer, interior and configured
  preview. Reduced-motion and frozen-animation views retain a finished design.
- PASS 1 found no major visual defect; PASS 2 retained accepted spacing, scale,
  saturation, shadows, highlights and glow after native-size/detail inspection.
- Updated a stale comment. Cleanup audit retained both live snow durations,
  all six SVGs, used properties, distinct animations and required responsive rules.
- `make check`, `make test` (race), `make build`, JavaScript syntax/browser
  navigation and `git diff --check` pass. Shared infrastructure and other themes
  remain unchanged. All redesign phases COMPLETE; stop after final commit.

## New Year Phase 9 — responsive integration (completed)

- Preserved the accepted Winter Atelier artwork and mobile recomposition: hat,
  dedicated small bough, one steady bulb, no narrow-mobile ornaments/snow.
- Fixed the New-Year-only body minimum so exact 320px windows with classic
  scrollbars reflow without horizontal overflow; no clipping workaround.
- Verified 1920/1366/tablet/narrow mobile and breakpoint boundaries, real
  dropdown/mobile navigation, footer and reduced motion. All six real interior
  templates retain only quiet edge art/greeting; no homepage scene or motion.
- Preview now resolves New Year defaults through the production service and
  shares actual palette/card CSS generation plus embedded assets and templates.
  Removed script-forced menu states; added populated interior and custom CMS
  card/icon fixtures. Admin copy clarifies saved-active preview semantics.
- CMS custom icon, background image/color, label text/color and hidden title
  verified across five widths. No live database settings were modified.
- `make check`, race-enabled `make test`, `make build`, JS syntax and diff
  checks passed. Phase 10 remains NOT STARTED; stop after the Phase 9 commit.

## New Year Phase 8 — restrained atmosphere (completed)

- Added only the approved Winter Atelier atmosphere: server-bounded snow inside
  the homepage stage and three tiny foliage-attached warm bulbs. Low/medium
  snow caps are 6/12 with far/mid/near depth variation; responsive visible caps
  are 6/4/0 at 980/760/520. No snow reaches headers, greetings, content or footer.
- Only two desktop/tablet hero bulbs breathe, asynchronously over 12.4/13.7
  seconds and only when effects plus light twinkle are enabled. The third hero
  bulb and all header/footer bulbs remain static; narrow mobile keeps one steady
  hero bulb. There is no flash, swing, bounce, spin or scale animation.
- Reduced motion removes moving snow and stops light breathing while retaining
  the complete static hat, foliage, ornaments, garlands, snow deposits and
  steady bulbs. Effects-off likewise remains a complete static composition.
- Performance is bounded to at most 12 snow animations and two opacity breaths;
  keyframes use only transform/opacity. Absolute positioning prevents layout
  shift. No JavaScript, timers, canvas, runtime DOM creation, assets or network
  requests were added, and no long-lived `will-change` layers are reserved.
- Focused renderer/theme tests and browser checks cover counts, depth balance,
  flags, motion guards, 1440/760/520 behavior, reduced motion, overflow and hit
  safety. Final repository checks are recorded in the redesign status.

## New Year Santa-hat corner positioning refinement (current)

- Kept the **Quiet Winter City** composition and every non-hat visual decision
  unchanged. This refinement touches only the New Year hat's anchored CSS,
  focused regression assertions, and this status record.
- The hat remains a decorative SVG sibling after the administrator-selected
  icon inside the fixed, positioned `.bus-chip` outer square. Its width is now
  64px against the unchanged 72px desktop square and 49px against the unchanged
  55px narrow-mobile square, so it reads as an accent rather than a second hero
  object. The icon's existing 58% size and 21% inset are untouched.
- Refined upper-right offsets make the fur overlap the square surface while
  ending before the inner icon inset. A five-degree local lean combines
  naturally with the square's existing seven-degree rotation, and the previous
  broad drop shadow is reduced to a two-pixel contact-scale shadow. The hat
  remains `aria-hidden`, pointer-inert, New-Year-only, and moves with the square.
- Browser review at 1920px, 1366px, 768px, 500px, and exact 320px confirmed
  visible trim-to-square contact, a clear inner icon, no horizontal overflow,
  and no blocked controls. The same upper-right relationship is retained by the
  dedicated narrow-mobile size and offsets; the hat is never hidden.
- Focused renderer/CSS regressions, `make check`, `make build`, and
  `git diff --check` passed.

## New Year clean-sheet recreation — Quiet Winter City (base design)

- The previously shipped New Year visual system was intentionally treated as
  nonexistent during design. It was neither preserved nor used for palette,
  composition, foliage, ornament, snow, light, or animation decisions. Only
  after the replacement had passed its visual review was the retired New Year
  markup and CSS inspected for safe removal. Older New Year status entries
  below are retained as project history and are superseded by this section.
- Integration lessons came from the successful **День знаний** and **День
  весны** themes: attach artwork through the real holiday hooks, use the actual
  transport-card stage instead of imagined wrappers, keep decoration at the
  page edges and behind content, reduce it deliberately at responsive
  breakpoints, and preserve a small static composition when motion is disabled.
  Their artwork, palette, and compositions were not copied.
- The new concept is **Quiet Winter City**: a modern winter-morning streetscape
  behind the real homepage transport card. Layered pale-blue building
  silhouettes, snow-softened rooflines, a restrained set of champagne-lit
  windows, one partially cropped frosted-glass ornament, and sparse static snow
  grains create the contrast of winter cold and warm civic light. The normal
  OTK header, typography, content, calls to action, route card, and quick links
  remain the visual foundation.
- The homepage contains the only major scene. It is one asymmetric composition
  inside the existing `.transport-card-stage`, with the card and fixed square
  above it. The header receives no decorative object, so the logo, desktop
  navigation, dropdown triggers, account controls, and mobile menu remain
  completely clean. Interior pages receive only the theme palette, greeting,
  and a quiet city-line echo at the far edge of the footer.
- The mandatory Santa hat is a new lightweight internal SVG nested inside the
  fixed outer `.bus-chip`, immediately after the administrator-selected inner
  icon. Curved muted-red cloth, an asymmetric shaded fold, warm off-white fur,
  a small pom-pom, and a contact shadow make the trim visibly rest on the
  square's upper-right corner. The 72px outer square and 58% inner-icon geometry
  remain unchanged; the hat neither replaces nor obscures the configured icon.
- Transport-card backgrounds, images, labels, label visibility and colors, and
  the adjacent square's inner icon are still produced exclusively by the
  administrator configuration. The New Year stylesheet does not target the
  card or inner icon for visual overrides. Every decorative root is
  `aria-hidden` and pointer-inert through the shared decoration guard.
- Desktop and laptop retain the complete city, glass ornament, warm windows,
  sparse snow, and hat. Tablet rebalances the stage without moving the real
  card. Narrow mobile keeps the hat and a simplified low city silhouette while
  dropping the ornament, secondary building depth, most snow grains, and
  animated windows. The mobile navigation remains a clean full-width fixed
  panel; exact 320px review found no horizontal overflow.
- Motion is limited to four selected windows using very slow, asynchronous
  opacity breathing when the existing `light_twinkle` option is enabled. Snow
  is static and no JavaScript, timers, canvas, or continuously created DOM
  nodes are used. `prefers-reduced-motion` removes all decorative animation,
  while the complete static artwork remains; forced-colors mode hides the
  purely decorative layer.
- Three browser-guided passes were completed. The composition pass replaced an
  over-linear first skyline with layered filled architecture and protected the
  stage's negative space. The artwork pass corrected inherited SVG strokes,
  refined the glass, window light, snow shelf, and physically attached hat.
  The polish pass tuned scale, opacity, shadows, mobile reduction, footer
  restraint, dropdown/menu stacking, and responsive overflow.
- Final visual review covered 1920px, 1366px, 768px, 500px, exact 320px,
  desktop dropdown open, mobile navigation open and closed, the transport-card
  area, full homepage, footer, an interior content page, the manual Holiday
  Theme preview, and reduced motion. Hit testing found no decoration-blocked
  controls; the hat remained attached and clear of the icon at every width.
- The retired New Year header cascade, evergreen/garland system, midnight
  ribbon, bursts, sparks, previous ornament and hat, responsive workarounds,
  animation selectors, CSS variables, and renderer helper were removed rather
  than left hidden below the replacement. Shared Holiday Theme infrastructure
  and every other theme remain unchanged.
- Renderer regression coverage now verifies New Year resolution and stylesheet
  loading, homepage-only scene and hat behavior, attachment to the fixed outer
  square, configured inner-icon and transport-card authority, unchanged
  navigation structure, pointer safety, reduced-motion and forced-colors
  guards, effects-disabled static artwork, retired-marker absence, no-theme
  rendering, interior-page restraint, and isolation from other themes.
- Final verification passed `make check`, the race-enabled `make test`, `make
  build`, the JavaScript syntax check, focused Holiday Theme/template tests,
  and `git diff --check`.

## New Year detail enrichment — evergreen framing and corner-set hat (completed)

- Preserved the successful **Warm Midnight Departure** homepage composition,
  palette, transit ribbon, midnight burst, bounded sparks, greeting, card, and
  administrator-owned card/icon output. This pass changed only New Year visual
  markup, scoped styling, regression expectations, and this status record.
- The pre-edit audit found that the hat was positioned `top: -29px; right:
  -18px` and rotated `-5deg` inside the already `7deg`-rotated fixed square.
  Its effective page angle was therefore only about two degrees, and nearly
  the whole trim sat over the square instead of bearing on its corner.
- Redrew the mandatory hat with a more curved crown, shaded fold, folded-tip
  highlight, detailed pom-pom, sculpted trim, highlight stitching, and a small
  contact shadow. It now uses a restrained `9deg` local rotation (about
  sixteen degrees with the square), leans outward from the upper-right corner,
  and overlaps only the square's top edge. Browser geometry confirmed that the
  trim ends above the inner icon at desktop, tablet, 500px, and exact 320px;
  the configured icon remains unobscured and unchanged.
- Replaced the two-pixel header edge with a custom lower-left evergreen
  cascade. Three reusable SVG spray geometries combine compound, long, and fan
  branches with irregular scale, overlap, direction, and spacing. Four
  coordinated pine tones, rounded needle layers, a fine organic stem, sparse
  frost, six warm micro-lights, and one small burgundy glass ornament create
  detail inside a deliberately bounded corner composition. The foliage stays
  below the brand baseline and tapers before the central navigation zone.
- Replaced the footer star trail with a distinct, darker top-right evergreen
  composition. It reuses the needle language without mirroring the header,
  changes branch direction and density, uses four quieter lights, one frosted
  blue/champagne ornament, and occupies a dedicated padded band above all
  footer headings and links.
- Micro-lights use tiny warm-white cores, champagne halos, an integrated wire,
  and independent 12.8–17.2 second opacity breathing. Durations and negative
  delays are deliberately non-synchronized; the curve follows approximately
  `0.72 -> 1 -> 0.82`. Effects-disabled output keeps the complete static
  greenery and lights, while `prefers-reduced-motion` stops every light and
  spark animation.
- Tablet/mobile are separate simplifications rather than scaled desktop art.
  The header reduces to two small corner sprays and two lights with no
  ornament; the footer keeps four sprays and two lights; the hat remains
  attached and proportionally scaled. Exact 320px emulation reported document
  width 320, hat right edge 319.6, no horizontal overflow, no blocked control,
  a clean open mobile menu, and zero animations under reduced motion.
- Two browser-guided passes were completed. The composition pass corrected an
  initially over-tall header drawing that crossed the brand, then lowered and
  flattened the foliage into the safe edge lane. The detailing pass removed a
  repeated-stamp rhythm, introduced the compound spray, softened white-header
  needle weight, strengthened light cores, moved the glass ornament outside
  the greeting lane, and reserved more footer clearance.
- Final review covered 1920px, 1366px, 768px, 500px, exact 320px, the fixed
  square and configurable icon, desktop submenu, mobile menu, full homepage,
  interior content page, footer, manual Holiday Theme preview, and reduced
  motion. Browser hit testing found no decoration-blocked controls and no
  horizontal overflow at any audited width.
- Updated renderer coverage verifies the new global compositions, reusable
  SVG/light markers, effects-disabled static result, retired edge/trail
  removal, unchanged navigation and footer links, fixed-square hat attachment,
  configured inner-icon authority, reduced-motion guards, no-theme output, and
  isolation from other Holiday Themes.
- Verification passed focused Holiday Theme/template tests, `make check`, the
  race-enabled `make test`, `make build`, the JavaScript syntax check, and
  `git diff --check`.

## New Year final art-direction polish — Warm Midnight Departure (completed)

- The pre-edit browser audit found ten remaining draft signals: the midnight
  arc read as a heavy road, the primary burst was too diagrammatic, the faint
  secondary burst looked accidental, the Santa hat was oversized, champagne
  light lacked presence, fine-line elements competed at one depth, the hero
  was right-heavy, stacked layouts left excess vertical space, narrow mobile
  exposed clipped decoration, and the spark hierarchy was too uniform.
- The **Midnight Departure** concept, real transport-card composition, normal
  OTK typography, greeting, header, card content, and CMS-owned visual settings
  were preserved. The pass refined the existing idea rather than replacing it
  or adding Christmas objects.
- The transit arc is now a slimmer midnight ribbon with one champagne edge and
  four quiet ticks. Its parallel inner line was removed, its curve and gradient
  were rebalanced, and its mobile stroke is independently reduced. The result
  frames the card and fixed square without reading as a literal road.
- The synthetic eight-way burst was rebuilt as one smaller asymmetric point of
  warm light with a bright shaped core, a tightly bounded soft halo, unequal
  rays, and cool secondary linework. Dark diamond tips and the weak lower-left
  secondary burst were removed. Three small static stars and the bounded spark
  field remain subordinate to the card.
- The palette was consolidated through New-Year variables for midnight navy,
  icy blue, champagne, warm starlight, muted red, and warm fur. The hero now
  uses a barely visible cool-to-warm atmospheric transition; champagne appears
  as a reflection and small light core rather than a page tint or large glow.
  The red accent remains confined to the Santa hat.
- Spark illumination now uses smaller dust points, a low-opacity champagne
  falloff, varied star/flare sizes, and slow asynchronous opacity breathing of
  `0.7 -> 1 -> 0.82`. No snow, DOM animation loop, new particle category, or
  additional animated object was introduced.
- The mandatory Santa hat was redrawn and reduced at every breakpoint. Its
  curved fabric, fold, trim, pom-pom, outlines, warm-white material variables,
  rotation, and contact shadow were refined so it follows the tilted square
  and leaves the administrator-configurable inner icon unobscured. It remains
  nested after that icon inside the fixed `.bus-chip`, pointer-inert, and New
  Year only.
- Tablet spacing is tightened around the stacked card stage. Narrow mobile
  keeps the hat, slim ribbon, warm edge, and one static star while removing the
  burst and most sparks deliberately; it is not a scaled desktop scene. Exact
  320px browser emulation confirmed the card, fixed square, and hat stay within
  the document width with no horizontal overflow.
- The header remains free of decorative objects and menu labels; only its
  existing two-pixel edge remains. Desktop submenu and mobile-menu review
  confirmed clean stacking and no blocked controls. Interior pages retain only
  the palette, greeting, header edge, and quiet two-star footer trail.
- Two browser-guided refinement passes were completed: composition/proportion
  first, then spacing, color, lighting, shadow, scale, and responsive detail.
  Review covered 1920px, 1366px, 768px, 500px, exact 320px, an open dropdown,
  an open mobile menu, the hero, a content page, full-page/footer output, the
  manual Holiday Theme preview harness, and reduced motion.
- Draft-only New Year selectors and markup for the secondary burst, diamond
  endpoints, and parallel inner arc line were removed. Earlier retired trees,
  garlands, ornaments, snow, boughs, crystals, and obsolete JS remain absent;
  no other Holiday Theme implementation was changed.

## New Year clean-sheet redesign — Midnight Departure (foundation; superseded by final polish)

- The New Year visual layer that existed before this task was treated as
  discarded design work, not as a reference or starting composition. Its
  Nordic Nightfall evergreen crescent, champagne and ruby baubles, crystal
  watermarks, layered snowfall, warm lights, header horizon, footer bough, and
  associated responsive/motion rules were removed from emitted markup and
  active CSS. Earlier retired New Year garlands, trees, snowbanks, bokeh,
  berries, pinecones, glass panels, and frost-wire selectors remain absent.
- The new visual concept is **Midnight Departure**: the normal OTK homepage
  remains light and recognizable while the existing transport-card stage
  becomes a restrained New Year night scene. A cropped navy transit arc rises
  behind the real card, a fine champagne edge and clock-like ticks suggest the
  approach to midnight, two unequal vector bursts provide a clear New Year
  signal, and a sparse field of tiny winter sparks adds atmosphere without
  becoming snowfall.
- The composition deliberately uses four seasonal elements only: the midnight
  transit arc, line-built midnight bursts, bounded winter sparks, and the
  required Santa hat. Evergreen, garland, Christmas ornaments, a full tree,
  snowflakes, and snow animation were omitted because they did not improve this
  site-specific composition. There are no external assets, Unicode decorations,
  CSS trees, large glow circles, or repeated holiday objects.
- The transport arc was chosen because it belongs naturally beside the route
  rings and card without changing either. The primary champagne/ice burst sits
  in the open right plane, the quieter secondary burst balances the lower-left
  edge, and the card remains the dominant object. Most of the hero copy and CTA
  plane stays empty, so the seasonal layer frames rather than competes with
  public-service content.
- The Santa hat is a new internal SVG with curved muted-red fabric, a folded
  shaded tip, warm-white sculpted trim, a modest pom-pom, highlight, and soft
  shadow. It is structurally nested inside the fixed outer `.bus-chip` square
  after the configured icon node. New Year only changes that square's overflow;
  it does not replace the icon, resize the square, alter the 58% inner-icon
  bounds, or modify administrator-owned card backgrounds, images, labels,
  visibility, text, or colors. The hat is pointer-inert and remains attached to
  the upper-right corner at every breakpoint.
- The retained persistence key `snow_density` remains backward compatible, but
  the administrator control is now accurately presented as “Количество зимних
  искр.” It determines a bounded 4–24 server-rendered spark set; no snowfall,
  runtime DOM creation, timer, canvas, or JavaScript animation loop remains.
  Only the uncommon star/flare spark variants receive optional slow,
  asynchronous opacity breathing, limiting the default motion to four elements
  and the configured maximum to eight.
- The desktop header remains the normal 30px information strip plus 78px
  navigation row. Its only seasonal treatment is a two-pixel edge that occupies
  the lower-right border, outside labels and hit areas. Header controls remain
  at layer 3, submenus at layer 5, and the mobile navigation uses the same
  absolute white overlay and layer 6 as the unthemed site. Browser comparison
  confirmed identical themed and unthemed navigation bounds and no blocked
  controls.
- Interior pages receive only the validated winter palette, greeting, hairline
  header edge, and a small two-star transit trail at the top-right of the
  footer. The footer containers remain above it. They do not render the hero
  arc, bursts, sparks, or hat.
- Tablet and mobile use a separate simplification: visible sparks are capped at
  twelve, nine, and five across the stacking and narrow breakpoints; arc ticks
  are progressively removed; the secondary burst is removed at narrow mobile;
  the primary burst and transit arc remain; and the hat has breakpoint-specific
  offsets and size. At an emulated exact 320 CSS
  pixels the document width equals the viewport, the square retains its fixed
  transformed bounds, the hat remains inside the viewport, and no control is
  blocked.
- `prefers-reduced-motion` freezes all sparks while keeping the complete static
  arc, bursts, stars, trail, and hat. Forced-colors continues to hide decorative
  layers through the shared safeguard. Every decorative root is `aria-hidden`,
  carries `data-holiday-decoration`, and inherits the shared
  `pointer-events: none` rule.
- Regression coverage now verifies New Year resolution, homepage-only hat
  activation, structural attachment to the fixed square, configured inner-icon
  and full card-setting authority, exact navigation-markup preservation,
  pointer/motion guards, bounded spark kinds and density, static
  effects-disabled output, complete removal of obsolete visual markers,
  no-theme output, interior-page restraint, and isolation from every other
  Holiday Theme.
- Verification passed the focused Holiday Theme renderer/handler suite and
  browser review at 1920px, 1366px, 768px, 500px, and exact 320px. Review also
  covered an open desktop submenu, open mobile menu, interior content page,
  footer, configured maximum spark density, and reduced motion. The browser
  reported no horizontal overflow or holiday-blocked controls and zero running
  animations under reduced motion. Full repository checks are recorded below.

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

- Current Warm Midnight Departure polish pass: focused New Year/Holiday/card
  renderer tests, `make check`, `make build`,
  `node --check internal/delivery/web/static/js/app.js`, and
  `git diff --check` — passed.
- Current two-pass headless-Chrome review covered 1920, 1366, 768, 500, and an
  exact emulated 320 CSS pixels; the open desktop submenu; open mobile menu;
  transport-card stage; interior page; full homepage/footer; the manual theme
  preview; and reduced motion. Final exact-320 metrics reported document width
  320, no horizontal overflow, no blocked visible controls, and zero running
  animations under reduced motion.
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
