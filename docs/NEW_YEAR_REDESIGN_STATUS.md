# New Year Redesign Status

## Current phase

Phase 4 — Homepage composition

## Phase status

COMPLETE

| Phase | State |
| --- | --- |
| Phase 1 — Visual architecture / design brief | COMPLETE |
| Phase 2 — Clean old New Year visual layer | COMPLETE |
| Phase 3 — Santa hat | COMPLETE |
| Phase 4 — Homepage composition | COMPLETE |
| Phase 5 — Evergreen / tree artwork | NOT STARTED |
| Phases 6–10 | NOT STARTED |

Allowed states: NOT STARTED, IN PROGRESS, BLOCKED, COMPLETE.

## Goal

Follow the phase-gated New Year rebuild while preserving administrator
configuration, shared Holiday Theme infrastructure, and every other theme.
The authoritative visual specification is
[NEW_YEAR_REDESIGN_DESIGN.md](NEW_YEAR_REDESIGN_DESIGN.md).
Phase 3 is COMPLETE: the square visibly wears the separate Santa hat overlay.
Phase 4 is COMPLETE: scoped tokens, quiet field, empty bounded layers and
responsive anchors establish the homepage composition. Phase 5 is NOT STARTED.

## Completed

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

- None. Phase 4 COMPLETE. STOP before Phase 5.

## Decisions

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

- Additional scrolled Chrome check: at an emulated 320px outer viewport with
  classic 15px scrollbars, clientWidth is 305 and scrollWidth is 320 in both
  neutral and themed pages (shared body min-width:320px). The width matrix
  reports overflow relative to innerWidth; it proves no additional composition
  overflow, not removal of this pre-existing scrollbar constraint. Shared layout
  is unchanged. At 320 available content pixels, the anchors fit the stage.

- Phase 4 has no known composition defect. Empty envelopes are intentional;
  foliage/ornament silhouettes, garlands and snow remain future-phase work.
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

STOP. Phase 4 — Homepage composition is COMPLETE.
Phase 5 — Evergreen / tree artwork is NOT STARTED and requires explicit authorization.
Commit: `feat: establish new year homepage composition`.

## Do not redo

- Do not recreate the workflow or redo the Phase 1 art-direction decision.
- Do not derive artwork, colors, composition, placement, or animation from
  existing New Year assets or historical visual descriptions.
- Do not discard existing work or reset/clean the repository during recovery.
- Do not copy reference-theme art, alter administrator content, or modify other
  themes and shared navigation.
- Phase 4 authorizes composition only. Preserve accepted hat byte-for-byte;
  do not implement Phase 5–10 artwork or motion.
- Do not restore, hide, or reuse the removed New Year markup/CSS as the basis
  for Phase 3. Use only the accepted Winter Atelier specification.

## Last checkpoint

- Date: 2026-09-15. Phases 1–4 COMPLETE; Phase 5 NOT STARTED.
- Recovery baseline: clean `39de91a` (`feat: add new year santa hat`).
- Recovery → current DOM → PASS 1 desktop → PASS 2 negative space → PASS 3
  tablet/mobile → smoke/full/race/build checks → scope audit: COMPLETE.
- Commit: `feat: establish new year homepage composition`. STOP after commit.
- Accepted Santa hat preserved; only composition and its regression/docs changed.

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
