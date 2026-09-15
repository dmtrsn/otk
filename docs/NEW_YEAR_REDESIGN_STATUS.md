# New Year Redesign Status

## Current phase

Phase 8 — Snow / lights / motion

## Phase status

COMPLETE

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
| Phase 9 — Responsive / interior pages / preview | NOT STARTED |
| Phase 10 — Final visual acceptance | NOT STARTED |

Allowed states: NOT STARTED, IN PROGRESS, BLOCKED, COMPLETE.

## Goal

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
review are implemented. Phase 9 is NOT STARTED.

## Completed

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

- None. Phase 8 COMPLETE. Phase 9 NOT STARTED.

## Decisions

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

- Phase 8 browser review is deliberately scoped to the motion/performance
  behavior authorized here. Full breakpoint-boundary, exact-320, interior and
  saved-preview acceptance belongs to Phase 9 and remains NOT STARTED.
- The performance pass adds no assets, so the Phase 7 source-budget exception
  below is unchanged rather than enlarged.

- Phase 7 adds 29,248 bytes of SVG source (11,974 header; 11,049 footer;
  6,225 compact footer), about 9,972 bytes combined when gzip-compressed in a
  local measurement. Including the accepted Phase 6 illustrations totals
  71,971 source bytes, exceeding the brief's existing 40KB target. The accepted
  homepage artwork was preserved as instructed; this documents the budget
  exception rather than silently changing the target. No server compression
  behavior is implied by the local gzip measurement.
- Phase 7 preview uses production SSR/assets with development fixtures, not a
  live database. Browser greeting variants are DOM fixtures; 2× emulation is
  not native browser zoom. Full saved-content/palette acceptance remains in
  Phases 9/10. Header omission below 1560px is intentional gutter-fit behavior.

- Phase 6 combined vector source is 42,723 bytes, exceeding the design's 40KB
  target (also 1,763 bytes above 40 KiB). This is a documented source-budget
  exception, not a changed target: accepted foliage remains untouched as
  requested. Later garland work must account for this existing overage.
- Phase 6 browser checks use production templates with development fixtures;
  live saved-palette/content reconciliation remains in Phases 9/10. Greeting
  variants are DOM fixtures and 200% check is device-scale emulation. Evidence
  under `/tmp` is ephemeral; this is not full-site final acceptance.

- Phase 5 has no known foliage defect after three visual passes. Browser review
  uses production templates with development fixtures; live database-backed
  branding/palette reconciliation and full-site acceptance remain Phases 9/10.
  Zoom check is device emulation, not native browser zoom UI. Greeting variants
  are DOM fixtures. `/tmp/ny-phase5-*` evidence is ephemeral.
- Historical Phase 5 source total: 40,317 bytes for hat and responsive foliage.
  Current Phase 6 total and source-budget exception are recorded above.

- Additional scrolled Chrome check: at an emulated 320px outer viewport with
  classic 15px scrollbars, clientWidth is 305 and scrollWidth is 320 in both
  neutral and themed pages (shared body min-width:320px). The width matrix
  reports overflow relative to innerWidth; it proves no additional composition
  overflow, not removal of this pre-existing scrollbar constraint. Shared layout
  is unchanged. At 320 available content pixels, the anchors fit the stage.

- Historical Phase 4 checkpoint: empty envelopes were intentional. Phase 5
  filled the bough slot; Phase 6 now adds ornaments there. Garlands and snow
  remain deferred.
- Phase 4 browser evidence uses production templates with development fixtures,
  not a live database. Configured card/icon preservation is covered by renderer
  regressions; full saved-palette/preview reconciliation and final responsive
  acceptance remain Phases 9/10. Greeting smoke variants used DOM text changes.
- `/tmp/ny-phase4-*` screenshots/JSON are ephemeral. Exact measured envelopes,
  layer ownership and native spacing are recorded in the design handoff.

- No known Santa-hat defect remains after three visual passes. Phase 3 adds
  only the hat stylesheet/asset/attachment; every other New Year visual is
  still deferred. This is not acceptance of Phases 4–10.
- The screenshots/JSON under `/tmp/ny-phase3-*` are ephemeral; measured
  attachment, geometry, accessibility and fixture limits are recorded above.
- Preview fixtures have empty product/news/FAQ data. Saved database-backed
  custom branding/cards, logged-in states, and the production admin workflow
  were inspected structurally, not fully exercised in a live database session.
- The Spring 1440 sample reported one covered quick-action center with the
  cookie notice visible in that region. Future hit checks must identify the
  covering element and separate cookie-visible/dismissed states. No Spring
  defect was established or fixed in this phase.
- The baseline exact-320 open mobile menu is a narrow centered panel. Do not
  hallucinate a full-width menu or refactor shared navigation during this work.
- The Holiday Theme admin form opens the saved active public site; it does not
  contain an unsaved live theme iframe. The development harness has independent
  fixture palette/options which must be reconciled in a later authorized phase.
- Browser captures under `/tmp/ny-phase1-*` are ephemeral. Durable observations
  and source references are recorded in the design document.

## Next exact step

STOP after the Phase 8 verification and commit. Phase 8 — Snow / lights / motion
is COMPLETE. Phase 9 — Responsive / interior pages / preview is NOT STARTED and
requires separate explicit authorization.

## Do not redo

- Do not recreate the workflow or redo the Phase 1 art-direction decision.
- Do not derive artwork, colors, composition, placement, or animation from
  existing New Year assets or historical visual descriptions.
- Do not discard existing work or reset/clean the repository during recovery.
- Do not copy reference-theme art, alter administrator content, or modify other
  themes and shared navigation.
- Phase 8 is complete. Do not begin Phase 9 responsive/interior/preview work
  without separate explicit authorization. Preserve all accepted artwork.
- Do not restore, hide, or reuse the removed New Year markup/CSS as the basis
  for Phase 3. Use only the accepted Winter Atelier specification.

## Last checkpoint

- Date: 2026-09-15. Phases 1–8 COMPLETE; Phase 9 NOT STARTED.
- Recovery baseline: clean `54c1772` (`feat: add new year header and footer artwork`).
- Snow, hero lights, reduced motion and performance review: COMPLETE. Accepted
  static artwork and every SVG asset remain unchanged.
- Final required checks pass. Commit: `feat: add new year atmosphere`. STOP.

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
