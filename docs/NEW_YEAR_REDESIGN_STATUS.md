# New Year Redesign Status

## Current phase

Phase 2 — Clean old New Year visual layer

## Phase status

COMPLETE

| Phase | State |
| --- | --- |
| Phase 1 — Visual architecture / design brief | COMPLETE |
| Phase 2 — Clean old New Year visual layer | COMPLETE |
| Phase 3 — Santa hat | NOT STARTED |
| Phases 4–10 | NOT STARTED |

Allowed states: NOT STARTED, IN PROGRESS, BLOCKED, COMPLETE.

## Goal

Follow the phase-gated New Year rebuild while preserving administrator
configuration, shared Holiday Theme infrastructure, and every other theme.
The authoritative visual specification is
[NEW_YEAR_REDESIGN_DESIGN.md](NEW_YEAR_REDESIGN_DESIGN.md).
Phase 2 is complete. Phase 3 is not started and requires a separate explicit
request.

## Completed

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

- None. Phase 2 is complete; stop before Phase 3.

## Decisions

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

- No known Phase 2 defect remains. New Year intentionally has no dedicated
  decorative template or stylesheet until later authorized phases.
- These are baseline research results, not acceptance of future New Year art.
  No new visual layer exists yet.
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

STOP. Phase 2 is COMPLETE. Phase 3 — Santa hat is NOT STARTED and must not be
implemented without a separate explicit request.

## Do not redo

- Do not recreate the workflow or redo the Phase 1 art-direction decision.
- Do not derive artwork, colors, composition, placement, or animation from
  existing New Year assets or historical visual descriptions.
- Do not discard existing work or reset/clean the repository during recovery.
- Do not copy reference-theme art, alter administrator content, or modify other
  themes and shared navigation.
- Do not implement Phase 3's hat or any replacement visual during Phase 2.
- Do not restore, hide, or reuse the removed New Year markup/CSS as the basis
  for Phase 3. Use only the accepted Winter Atelier specification.

## Last checkpoint

- Date: 2026-09-15. Phase 1 COMPLETE; Phase 2 COMPLETE; Phase 3 NOT STARTED.
- Recovery baseline: `e5d7800` (`docs: define new year visual direction`), with
  a clean worktree and index before this status checkpoint.
- Checkpoint sequence: Phase 2 recovery complete → legacy dependency inventory
  complete → markup/integration removal complete → dedicated stylesheet removal
  complete → focused regression update complete → full verification complete →
  final scope audit complete.
- Phase 2 commit message: `refactor: reset new year visual layer`.
- Stop after the Phase 2 commit. Phase 3 remains NOT STARTED.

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
