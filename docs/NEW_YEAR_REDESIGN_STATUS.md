> Historical record. Superseded visually by the September 17, 2026 screenshot request and [its implementation report](NEW_YEAR_SCREENSHOT_REBUILD.md).

# New Year Redesign Status

## Current phase

Final header / page-continuity refinement (user-authorized follow-up)

## Phase status

IN PROGRESS

| Phase | State |
| --- | --- |
| Phase 1 — Visual architecture / design brief | COMPLETE |
| Phase 2 — Clean old New Year visual layer | COMPLETE |
| Phase 3 — Santa hat | COMPLETE |
| Phase 4 — Homepage composition | COMPLETE |
| Phase 5 — Evergreen / tree artwork | COMPLETE |
| Phase 6 — Ornaments / static details | COMPLETE |
| Phase 7 — Header / footer garlands | COMPLETE |
| Phase 8 — Snow / lights / motion | COMPLETE |
| Phase 9 — Responsive / interior pages / preview | COMPLETE |
| Phase 10 — Final visual acceptance | COMPLETE |

Allowed states: NOT STARTED, IN PROGRESS, BLOCKED, COMPLETE.

## Goal

Current homepage follow-up COMPLETE: a two-parcel still life, three steady
connecting micro-lights and one subtle cropped winter crystal complete the
accepted bough/hat scene. All three requested passes and final checks complete.
Historical phase records below are retained; this follow-up changes homepage
composition only and preserves the locked artwork, header/footer and CMS output.

Follow the phase-gated New Year rebuild while preserving administrator
configuration, shared Holiday Theme infrastructure, and every other theme.
The authoritative visual specification is
[NEW_YEAR_REDESIGN_DESIGN.md](NEW_YEAR_REDESIGN_DESIGN.md).
Phase 3 is COMPLETE: the square visibly wears the separate Santa hat overlay.
Phase 4 is COMPLETE: scoped tokens, quiet field, empty bounded layers and
responsive anchors establish the homepage composition. Phase 5 is COMPLETE:
original layered evergreen and a mobile terminal-bough asset are integrated.
Phase 6 is COMPLETE: two internal SVG baubles finish the low evergreen group.
The existing composition, hat and foliage are preserved. Phase 7 is COMPLETE:
separate static header/footer artwork is integrated. Phase 8 is COMPLETE:
bounded snow, hero micro-lights, reduced motion and the scoped performance
review are implemented. Phase 9 is COMPLETE: responsive integration, quiet
interiors and faithful production-rendered preview are verified. Phase 10 is
COMPLETE: two fresh visual passes, scoped cleanup audit and final checks are recorded
in [NEW_YEAR_REDESIGN_ACCEPTANCE.md](NEW_YEAR_REDESIGN_ACCEPTANCE.md).

## Final refinement checkpoints — 2026-09-16

- Recovery COMPLETE: clean worktree/index at `4779e81`; required documents,
  production implementation, history and diffs reviewed. User explicitly unlocks
  header recomposition and restrained supporting details, preserving accepted art.
- Before-code review COMPLETE: fresh production renderer at 1920/1440/1366/
  1180/980/768/520/390/320; interior 1920/1366/768/320; real desktop dropdown,
  mobile menu, full pages/footer. Evidence: `/tmp/ny-refine-refine-before-*`,
  `/tmp/ny10-edge-refine-before-*`, `/tmp/ny-edge-refine-before-audit.json`.
- Critique: thin near-horizontal header spine and wispy hanging ends read as an
  isolated branch; its sparse attachment does not establish a corner. Hero's
  hat/card/bough/gifts/crystal already work. Seasonal continuity disappears
  between hero and footer, but empty fixture content is not space to fill.
- PASS 1 COMPLETE: purpose-built three-shoot corner and independent compact
  version; one pale frost accent beside the news transition, confined to gutters.
  Compact fit is derived from the 1240px container, with clearance for scrollbars;
  mobile/narrow desktop stay clean. No layout height or navigation changes.
- Do not redo: hero template/artwork/CSS, hat, card, gifts, snow, ornaments,
  palette, footer assets, administrator configuration and other themes.
- PASS 1 review: 1920/1560/1440/1366/390 actual renders pass safe geometry,
  clearance and menus. Rejected the rough block-in's sawtooth edges.
- PASS 2 COMPLETE: preserved the three gestures, replaced hard edges with
  individually curved needle lobes, deeper overlaps and selected fine highlights.
  Native renders show stronger corner attachment. Frost remains one quiet accent.
- Final polish: narrowed the leaf-like first details into curved needles, broke
  the repeated spacing, strengthened the root overlap and added one tiny satin
  ivory ornament inside the wide corner (about 13px high at full display size).
  Compact version retains one steady lamp and no ornament. No new animation.
- PASS 3 IN PROGRESS: 21-width browser matrix compares native content geometry
  to the baseline CSS; verifies pointer/keyboard menus, gutters and reduced motion.
- Next exact step: finish the width matrix, populated interior/configuration/
  accessibility checks, required project checks, and final scope documentation.

## Homepage composition checkpoints — 2026-09-16

- Recovery: clean worktree/index at `32e93c9`; all New Year and Holiday Theme
  documents, unstaged/staged diffs and recent commits inspected. Prior work complete.
- Before-code critique: actual Chrome production-template renders at 1920/1366
  and mobile 390 show oversized cool negative space above/right of the card and
  an unsupported lower center between foliage and balance. Typography already
  anchors the left column. Hat upper-right and foliage lower-left form a strong
  diagonal but two isolated endpoints; the small baubles cannot ground the scene.
- Selected only three supporting ideas: two dimensional navy/ivory gifts at the
  foliage's lower-right edge (weight/third triangle point); delicate static warm
  light strand (connection/shared illumination); one faint cropped snow crystal
  behind the upper-right stage (cool depth). Retain existing snow/bauble counts.
- User instruction supersedes historical prohibitions on gifts/background geometry
  and the old homepage composition lock. Hat/evergreen ARTWORK and attachment,
  mobile bough correction, header/footer and all administrator output remain locked.
- PASS 1 COMPLETE: actual 1920/1366/768/390 renders reviewed. Two rough gifts
  at stage x=145–315, bottom=0 ground the lower middle without reaching balance;
  strand joins the bough to them. Faint 260px crystal occupies upper-right negative
  space, cropped at the outer edge. Mobile retains one 44px gift beside the bough.
  The original hat/foliage diagonal now has a third point; copy remains untouched.
  Evidence: `/tmp/ny-home-pass1-*.png`, `/tmp/ny-edge-home-pass1-header-*.png`.
- Remaining after PASS 1: gifts are deliberately rough flat block-ins; strand
  needs shaped bulbs, crystal needs faceted detail/softer contrast. No extra
  objects needed. PASS 2 IN PROGRESS: polish those three existing additions.
- PASS 2 COMPLETE: polished both internal gift SVGs with perspective lids,
  matte face gradients/paper fibers, asymmetric open satin bows, folded tails
  and local contact shadows. Navy/champagne and ivory/evergreen echo existing
  pigments without competing red. Four static capsule lamps share a delicate
  wire; faceted low-opacity crystal replaces the rough line silhouette.
  Inspected native 1920/1366, 768, 521 and 390 renders. No extra objects needed.
  Evidence: `/tmp/ny-home-pass2-*.png`, `/tmp/ny-edge-home-pass2-header-*.png`.
- PASS 3 browser finding: at the narrow two-column 981px layout the balance
  chip concealed the second gift. Added a ≤1180 reserve-aware gift position and
  reduced parcel sizes; the 980px stacked layout restores its own proportions.
  No functional content or locked asset moved. Recheck these boundaries next.
- Remaining after PASS 2: soften crystal one more step, reduce the tablet tall
  parcel slightly so its bow clears the card, verify narrow boundaries and
  configuration/static states. PASS 3 IN PROGRESS: integration and scope audit.
- Planned files: composition template/CSS, two gift SVGs, winter crystal SVG,
  stylesheet version and existing renderer expectations, this status.
- Next exact step: tune final contrast/clearance, run browser matrix and required checks.

## Homepage restart recovery — 2026-09-16

- Re-read AGENTS, plan, status and design; inspected full scoped diff, empty
  staged diff, all eight expected paths and history. HEAD remains `32e93c9`.
  No unrelated edits or lost SVG work found. Preserve all current artwork.
- COMPLETE: pre-edit critique, PASS 1 composition and PASS 2 artwork. PASS 3
  already softened crystal to .14, reduced the tablet parcel and removed the
  unnecessary fourth trailing lamp/wire (three new steady lamps remain).
- PARTIAL: PASS 3 integration. `/tmp/ny10-results-home-pass3.json` confirms
  pointer safety, unchanged functional geometry and no overflow at 14 widths;
  however its new gift-gap measurement reveals -18.8px at 1181, just above the
  smaller-gift breakpoint. The 981 correction passes with 16px clearance.
- Interrupted: browser custom-card/interior/static sequence after the completed
  `/tmp/ny10-results-home-accepted.json`; no completed custom/static evidence.
  `make check` and `make build` logs pass; race log is incomplete, so no race
  success is assumed. Local preview/browser processes need restarting.
- NOT STARTED: final commit. No following phase is authorized or started.
- Exact next step: make the base desktop gift position reserve balance clearance
  too (retain successful positions at wider screens), rebuild local preview,
  inspect 1181/1180/981 and desktop/mobile, finish custom/static checks and race.

## Homepage recovery continuation — 2026-09-16

- Corrected only base desktop gift position to reserve balance-chip clearance.
  Actual 1181 render inspected: both gifts visible, 16px gap; wide-screen
  composition retained. The SVG artwork and locked elements were not recreated.
- `make check`, `make build`, `make test` (race) and `git diff --check` PASS
  after recovery; completion confirmed from process exit and durable logs.
- Repeating the final browser matrix in isolation before custom/static checks;
  an overlapping browser-driver attempt was cancelled, its evidence not accepted.
- Next exact step: wait for the isolated matrix completion, inspect/record it,
  then run custom-card/interior/static browser checks sequentially and commit.

## Homepage PASS 3 completion — 2026-09-16

- PASS 3 COMPLETE: fresh isolated Chrome matrix at 1920/1366/1280/1181/1180/
  1179/981/980/768/761/760/521/520/390/320 passes unchanged functional geometry,
  asset loading, pointer safety, real menus, overflow and reduced motion (zero
  running animations). Both narrow two-column boundaries now have ≥16px gift
  clearance; minimum over the matrix is 14px on mobile. All three passes recorded.
- Integration retained .14 crystal opacity, 68px tablet tall parcel, one 44px
  mobile parcel and accepted connected bough. Removed the unnecessary fourth
  trailing lamp/wire; three new static lamps remain in the lower arrangement.
- Final visual assessment: coherent bough/gift/hat triangle; warm paper/fabric
  and light balance the cool background. Content/card lead, negative space stays
  around copy, mobile is deliberately simplified. No further object is needed.
- Evidence: `/tmp/ny10-results-home-recovered.json` and matching stage/menu PNGs.
- Next exact step: custom-card/interior/static smoke, final status/scope, commit.

## Second restart recovery — 2026-09-16

- Recovered the same eight scoped files at HEAD `32e93c9`; staged diff empty.
  Re-read required instructions/design and inspected diff/history. No code or
  artwork changes needed: all three passes and the 1181/981 corrections complete.
- Verified durable 15-width isolated browser results and complete check/build/
  race logs. Existing custom/interior JSON predates the isolated matrix and may
  belong to the cancelled overlap attempt; re-run only these remaining cases.
- The attempted remaining browser command was rejected by automatic approval
  review because of a usage limit. It did not modify code. User explicitly
  resumed the current phase and requested its checks/commit again.
- PARTIAL: final custom-card/interior/static acceptance. NOT STARTED: commit.
  Next exact step: restart local preview/Chrome, run these remaining cases
  sequentially, record final evidence/scope, then commit and STOP.

## Final acceptance continuation — 2026-09-16

- Custom-card smoke COMPLETE at 1920/1181/981/390/320: image and custom icon
  load, configured green/ivory colors and hidden title are preserved; functional
  geometry unchanged, gifts clear balance, no overflow/blocked sampled controls,
  reduced motion zero. `/tmp/ny10-results-home-custom-final.json`.
- Scope recheck COMPLETE: 13 locked artwork/attachment/header/footer/shared paths
  byte-identical to `32e93c9`; all 15 recovered viewport checks still pass.
- Next exact step: finish interior and effects-off/no-JS/forced-colors smoke,
  update final status, commit the eight scoped paths and STOP.

## Homepage final checkpoint — 2026-09-16

- COMPLETE: all three art-direction passes, recovered responsive corrections,
  custom-card acceptance, static/interior smoke and final scope audit.
- Interior content at 1920/390 has no homepage objects or animations, unchanged
  functional geometry, loaded edge artwork, no overflow or blocked controls.
- Effects-off, no-JS and forced-colors at 1920/320 PASS: complete static scene
  where appropriate, mobile reduction preserved, decoration hidden in forced
  colors, zero motion and overflow. Actual static desktop/mobile renders inspected.
- Final evidence: `/tmp/ny10-results-home-recovered.json` (15 widths),
  `/tmp/ny10-results-home-custom-final.json` (5 configured-card widths),
  `/tmp/ny10-results-home-interior-final.json`, `/tmp/ny-home-final-static.json`,
  matching PNGs, `/tmp/ny-home-scope.json`; review drivers remain under `/tmp`.
- Tests PASS: `make check`, `make build`, `make test` (race), JS syntax check and
  `git diff --check`. No production source changed after these test runs.
- Scope: 13 locked paths byte-identical to `32e93c9`; no administrator/service/
  persistence/shared CSS/JS/other-theme changes. Three new embedded SVGs total
  8,484 source bytes, static/self-contained with no raster, filters or script.
- Limits: Chrome fixtures/mobile emulation, no live CMS/database writes; physical
  Safari/mobile hardware not exercised. Temporary evidence is not a dependency.
- Next exact step: commit `feat: complete new year homepage composition`, STOP.
  Next implementation phase NOT STARTED; none authorized.

## Header/footer rebuild checkpoints — 2026-09-16

- Recovery: clean worktree and index at `c48c656`; all redesign and Holiday
  Theme documents read, unstaged/staged diffs and recent history inspected.
- Root cause, before edits: actual production-template Chrome screenshots at
  1920/1366/768/390 show flat foliage drawn into shallow canvases. Header
  renders at native 144×14; footer at native 160×28 / 112×22. SVG viewBoxes
  match intrinsic dimensions, default `xMidYMid meet` applies, and there are
  no nonuniform transforms or reused homepage assets. Dense shallow path
  geometry produces the perceived flattening; CSS cannot repair that drawing.
  The 390 footer box is 88×18 for a 112×22 SVG: a small box-ratio mismatch,
  with SVG meet letterboxing, not the principal visual defect. Object-fit is
  default fill, object-position centered; wrapper clipping does not cause the
  desktop defect. Header is deliberately absent below 1560, not squeezed.
- Evidence: `/tmp/ny-edge-before.json` and matching header/footer PNGs.
- PASS 1 COMPLETE: removed fixed wrapper/image heights, retained width-driven
  intrinsic images, added explicit SVG meet and contain. Chrome at all four
  widths confirms native ratios; 390 footer is now 88×17.28 instead of 88×18.
  The flat drawing remains visibly flat, confirming geometry as the root cause.
  Evidence: `/tmp/ny-edge-pass1.json` and matching PNGs.
- PASS 2 COMPLETE: new 240×96 header drawing with independently curved,
  overlapping needle fans and two static capsule lamps. Render width capped at
  192 (height 76.8), below the utility bar at y=30 and fully inside the outer
  gutter. First draft exposed the central stem and lost upper needles behind
  the opaque utility bar; both corrected before completion. Actual Enter-open
  dropdown inspected, central navigation/account/logo remain clear.
  Evidence: `/tmp/ny-edge-header-detail.png`, `/tmp/ny10-edge-pass2-dropdown.png`.
- Continuation recovery: inspected worktree diff, staged diff (empty), and this
  status after the user resumed. Six scoped modified files; no lost/unrelated
  changes. Preserve the completed passes and the integrated footer draft.
- PASS 3 COMPLETE: independent 240×88 outer-left footer and 144×48 compact
  fan integrated. Compact stem-covering foliage strengthened after actual-size
  review. The fuller corner appears at ≥1800 only, outside footer columns;
  laptop/tablet use 144×48, mobile 120×40. No mirrored header or homepage paths.
  Scrolled 1920/1366/768/390 renders inspected: measured clearance 84.5px
  horizontal wide / 16px vertical laptop/tablet / 24px mobile. Intrinsic ratios,
  pointer-inert descendants, loaded assets and native content geometry pass.
  Real Enter/Escape dropdowns and pointer mobile menus pass; no blocked controls
  or overflow, zero running animations under reduced motion.
  Evidence: `/tmp/ny-edge-pass3-final-audit.json`, `/tmp/ny10-edge-pass3-final-*`.
- PASS 4 COMPLETE: boundary matrix, interior/custom-card/static checks and
  final scope audit pass. Asset URLs versioned at v2;
  dedicated stylesheet cache version advanced to v3, existing tests updated.
- PASS 4 checkpoint: 1801/1800/1799, 1561/1560/1559, 981/980, 760,
  521/520 and exact 320 all pass image-ratio, content-clearance, loaded-asset,
  unchanged functional-geometry, overflow and navigation checks. Minimum header
  clearance 16px; wide footer 24.5px at its threshold. Reduced motion reports
  zero animations. Required `make check`, `make build`, JS syntax and
  `git diff --check` pass. Interior/configured/static smoke also passes.
  Evidence: `/tmp/ny-edge-pass4-boundaries-audit.json` and matching PNGs.
- Final continuation recovery: eight expected modified files, empty staged diff;
  completed artwork and prior test results preserved. Recovered static audit
  from disk; race-test completion output was lost with the tool session, so
  reran that check with a durable temporary log rather than assuming success.
- Static verification COMPLETE at 1920/390: content interior (no home objects),
  custom card/icon/background/colors/hidden title, effects-off, no-JS and forced
  colors pass. All assets load; no overflow or running animations under reduced
  motion. Forced colors hides decoration. SVG geometry bounds fit their native
  viewBoxes with no clipped needles. `/tmp/ny-edge-static-audit.json` records it.
- Scope audit COMPLETE: accepted homepage template, evergreen, Santa hat,
  composition CSS/template, transport-card template, shared partials/CSS/JS
  byte-identical to `c48c656`. Only eight scoped files changed. Each SVG is
  self-contained, with 73/68/48 bounded elements; no raster, cloned symbols,
  filters, motion, external references or runtime drawing. No service, database,
  administrator settings or other-theme implementation changed.
- User scope supersedes the old header/footer envelopes and their prior visual
  acceptance only. ALL accepted homepage art, hat, composition and configurable
  card output are LOCKED, including the accepted mobile correction.

## Completed

- Homepage composition follow-up: three visual passes COMPLETE; compact navy/
  ivory gift group, three static connecting lamps, .14-opacity winter geometry.
  Desktop group respects balance clearance; mobile keeps only one 44px parcel.
  Accepted hat/evergreen art and all configuration output remain unchanged.

- Mobile evergreen correction COMPLETE, 2026-09-16: removed only the ≤520
  picture-source switch so mobile uses the same approved connected bough.
  The existing breakpoint now caps width at 112px and derives height from
  `aspect-ratio: 180 / 100`; existing stage/balance clearance may reduce width
  further (96px at 320). Bottom remains 20px. No SVG, viewBox, path, color,
  rotation, hat attachment, desktop rule, ornament or snow implementation changed.
- PASS 1: 390×844 Chrome mobile emulation shows a horizontal connected branch
  emerging beneath the card's lower-left edge, with complete exposed terminal
  sprays. Content and balance stay clear; the hat remains attached. No overflow.
- PASS 2: 375/414/430×844 show the same deliberate composition. The branch
  retains its original proportions; no important exposed cluster is clipped.
- PASS 3: 520/521 boundary and 760/768/980 tablet, 1366/1920 desktop inspected.
  All geometry outside mobile foliage is unchanged; above 520 the foliage
  geometry/source and artwork match the baseline. Stage images at 521/760/980/
  1920 are pixel-identical; 768/1366 differ only at a 2px atmospheric particle
  outside the foliage. Hat-region pixels match at every comparison width.
- Additional 320/375/390/414/430 configured-card/icon and reduced-motion views
  pass: no horizontal overflow, zero running animations, pointer-inert foliage.
  SVG assets and the hat stylesheet remain byte-identical to `0277d17`.


- Mobile recovery: clean worktree/index at `0277d17`; accepted phases 1–10
  preserved. Actual Chrome stage captures at 375/390/414/430/520/521/760/768/
  980/1366/1920 show that ≤520 selects the separate four-spray tip, detached
  below the card in a 72×40 slot. This is perceived cropping/poor composition,
  not nonuniform scaling or page-edge clipping. The tip viewBox is
  `2 32 104 57.8`, default `xMidYMid meet`; the full bough is `0 0 180 100`.
  Images use contain/left-bottom; no foliage/ancestor transform is applied.
  The absolute slot belongs to the stage-filling composition; stage overflow
  is visible, slot overflow hidden, hero overflow hidden beyond the artwork.


- Recovery verification COMPLETE, 2026-09-16: rebuilt the production-template
  preview; repeated required home/menu/footer/interior/configured-preview views,
  frozen detail and reduced-motion passes. No visual acceptance defect remains.
  Corrected the proposed removal of live snow durations before final checks.

- Phase 10 final COMPLETE: post-cleanup 1920/1366/768/390/320 home/menu/footer
  and reduced-motion checks pass; effects-off/no-JS/forced-color smoke passes
  seasonal-art checks at 1920/320. All required checks and race tests pass.
  Full findings and limits: [final acceptance](NEW_YEAR_REDESIGN_ACCEPTANCE.md).

- Phase 10 PASS 2 COMPLETE: frozen stage screenshots and enlarged foliage/hat
  details reviewed alongside native-scale views. Retained spacing and scale,
  muted cranberry/evergreen saturation, soft cuff contact, satin highlights,
  and local 7px/.14-alpha bulb glow. No concrete visual defect required a
  design adjustment. Mobile terminal foliage remains a complete silhouette.
- Phase 10 cleanup audit: replaced a stale pre-motion comment. Recovery found
  that the proposed duration removals affect particles 2 and 6, so both live
  declarations are retained. No asset, selector, custom property, keyframe or
  responsive rule is orphaned.
  Shared Holiday Theme infrastructure and other themes remain untouched.

- Phase 10 PASS 1 COMPLETE: fresh Chrome at 1920/1366/768/390/320,
  real Enter/Escape dropdowns and mobile menu, scrolled footer, stage and
  configured image/icon preview. Hat cuff contacts the rim with icon clear;
  dense asymmetric foliage and satin ornaments remain subordinate to the card.
  No major acceptance defect, overflow or blocked sampled controls found.
  Content interiors at 1920/1366/768/320 retain quiet edges and zero motion.
  Reduced motion reports zero running animations at all five home widths.
  Exact-320 geometry differs only when disabling the accepted narrow-body fix.

- Phase 10 recovery: clean worktree/index at `7c28190`; history agrees with
  Phase 9 completion. User authorized final acceptance and the final commit.
  Recovered the accepted Winter Atelier brief, implementation and review harness.

- Phase 9 final group COMPLETE: 15-width breakpoint matrix at 1920/1366/
  1181/1180/1179/981/980/979/761/760/759/521/520/519/320 with the original
  multiline greeting passes strict clientWidth overflow, footer hit checks,
  Enter/Escape dropdown and mobile-menu checks. Effects-off/no-greeting/solid
  custom-card variants pass at 1920/768/320. After native menu transitions
  settle, reduced motion has zero running animations at 1920/760/320 and
  retains the complete static composition. No accepted artwork was altered.
- Phase 9 final checks pass: `make check` (format/vet/tests), `make test`
  (race), `make build`, JS syntax and `git diff --check`. Direct installed Go
  binaries were used with a temporary build cache to avoid snap confinement.
  Browser/server checks used local sandbox escalation; no database writes.

- Phase 9 preview/CMS group: corrected preview uses production New Year
  defaults, embedded assets/hooks and the actual generated theme/card CSS.
  At 1920/1366/768/390/320, custom icon and background image load, computed
  card/brand colors match #35594C/#FFF9ED, custom label remains and title is
  omitted. Hat remains separate and clear of the configured icon. No overflow
  or blocked sampled controls. Enter opens dropdowns and Escape closes them.
  Admin copy now explains that Open site reflects saved active settings.

- Phase 9 preview/CMS inspection found missing generated card-color CSS in the
  development harness. Shared the existing production palette/card CSS
  generators and connected the card fixture stylesheet; saved CMS settings
  and production generation behavior remain unchanged. Recheck next.

- Phase 9 interiors: all six actual templates (News, Cards, Tariffs, FAQ,
  Contacts, Pages/content) reviewed at 1920/1366/768/320 with populated fixture
  content. All 24 cases have zero homepage objects/animations, quiet footer,
  no horizontal overflow and no blocked sampled controls/footer links.
  Renderer regression also rejects stale homepage flags on each interior.

- Phase 9 narrow-mobile group: 520/390/exact 320 rechecked after the scoped
  body-minimum fix. scrollWidth equals clientWidth, including 305px content
  width inside the 320px classic-scrollbar window. Hat is visible, icon clear,
  terminal foliage is 72×40, no baubles/snow, one steady bulb. Real mobile menu
  and keyboard submenu work; footer clearance 34px, no blocked sampled links.
  The 320px content reflow is intentional; other sampled UI bounds stay native.

- Phase 9 mobile inspection found a baseline 320px body minimum overflowing
  the 305px content viewport with classic scrollbars. Added a New-Year-only
  minimum-width reset; no clipping/overflow hiding. Tightened browser checks
  to compare scrollWidth with clientWidth. Mobile recheck is next.

- Phase 9 tablet group: 980/768/760 retain copy-first layout, 140×80 then
  105×65 bough, one bauble, 6/4 snow and 2/1 bulbs. Real mobile menu and
  keyboard dropdown open; desktop keyboard dropdown also verified with focus
  emulation. No overflow or blocked sampled controls; footer gap 30px.
  Reduced motion has zero animations and a visible hat at every sampled width.

- Phase 9 desktop/laptop group: inspected 1920/1366 homepage and footer. Hat
  remains attached, fallback icon clear, two baubles and three bulbs bounded;
  no horizontal overflow or blocked sampled content/footer controls. Functional
  bounds match with seasonal CSS removed; footer content clearance is 24px.
  Reduced motion retains the hat and reports zero running animations.

- Phase 9 recovery: clean worktree/index at `42a023a`; history and Phase 8
  completion agree. Accepted Winter Atelier artwork will be preserved.

- Phase 8 snow COMPLETE: the homepage atmosphere now emits a server-bounded
  particle slice only when effects are enabled. Low intensity caps at six and
  medium at twelve regardless of a larger saved density; the configured value
  remains the upper bound. The 12-slot depth plan contains eight far, three mid
  and one near particle, with slow staggered transform/opacity travel.
- Snow remains inside the clipped `.hero-visual` atmosphere below the card.
  Existing 980/760/520 breakpoints cap visible particles at 6/4/0; exact small
  mobile therefore retains the complete accepted static art without moving snow.
  No JavaScript, timer, canvas or runtime DOM creation was added.
- Phase 8 lights COMPLETE: three 2×4px ivory/champagne physical bulbs attach to
  the accepted hero foliage using muted metal sockets and short attachments.
  Only two bulbs breathe between 0.82 and 1 opacity over unequal 12.4/13.7s
  cycles with negative delays; the third and every header/footer lamp are static.
- Responsive light count is 3/2/1 at desktop/tablet/narrow widths. The sole
  narrow light is explicitly steady. Effects-off and `light_twinkle=false`
  retain all applicable bulbs without animation; no accepted SVG was edited.
- Phase 8 reduced motion COMPLETE: the theme-scoped media query removes the
  moving snow field and cancels every hero-bulb animation while preserving its
  steady opacity and all accepted hat, foliage, ornament and garland artwork.
  Placement transforms are not reset. Forced-colors behavior remains unchanged.
- Focused renderer/CSS tests pass for effects-off, twinkle-off, low/medium caps,
  depth balance, responsive selectors and explicit reduced-motion guards.
  Chrome at 1440 and 760 reports zero running animations with reduced motion,
  no overflow and no blocked visible controls; the reduced screenshot retains
  the complete static composition.
- Phase 8 performance review COMPLETE: maximum emitted motion cost is 12 snow
  nodes plus two breathing bulbs (the third bulb is static). One snow wrapper
  and three bulb nodes add 16 bounded homepage-only elements at the maximum;
  decoration-root count remains four. All new nodes are absolute and therefore
  cause no layout shift; the snow paint is stage-clipped and paint-contained.
- Keyframes animate only transform/opacity. No `will-change` reservation,
  animated shadow/filter, JavaScript change, runtime creation, timer, canvas,
  new asset or network request was added. Existing SVG source budget is
  unchanged. Normal Chrome metrics are 14/4/0 holiday animations at 1440/760/
  520, with zero under reduced motion.
- Phase 7 PASS 4 COMPLETE: refined header into an unequal sweeping silhouette
  with separate overlapping shoots; footer retains a distinct left-growing fan.
  Shared evergreen depth/tip pigments and miniature ivory/champagne hardware
  relate the three assets without mirroring or cloning a composition. No wire,
  stamped symbols, baubles, global glow, filters or animation were added.
- Interior pages receive the brief's quieter 112×22 one-lamp footer, reduced to
  88×18 on small screens. Admin and standalone card previews emit neither new
  art nor its stylesheet. Effects-disabled public views retain static artwork.
- Final Chrome 21-width header/menu matrix and eight-width scrolled-footer
  matrix pass: unchanged functional geometry, no overflow or blocked sampled
  controls, 8px minimum header gutter clearance, 24/30/34px footer clearance,
  exact container-left alignment at all sampled widths. Actual dropdown and
  mobile menu screenshots, footer views and enlarged artwork were inspected.
- Reduced motion and no-JS preserve the static fragments; forced colors hides
  both roots. Interior and no-greeting interior screenshots retain readable
  breadcrumb/content areas and quiet footer; long greeting, cookie-visible and
  384px/2× device emulation pass. Zero running animations in static smoke cases.
- `make check`, `make test` (race), `make build`, JS syntax and `git diff --check`
  passed. Focused renderer tests cover activation/effects-off, disabled/other
  themes, admin/preview exclusion, interior restraint and preserved navigation,
  footer link targets and configured card/icon output.
- Scope audit: accepted homepage template, hat, foliage, ornaments, composition
  CSS, shared header/footer markup, shared CSS/JS, service/persistence and all
  other theme artwork remain byte-identical to recovery baseline `00f5126`.
  Temporary preview source removed; browser evidence remains only in `/tmp`.

- Phase 7 PASS 3 COMPLETE: separate left-growing footer bough (160×28),
  plus four-shoot compact SVG with one lamp (112×22, then 88×18). Two desktop
  lamps share header pigments and small metal/ivory hardware; no baubles.
  Actual scrolled footer inspected at 1920/1440/981/980/760/520/390/320.
  Native height/content bounds unchanged, content clearance 24/30/34px;
  loaded assets, pointer-inert descendants, no overflow or blocked links.
  Matched the 14px container gutter at ≤760px after measuring its breakpoint.
  Evidence: `/tmp/ny-phase7-footer-audit.json`, footer and isolated PNGs.

- Phase 7 PASS 2 COMPLETE: Chrome 21-width matrix from 1920 to exact 320,
  including 1560 gutter-fit threshold and all existing boundaries ±1. Actual
  pointer input opens desktop/mobile dropdowns; Enter opens and Escape closes.
  Control/menu/home/footer bounds match with new CSS disabled and art omitted.
  No overflow, no blocked header controls; minimum gutter clearance 8px.
  Desktop/mobile open-menu screenshots inspected. Evidence:
  `/tmp/ny-phase7-pass2-audit.json` and matching menu PNGs.

- Phase 7 PASS 1 COMPLETE: inspected actual Chrome header at 1920/1440/980/320.
  Rows are 109px desktop / 71px mobile; desktop container max is 1240px.
  Drew a separate 144×14 evergreen fragment with layered curved needle shoots
  and two static shaped lamps. Anchored below the header, right 8px; show only
  when the outer gutter is ≥160px (viewport ≥1560px). Header controls retain
  measured positions, decoration z=0, content row z=1, no header clipping.

- Phase 7 recovery: clean worktree/index at `00f5126`; unstaged/staged diffs
  empty, history agrees with Phase 6 COMPLETE. Read all required documents.
  User explicitly authorized header/footer only and four recorded passes.

- Phase 6 PASS 3 COMPLETE: raised the smaller champagne bauble 4 SVG units;
  hanging centers are offset and one object is partly screened by needles.
  Porcelain is 24px wide at the full envelope, champagne 16px. Above-left satin
  highlights, curved silhouettes, fine threads, ribbed caps and restrained
  lower shading remain legible without dark icon outlines.
- Final Chrome matrix at 1920/1440/1366/1181/1180/1179/981/980/979/768/761/
  760/759/521/520/519/390/320: correct 2/1/0 bauble counts, unchanged functional
  bounds, no added overflow or blocked visible controls, minimum balance gap
  40px. All SVGs pointer-inert, aria-hidden and non-focusable.
- Static smoke: desktop and mobile menus open; desktop reduced-motion/no-JS
  preserve the baubles, forced colors hides the art root, zero running
  animations under reduced motion. Greeting DOM variants and 2× device-scale
  mobile emulation pass. Existing desktop menu transitions remain native.
- PASS 3 retained the approved pigments and spacing after page/stage review;
  no extra motifs were needed. No hat, foliage, card, header/footer, service,
  persistence, CMS, JavaScript, shared CSS or other-theme changes.

- Phase 6 PASS 2 COMPLETE: reviewed corrected satin porcelain and champagne
  gradients, upper-left reflection, lower reflected edge and ribbed caps at
  desktop and compact sizes. No inherited icon outline remains.

- Phase 6 PASS 1 COMPLETE: Chrome at 1440/980/760/520 confirms bounded
  placement, unchanged functional geometry and no covered controls or overflow.
  Champagne is partly screened by needles; porcelain remains the larger detail.
- PASS 2 found inherited shared SVG icon outlines; neutralize stroke only on
  the two artwork roots, preserving their explicit fine attachment/highlights.

- Phase 6 recovery: clean worktree/index at `c0c7496`; prior commit and status
  agree. Read architecture, workflow, status and accepted design.

- Phase 5 PASS 3 COMPLETE: integrated the two-bough SVG below the card using
  the unchanged Phase 4 envelope and z-order. Rejected a hard-edged mobile crop;
  replaced it with a small asset containing complete terminal sprays, selected
  by `<picture>` at ≤520px. Native 72×40 foliage has no rectangular cut.
- Chrome matrix: 1920/1440/1366/1181/1180/1179/981/980/979/768/761/760/759/
  521/520/519/390/320. All functional bounds unchanged with composition CSS
  enabled/disabled, artwork loaded, no added overflow or blocked visible controls.
  Minimum balance clearance 40px. Inspected desktop/tablet/mobile stage captures.
- Smoke: actual desktop/mobile menus open; reduced motion and no-JS retain
  static foliage; forced colors hides it. Empty/long greeting DOM fixtures and
  384 CSS px at 2× device scale pass. No holiday animations; desktop menu uses
  existing UI transitions. Evidence: `/tmp/ny-phase5-final-audit.json`,
  `/tmp/ny-phase5-smoke.json`, matching stage/page PNGs and mobile-static PNG.
  Final full/mobile artwork also inspected on white:
  `/tmp/ny-phase5-accepted-isolated.png`.

- Phase 5 PASS 2 COMPLETE: added fine curved needle highlights over separately
  layered shadow, middle and front foliage. Inspected 5× and native sizes on
  white; dense masses remain legible with small gaps and no exposed skeleton.
  Evidence: `/tmp/ny-phase5-pass2-isolated.png`. SVG is 35,013 bytes at this pass.

- Phase 5 PASS 1 COMPLETE: rejected the first skeletal/feather-like draft,
  rebuilt dense overlapping needle masses and varied the shoot directions.
  Two connected unequal boughs now form a low asymmetric silhouette with small
  gaps and concealed stems. Inspected on white at 900/180/105/72px widths.
  Evidence: `/tmp/ny-phase5-pass1-final-isolated.png`.

- Phase 5 recovery: clean worktree/index at `1528660`; full/staged diffs empty.
  Read all required architecture, workflow, status and design documents.
  Approved strategy is two connected, unequal low boughs, never a tree.

- Phase 4 PASS 3 COMPLETE: Chrome breakpoint matrix 1179/981/980/979/768/761/
  760/759/521/520/519/390/320 has no horizontal overflow or changed UI bounds.
  Inspected 760 and exact-320 envelope screenshots. Group becomes 140×80 at
  (0,270), 105×65 at (0,236), then 72×40 at (0,225); smallest balance gap 40px.
  Copy-first order, native stage heights/gaps and square-local hat are retained.
  Evidence: `/tmp/ny-phase4-pass3-audit.json` and envelope PNGs.

- Phase 4 PASS 2 COMPLETE: inspected 1920/1440/1366/1181/1180 envelope overlays
  (browser-only debug paint, never shipped). Desktop group is x=0–180, y=250–350;
  at 1180 width becomes 160. Balance clearance is at least 116px in this sample.
  Card hides the upper-right part of the future group; left/bottom tips remain
  available. Copy, column gap, hat-to-group space and quick actions stay clear.
  All measured functional bounds match with composition CSS on/off; root has
  z-index:auto, opacity:1, transform:none, isolation:auto. No overflow.
  Evidence: `/tmp/ny-phase4-pass2-audit.json` and envelope PNGs.

- Phase 4 PASS 1 COMPLETE: inspected current 1440/1366 Chrome homepage renders.
  Quiet field removes the large background halo/ring; retained routes are subdued.
  Empty stage-local atmosphere (z=0) and 180×100 bough envelope at (0,250)
  (z=1) stay below existing card/square/balance layers 2/3/4.
  Evidence: `/tmp/ny-phase4-pass1.json` and matching page PNGs.
- Phase 4 focused renderer tests passed, including configured icon and neutral
  admin/interior/standalone preview boundaries; accepted hat files untouched.

- PASS 3 COMPLETE — inspected real homepage renders at 980/768/760/520/390/320
  and custom-image crops at 1920/1366/768/390/320. The cuff stays seated on the
  rounded corner at both square sizes, including the proportionally larger
  mobile corner radius. Hat dimensions derive entirely from the square; no
  guessed viewport offsets or extra mobile square/icon changes were needed.
- Browser comparison of production-rendered custom-icon themed/neutral fixtures
  at 1920/1366/1181/1180/1179/981/980/979/768/761/760/759/521/520/519/390/320
  found identical square and icon bounds/transforms/object-fit, preserved
  independent clipping, and no horizontal overflow. Five sampled cuff-to-rim
  contact points all contain opaque artwork; the entire protected central
  18–82% square area contains no hat pixels. Visual inspection confirms that
  the square is wearing the hat, including at normal 320px page scale.
- Reduced motion and no-JS retain the static hat; forced colors hides it.
  200% equivalent emulation (384 CSS px / 2× device scale for a 768px display)
  retains contact and no overflow. No running animation or hat-blocked control
  was found. Native browser-zoom UI was not exercised; setting CSS `zoom`
  alone is not an equivalent responsive-breakpoint test.
- Custom-image browser fixture used an internal icon as configured `IconURL`,
  plus a custom card brand and hidden title, through the real renderer; no
  database settings were changed. Renderer regressions also exercise uploaded
  `/uploads/custom-icon.png` URLs and fallback icons across public/effects-off,
  disabled/other theme, interior, admin, and standalone preview cases.
- PASS 3 evidence: `/tmp/ny-phase3-pass3.json`,
  `/tmp/ny-phase3-acceptance.json`, matching page/hat and custom-image PNGs.

- PASS 2 COMPLETE — inspected 1920 and 1366 full homepage renders and enlarged
  corner crops. Refined only the SVG contact wash to make the cuff's weight
  visible against the white square. The cuff bears continuously on the rounded
  upper-left rim; crown and pom lean into the stage. The square immediately
  reads as wearing the hat. No gap, meaningful icon overlap or geometry change.
  Desktop square remains 72×72, fallback 33.5938×33.5938, rotation +7 degrees.
  Evidence: `/tmp/ny-phase3-pass2.json` and matching page/hat PNGs.

- PASS 1 COMPLETE — original path-only SVG silhouette rendered in Chrome on
  the real homepage at 1366 and 320, inspected at normal size and 3× crops.
  Curved cranberry fabric, a left-folding crown, warm irregular fur cuff and
  asymmetric tufted pom remain legible at 64.8×51.1 and 49.5×39.05 CSS px.
  Subtle local gradients/fold highlights avoid heavy outlines. No primitive
  triangle/rectangle/circle, emoji, external artwork or raster generation.
  Square and fallback icon bounds exactly match the pre-edit browser baseline.
  Evidence: `/tmp/ny-phase3-pass1.json` and matching page/hat PNGs.

- Phase 3 recovery: clean worktree/index at `de46eed`; full and staged diffs
  empty, Phase 2 commit/status reconciled. Read all required architecture and
  redesign documents. Historical artwork is not a design reference.
- Restarted the stale development preview from recovered source before review.
  Chrome inspected actual square DOM and screenshots at 1920/1366/768/390/320.
  Confirmed 72px/55px square, constant 20px radius, +7-degree rotation, clipped
  icon container and unchanged central fallback. No horizontal overflow.
- Chosen integration: square-local hat image plus independently clipped inner
  icon layer only on New Year home; retain square/card/icon geometry.

- Recovered `AGENTS.md`, redesign plan/status, and Holiday Theme plan/status.
- Inspected git status, full unstaged/staged diffs, and recent commit history.
  Baseline `42ad315` had a clean worktree and index; workflow setup was committed.
- Inspected real SSR architecture, homepage, header/logo, configurable menus,
  desktop dropdowns, mobile menu, hero/card/square/inner-icon ownership, footer,
  interior template, responsive rules, and Holiday Theme preview workflow.
- Used Spring and Knowledge Day only as real-application integration references.
  Existing New Year visuals were not rendered or used as design inspiration.
- Inspected headless-Chrome neutral home renders at 1440/980/exact 320 CSS px,
  Spring at 1440/760, Knowledge Day at 1440/520, a desktop dropdown, the baseline
  mobile menu, desktop full-page footers, and the neutral interior template.
- Created `docs/NEW_YEAR_REDESIGN_DESIGN.md` with all 15 requested sections,
  measured integration boundaries, exact palette roles, composition/asset
  decisions, responsive budgets, accessibility, preview limits, and acceptance
  criteria for later phases.
- Completed Phase 1 without implementing or removing production visuals.
- Recovered Phase 2 from the clean `e5d7800` baseline: the worktree and index
  had no changes, Phase 1's design commit exists, and the status agrees with
  repository history.
- Re-read the accepted Winter Atelier specification and both Holiday Theme
  architecture/status documents. Historical New Year visuals are deletion
  inventory only and have no design authority.
- Completed the legacy dependency inventory. Active obsolete presentation is
  limited to `templates/holiday/new-year.gohtml`, `static/css/new-year.css`,
  its conditional layout link, the `NewYearHat` view flag and server/preview
  assignments, the hat branch in the shared transport-card template, and
  visual-only renderer assertions.
- Confirmed there is no New-Year-only JavaScript and no New Year image asset.
  The similarly named shared falling/ornament CSS primitives are used by other
  holidays and must remain untouched.
- Completed removal group 1: detached the New Year template from the frontend
  plugin without removing its body-class registry entry, removed the legacy
  hook template and conditional dedicated stylesheet link, and removed the old
  hat flag/assignments/SVG from the shared transport-card path. New Year still
  resolves through the public shell; the shared card and icon markup are clean.
- Completed removal group 2: deleted the unreferenced New-Year-only stylesheet,
  including legacy city/ornament/snow/hat/footer styling, window animation,
  theme-specific mobile navigation override, and abandoned responsive rules.
  Shared `app.css`, JavaScript, and every other theme remain unchanged.
- Completed removal group 3: replaced obsolete artwork-presence assertions with
  clean-canvas regressions. Tests now require New Year activation, generated
  palette CSS, greeting, stable body identity, and unchanged card/icon/nav while
  rejecting the deleted template, stylesheet, hat, city, ornament, and snow.
- Completed the final scope audit and verification. The diff contains only the
  Phase 2 status, obsolete New Year visual removals/detachment, and focused test
  updates; other Holiday Theme implementations are byte-for-byte unchanged.

## In progress

- None. Current phase implementation and required verification are complete; commit is next.

## Decisions

- Current homepage follow-up: smallest complementary set is gifts, connecting
  warm light and faint winter geometry; existing snow and ornaments are enough.
  Shared warm wash stays local/subtle. Three added lamps are static. Remove
  fourth trailing lamp and loose wire; no further motifs, new animation or JS.

- Current header/footer follow-up supersedes the original shallow envelopes:
  dedicated, naturally proportioned drawings; static capsule lights; header in
  the upper-right gutter below the utility bar, omitted below its fit threshold;
  fuller footer in the wide left gutter and separately composed compact footer
  in existing upper padding. No added layout space or shared navigation changes.

- This user-authorized follow-up supersedes only the earlier ≤520 terminal-tip
  composition. Preserve the approved full bough and hat; use a single existing
  mobile breakpoint and proportional sizing. Keep the old unreferenced tip
  asset intact to avoid unrelated asset cleanup. No further phase is authorized.


- Phase 10: both visual passes found no concrete defect warranting an artwork
  or layout adjustment. Preserve the accepted concept and fine-polish values;
  cleanup changes only a stale comment; live snow durations remain intact.

- Phase 9 preserves Winter Atelier exactly. Existing responsive composition
  already supplies separate terminal foliage and density reductions; the only
  production layout correction is a scoped body minimum-width reset for classic
  scrollbars. Do not replace artwork or hide overflow to conceal defects.
- Preview palette/effect defaults now come from the production service registry;
  existing saved/default palettes were not recolored. Public and review CSS
  generators are shared. Development fixtures do not read or write production
  CMS data; admin Open site remains the real saved-active-settings preview.

- Phase 7: use separate scoped CSS and hook file; original curved needle
  language, fixed illustration pigments, static shaped lamps. Gutter-fit
  threshold 1560px derives from actual 1240px container plus 160px each side.
  Desktop-only row stacking preserves the mobile menu containing block.

- Phase 6: only porcelain/champagne ornaments, rendered as internal SVG in the
  existing bough envelope. Two desktop, one below 980, none at ≤520. No new
  frost/snowflake motif; lights and snow stay in Phase 8. Preserve hat/foliage.

- Phase 5: original embedded bough SVG with a dedicated mobile tip; no raster,
  symbols, cloned branch stamps, external artwork or runtime generation.
  Keep both boughs inside the existing
  Phase 4 slot. Snow deposits, ornaments and lights remain deferred.

- Phase 4: preserve native content spacing and hierarchy. Only remove the large
  hero halo/ring and soften existing routes; palette aliases inherit saved values.
  No new palette defaults, card styles, artwork pigments, JS or motion.
- Composition root adds no stacking context. Background clips to stage; the
  midground clips only its own envelope. Foreground remains the accepted hat
  inside the square. No global foreground overlay or seasonal spacer.

- **Winter Atelier** is the single authoritative art direction: OTK blue and
  light winter surfaces, muted natural evergreen, porcelain/champagne objects,
  warm micro-lights, and one muted cranberry fabric hat.
- The hat physically rests on the square's upper-left rounded corner and leans
  left into the stage. Trim contact, icon protection, and square-local geometry
  are specified. The fixed square and configurable inner icon remain intact.
- Use one low branch composition behind/below the card, not a full or partial
  tree; two baubles maximum on desktop, reduced/removed on mobile.
- Keep hero copy/actions, card labels, balance, navigation, and other content
  clear. Restrict snow to the stage; use explicit small particle/light budgets.
- Header art is only a short lower outer-edge fragment above 1180px if the
  gutter is wide enough; omit it at narrower widths. Never assume unused space
  inside the actual header rows or a full-width baseline mobile menu.
- Footer is quieter; interior pages have no homepage objects or moving effects.
- Existing administrator palettes, transport-card settings, greeting, and
  theme/effect controls remain authoritative. No new preview UI is authorized.
- Historical New Year visual descriptions do not override the new design brief.
- Do not copy Spring/Knowledge Day artwork or modify their implementation.
- Phase 2 leaves New Year activatable through the existing registry, service,
  generated palette, greeting, public hooks, and preview infrastructure, but
  emits no legacy New Year artwork. Replacement artwork belongs to Phase 3+.

## Files changed

- Current homepage follow-up (eight paths): this status; composition CSS and
  template; `gift-parcel.svg`, `gift-ivory.svg`, `winter-crystal.svg`; layout's
  composition stylesheet cache version; existing renderer expectations.

- Header/footer follow-up: three dedicated edge SVGs, `new-year-garlands.css`,
  header/footer hook template, layout stylesheet cache version, existing renderer
  URL expectations, and this status. Accepted homepage files remain unchanged.

- Mobile correction: `new-year-composition.css` (≤520 proportional envelope),
  composition template (remove mobile tip source), layout (composition CSS cache
  version only), existing renderer expectations, and this status document.


- Phase 10: `new-year-composition.css` (stale comment only),
  `NEW_YEAR_REDESIGN_ACCEPTANCE.md`, this status and Holiday Theme status.

- Phase 9 final: New Year garland stylesheet (scoped narrow-body fix), layout
  cache version, development review command and tests, shared exported palette/
  card CSS generators (unchanged output), admin preview explanation, interior
  renderer regressions, existing generator test call, and both status documents.

- Phase 9: `cmd/holidayreview/main.go` resolves New Year defaults through the
  production service, renders real interior templates and configured card/icon
  fixtures, and removes script-forced menu states. No accepted artwork changed.

- Phase 8 snow: `holiday_handlers.go` derives a capped presentation-only snow
  slice; `render.go` limits it to the public New Year homepage; the composition
  template/CSS render and animate the bounded depth field; layout cache version
  advanced. Accepted SVG artwork is unchanged.
- Phase 8 lights: the composition template adds exactly three bounded hero bulb
  nodes; its scoped CSS supplies physical detail, asynchronous opacity-only
  breathing and responsive reductions. Header/footer asset files are unchanged.
- Phase 8 final: focused renderer tests cover snow derivation/counts/depths,
  effect/twinkle gates, static-art retention and CSS motion/performance guards;
  this status and the Holiday Theme status record the completed phase.

- Phase 7 final: `static/img/holiday/new-year/header-garland.svg`,
  `footer-bough.svg`, `footer-bough-compact.svg`; scoped
  `static/css/new-year-garlands.css`; guarded header/footer hook definitions in
  `templates/holiday/new-year-garlands.gohtml`; plugin registration in
  `holiday_handlers.go`; conditional stylesheet in `templates/layout.gohtml`;
  focused `render_test.go` expectations; both status documents.

- Phase 7: new `new-year-garlands.gohtml`, `new-year-garlands.css`,
  `header-garland.svg`; plugin template registration, conditional layout CSS,
  and this status. No shared navigation or accepted home artwork changes.

- Phase 6: composition template (two internal SVG illustrations), scoped CSS
  (shared art coordinates, stroke isolation, responsive visibility), layout
  stylesheet cache version, renderer expectations, this status.

- Phase 5: `static/img/holiday/new-year/evergreen-tip.svg` — complete mobile
  terminal foliage; full bough and tip share the same original needle language.
- Phase 5: `templates/holiday/new-year-composition.gohtml` — one decorative
  responsive picture inside the existing bough slot; empty atmosphere retained.
- Phase 5: `static/css/new-year-composition.css` — image containment only;
  all composition tokens, anchors, breakpoints and motion guards unchanged.
- Phase 5: `templates/layout.gohtml` — composition stylesheet cache version only.
- Phase 5: `render_test.go` — updated foliage expectations and existing
  activation/effects-off/custom-icon/neutral-page matrix.

- Phase 5: `static/img/holiday/new-year/evergreen-bough.svg` — original foliage
  silhouette; `docs/NEW_YEAR_REDESIGN_STATUS.md` — recovery and pass checkpoints.

- Phase 4: `static/css/new-year-composition.css` — field/route/layer/envelope
  tokens, bounded placement, existing-breakpoint reductions, accessibility guards.
- Phase 4: `templates/holiday/new-year-composition.gohtml`, `holiday_handlers.go`
  — guarded home hook with two empty art envelopes.
- Phase 4: `templates/home.gohtml`, `templates/layout.gohtml` — homepage-only
  scope and stylesheet using the existing normalized homepage activation guard.
- Phase 4: `render_test.go` — composition and deferred-art assertions, existing
  configured-icon/neutral-page matrix extended to composition markers.
- Phase 4: design/status docs — measured anchors, pass checkpoints and handoff.

- Phase 3: `render_test.go` — only-hat expectations and DOM ownership/activation
  regressions, including effects-off and configured/fallback icon cases.
- Phase 3: `render.go` — derive homepage-only hat flag centrally, suppress it
  for admin/standalone previews and disabled/other themes.
- Phase 3: `templates/layout.gohtml`, `templates/transport-card-visual.gohtml` —
  conditional hat stylesheet, square-local overlay and independent icon clip.
- Phase 3: `static/css/new-year-hat.css`,
  `static/img/holiday/new-year/santa-hat.svg` — original static artwork and
  proportional attachment with reduced-motion/forced-colors handling.

- Phase 1: `docs/NEW_YEAR_REDESIGN_DESIGN.md` — created authoritative visual specification.
- Phase 1: `docs/NEW_YEAR_REDESIGN_STATUS.md` — updated during recovery, layout inspection,
  drafting, verification, and completion.
- Phase 1: no production files changed. A temporary neutral-interior rendering helper
  was removed after inspection; browser artifacts remain outside git in `/tmp`.
- `docs/NEW_YEAR_REDESIGN_STATUS.md` — Phase 2 recovery and pre-inventory
  checkpoint recorded.
- `internal/delivery/web/holiday_handlers.go` — New Year registry identity kept;
  obsolete visual template attachment removed.
- `internal/delivery/web/render.go`, `internal/delivery/web/server.go`, and
  `cmd/holidayreview/main.go` — legacy hat-only view flag/assignments removed.
- `internal/delivery/web/templates/layout.gohtml` — obsolete New Year stylesheet
  link removed while the generated palette stylesheet link remains.
- `internal/delivery/web/templates/transport-card-visual.gohtml` — old hat SVG
  and conditional class removed; administrator card/icon output preserved.
- `internal/delivery/web/templates/holiday/new-year.gohtml` — obsolete city,
  ornament, snow, and footer artwork removed.
- `internal/delivery/web/static/css/new-year.css` — obsolete New-Year-only
  visual, motion, and responsive layer removed in full.
- `internal/delivery/web/render_test.go` and
  `internal/delivery/web/holiday_handlers_test.go` — legacy artwork expectations
  replaced with activation/framework preservation and clean-canvas assertions.

## Tests/checks run

- Current homepage follow-up: all three visual passes, 15-width acceptance,
  custom-card/interior/static checks and locked-file comparison PASS. `make check`,
  `make build`, `make test`, JS syntax and `git diff --check` PASS. Details above.

- Header/footer rebuild: `make test` (race detector) PASS, recorded in
  `/tmp/ny-edge-race.log`. `make check` (format, vet, all Go tests including
  renderer/template/configuration coverage), `make build`, JS syntax and
  `git diff --check` PASS. Browser Enter/Escape dropdown and pointer mobile-menu
  checks pass at all 16 reviewed viewport widths. No standalone JS unit runner.
- Reproduction: build/run `./cmd/holidayreview`; review `/new-year` using
  `/tmp/ny-edge-audit.mjs` and `/tmp/ny-edge-static.mjs`. Chrome review covers
  actual production templates/embedded assets, not mockups. Evidence remains
  temporary under `/tmp/ny-edge-*` and `/tmp/ny10-edge-*`.

- Mobile correction: `make check` (format/vet/tests), `make build`, and
  `git diff --check` PASS. Used installed Go binaries through
  `/snap/go/current/bin` and temporary cache `/tmp/ny-acceptance-go-cache`.
- Actual production-template preview: `go run ./cmd/holidayreview`, then
  `/new-year` in Chrome at 844px height. Evidence: `/tmp/ny-mobile-before-*`,
  `/tmp/ny-mobile-after-*`, `/tmp/ny-mobile-smoke-*` PNGs and matching JSON.
  Local browser/server required sandbox escalation. These are browser-emulated
  checks, not a physical iPhone or Safari test; no production CMS writes.


- Phase 10: `make check`, `make test` (race), `make build`, JS syntax and
  `git diff --check`: PASS. Browser navigation JS and both visual passes pass.
  Fresh evidence, coverage and reproduction details are in the acceptance report.

- Phase 9: `make check`, `make test`, `make build`,
  `node --check internal/delivery/web/static/js/app.js`, `git diff --check`: PASS.
- Browser evidence (ephemeral): `/tmp/ny9-results-boundaries.json` (15 widths),
  `/tmp/ny9-results-interior.json` (24 interior cases),
  `/tmp/ny9-results-cms-final.json` (5 configured-card/icon widths),
  `/tmp/ny9-results-static.json`, `/tmp/ny9-results-motion-settled.json`, matching
  page/stage/menu/footer screenshots. Earlier desktop/tablet/mobile checkpoint
  files use `/tmp/ny9-*`; only the post-fix files use strict clientWidth overflow.
- Reproduce fixtures with `go run ./cmd/holidayreview`, then visit
  `http://127.0.0.1:18086/new-year`. Optional query fields: `page=news-list|cards|
  tariffs|faq|contacts|content`, `card=custom`, `image=on`, `intensity=medium`,
  `effects=off`, `twinkle=off`, `greeting=off`. Default effects use the production
  registry; medium is an explicit stress fixture. Menus use native site JS.

- Phase 8 focused New Year renderer/CSS tests pass. Chrome production-rendered
  review: 1440 normal has 12 snow + 2 light animations; 760 normal has four
  snow animations and one steady bulb; 520 has no holiday animation. Reduced
  motion at 1440/760 has zero animations. All sampled views report no overflow
  or blocked visible controls. Screenshots: `/tmp/ny-phase8-1440.png`,
  `/tmp/ny-phase8-760.png`, `/tmp/ny-phase8-1440-reduced.png`.
- Phase 8 final `make check`, `make build`, JS syntax check, focused New Year /
  Holiday Theme renderer tests and `git diff --check` pass.

- Phase 8 snow focused renderer run currently reaches the expected obsolete
  Phase 7 assertions for the intentionally new stylesheet version/particle
  markers. Production code compiles; focused expectations and bounded-count
  cases will be updated with the completed Phase 8 behavior.

- Phase 7 final: `make check` (gofmt/vet/unit tests), `make test` (race),
  `make build`, `node --check internal/delivery/web/static/js/app.js`,
  `git diff --check` — passed.
- Phase 7 browser evidence: `/tmp/ny-phase7-final-audit.json` (21 widths),
  `/tmp/ny-phase7-footer-audit.json` (8 scrolled widths),
  `/tmp/ny-phase7-smoke.json` (8 modes), matching menu/footer/interior PNGs
  and `/tmp/ny-phase7-isolated.png`. No overflow or blocked sampled controls;
  CSS-on versus art-omitted/CSS-off functional bounds match.
- Three new SVGs parse successfully, with bounded 49/45/27 element counts;
  no scripts, animation elements, external images or cloned symbols.

- Phase 7 PASS 1: actual header screenshots and measurements at
  1920/1440/980/320, unchanged control bounds; production-rendered preview.

- Phase 6: `make check`, `make test` (race), `make build`, and
  `git diff --check` passed. Go checks required execution outside the sandbox
  because the installed snap launcher cannot run under its confinement.
- Existing renderer activation/effects-off/custom-icon/neutral-page matrix now
  includes the baubles. No additional decoration root or runtime dependency.
- Both internal SVGs parse as XML and contain no circle primitives, raster,
  external references, filters, script or animation. Inline vector source is
  2,406 bytes; combined with accepted hat/foliage source: 42,723 bytes.
- Scope audit: accepted hat/foliage, square/card template, shared stylesheet/JS
  and header/footer partial are byte-identical to recovery commit `c0c7496`.
- Browser evidence: `/tmp/ny-phase6-final-audit.json`,
  `/tmp/ny-phase6-smoke.json`, and matching page/stage PNGs. The first capture
  script's stale cookie selector was corrected and all widths recaptured.

- Phase 5 final `make check`, `make test` (race), `make build` and
  `git diff --check` — passed.
- Phase 5 asset audit: valid self-contained SVG; no external references, raster,
  `<use>` stamps, straight branch lines, polygon tree, filters or animation.
  Full bough 29,207 bytes / 77 paths; tip 7,841 bytes / 20 paths. Including the
  accepted hat, current vector source is 40,317 bytes (under 40 KiB).
- Phase 5 scope audit: hat SVG/CSS, square/card template, homepage composition
  markup, shared CSS/JS and header/footer partial byte-identical to `1528660`.
  No service, persistence, CMS or other-theme changes.

- Phase 5 PASS 1: Chrome isolated renders at enlarged and actual delivery sizes;
  initial rejected draft is retained only in ephemeral `/tmp` review evidence.

- Phase 4 `make check`, `make test` (race), `make build`, `git diff --check` — passed.
- Phase 4 Chrome: 18 widths (1920 through 320, existing boundaries ±1),
  unchanged measured functional bounds, no overflow, no blocked visible controls.
- Phase 4 smoke: actual desktop submenu/mobile-menu toggles opened, empty/long
  greeting DOM fixtures reflowed, cookie-dismissed controls remained usable.
  Reduced motion and no-JS kept static composition/hat; forced colors hid art.
  Zero running animations under reduced motion. Desktop menu opening retains
  existing UI transitions; no holiday animation was introduced.
  Evidence: `/tmp/ny-phase4-smoke.json`, `/tmp/ny-phase4-mobile-static.png`.
- Phase 4 scope audit: accepted hat SVG/CSS and transport-card template unchanged;
  shared CSS/JS, service/persistence, CMS and other theme files unchanged.

- Phase 3 `make test` — passed (`go test -race ./...`).
- Phase 3 `make build` — passed.
- Phase 3 `git diff --check` and final scope audit — passed. No changes to
  shared `app.css`, JavaScript, other theme implementations, card settings,
  persistence, administrator controls, or any Phase 4–10 decoration.

- Phase 3 focused New Year/configuration renderer tests — passed.
- Phase 3 browser checks — all three passes and 17-width custom-icon matrix
  passed; zero hat pixels in protected center, five contact samples passed at
  each width, unchanged square/icon geometry, no overflow.
- Phase 3 `make check` — passed (formatting, `go vet ./...`, `go test ./...`).
- Original SVG is 3269 bytes; scoped CSS is 1060 bytes. No new JavaScript,
  animation, filter, external asset or unbounded DOM.

- Phase 1 `make check` — passed: formatting check, `go vet ./...`, `go test ./...`.
- All 13 existing service palette contrast pairs checked for the proposed
  default mapping — passed; minimum 4.92:1 (required 4.5:1).
- Required design section coverage 1–15 — passed.
- Sampled home renders reported no horizontal overflow, including exact 320px.
- Neutral interior rendered successfully through `web.NewRenderer` and Chrome.
- Phase 1 `git diff --check` — passed.
- Documentation-only scope inspected; no new production tests were necessary.
- Focused `go test ./internal/delivery/web ./internal/core/service` — passed
  after rerunning outside sandbox because the sandboxed Go launcher was blocked
  by snap confinement.
- Phase 2 `make check` — passed (`gofmt`, `go vet ./...`, `go test ./...`).
- Phase 2 `make build` — passed.
- Phase 2 `node --check internal/delivery/web/static/js/app.js` — passed; no
  New-Year-only JavaScript existed or was changed.
- Phase 2 `git diff --check` — passed.

## Known issues

- Current homepage follow-up: no known in-scope visual defect remains. Review
  uses actual production templates with local fixtures and Chrome emulation;
  physical mobile/Safari and native browser zoom were not exercised.

- Header/footer rebuild: no known in-scope defect after four passes. Review used
  local headless Chrome, representative fixtures and mobile emulation; physical
  devices/Safari and native browser zoom were not exercised. Header remains
  deliberately absent below 1560px to keep narrow navigation clear.
- Replacement edge SVGs total 135,443 source bytes (49,847 bytes when gzip-tested
  locally; not a claim about production transfer encoding). They exceed the
  original 40KB design target, as did earlier accepted artwork; the new detailed
  foliage increases that existing exception. Files are embedded/cacheable and
  static, without filters or added animation/JS. Homepage asset bytes unchanged.

- No known in-scope final visual acceptance defect remains. Browser checks use the production
  renderer and generated CSS with representative fixtures, not a live CMS
  database or logged-in production admin session. Saved-setting behavior is
  covered by existing handler/service tests; no production settings were changed.
- Screenshots/JSON under `/tmp` are ephemeral. Native browser zoom and a real
  mobile device were not exercised in this phase. Phase 10 rendered acceptance
  is COMPLETE; see the final report for the precise coverage and limits.
- Existing accepted artwork totals 71,971 SVG source bytes, above the design's
  40KB target (recorded in Phase 7). Phase 9 adds no asset and preserves that
  existing exception. No compression or asset redesign was attempted.
- The historical exact-320 classic-scrollbar overflow is now fixed for New Year;
  shared/other-theme body styling remains unchanged. The native mobile menu
  remains its existing centered panel. Header omission below 1560px is deliberate.
- The admin preview opens the saved active site. The development harness now
  shares service defaults and actual CSS/assets; it is not an unsaved editor.

## Next exact step

Commit `feat: complete new year homepage composition`, then STOP.
Next implementation phase: NOT STARTED; no following phase is authorized.

## Do not redo

- Accepted Santa hat and evergreen artwork (desktop AND mobile), header/footer
  and administrator-configurable content are LOCKED. Only the homepage scene
  around those assets is authorized for this follow-up.
- No shared navigation, JavaScript, other-theme or configuration redesign.

## Last checkpoint

- 2026-09-16: homepage composition follow-up COMPLETE. All three visual passes,
  final browser/static/configuration checks, required tests and scope audit PASS.
- Eight scoped paths ready; accepted hat/evergreen/header/footer remain unchanged.
- Commit `feat: complete new year homepage composition`, then STOP.

## Recovery protocol

At the start of every future session:

1. Read `AGENTS.md`.
2. Read `docs/NEW_YEAR_REDESIGN_PLAN.md`.
3. Read this status file.
4. Read `docs/NEW_YEAR_REDESIGN_DESIGN.md`.
5. Inspect git status, full diff, staged diff, and recent commits.
6. Reconcile the recorded checkpoint with repository evidence before editing.

Never automatically reset, checkout, clean, revert, or recreate existing work.
Uncommitted changes are valuable until inspected.

## Per-phase checkpoint protocol

Before each substantial subtask, record its exact next step here. After each
meaningful substep, update Completed, In progress, Decisions, Files changed,
Tests/checks run, Known issues, Next exact step, Do not redo, and Last checkpoint.
When the authorized phase is complete, run appropriate checks, record results,
commit only its scoped changes, mark the next phase NOT STARTED, and stop.
