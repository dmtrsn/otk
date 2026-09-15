# New Year Redesign Status

## Current phase

Phase 2 — Clean old New Year visual layer

## Phase status

NOT STARTED

| Phase | State |
| --- | --- |
| Phase 1 — Visual architecture / design brief | COMPLETE |
| Phase 2 — Clean old New Year visual layer | NOT STARTED |
| Phases 3–10 | NOT STARTED |

Allowed states: NOT STARTED, IN PROGRESS, BLOCKED, COMPLETE.

## Goal

Follow the phase-gated New Year rebuild while preserving administrator
configuration, shared Holiday Theme infrastructure, and every other theme.
The authoritative visual specification is
[NEW_YEAR_REDESIGN_DESIGN.md](NEW_YEAR_REDESIGN_DESIGN.md).
Phase 1 is finished. Phase 2 requires an explicit user request before work.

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

## In progress

- None. Phase 1 is complete; stop after its documentation commit.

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

## Files changed

- `docs/NEW_YEAR_REDESIGN_DESIGN.md` — created authoritative visual specification.
- `docs/NEW_YEAR_REDESIGN_STATUS.md` — updated during recovery, layout inspection,
  drafting, verification, and completion.
- No production files changed. A temporary neutral-interior rendering helper
  was removed after inspection; browser artifacts remain outside git in `/tmp`.

## Tests/checks run

- `make check` — passed: formatting check, `go vet ./...`, `go test ./...`.
- All 13 existing service palette contrast pairs checked for the proposed
  default mapping — passed; minimum 4.92:1 (required 4.5:1).
- Required design section coverage 1–15 — passed.
- Sampled home renders reported no horizontal overflow, including exact 320px.
- Neutral interior rendered successfully through `web.NewRenderer` and Chrome.
- `git diff --check` — passed.
- Documentation-only scope inspected; no new production tests were necessary.

## Known issues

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

STOP. Await an explicit Phase 2 request. In that session, perform the recovery
protocol, read the design brief, then inventory only obsolete New Year-specific
visual markup, CSS, assets, and focused tests. Remove/isolate them within Phase 2
while preserving the shared card/icon contract, hooks, registry, saved settings,
and other themes. Do not implement the hat or any replacement artwork yet.

## Do not redo

- Do not recreate the workflow or redo the Phase 1 art-direction decision.
- Do not derive artwork, colors, composition, placement, or animation from
  existing New Year assets or historical visual descriptions.
- Do not discard existing work or reset/clean the repository during recovery.
- Do not copy reference-theme art, alter administrator content, or modify other
  themes and shared navigation.
- Do not start Phase 2 without an explicit request; do not combine phases.

## Last checkpoint

- Date: 2026-09-15. Phase 1 COMPLETE; Phase 2 NOT STARTED.
- Recovery baseline: `42ad315` (`docs: add new year redesign workflow`).
- Checkpoint sequence: clean-state recovery → real layout/preview inspection →
  browser evidence → design draft → contrast/coverage/checks → completion.
- Phase 1 commit message: `docs: define new year visual direction`.
- If interrupted before commit, recover the two scoped files using git status
  and staged/unstaged diffs; the new design file may be untracked. If the commit
  exists, preserve it and stop until Phase 2 is requested.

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
