# New Year Redesign Status

## Current phase

Phase 1 — Visual architecture / design brief

## Phase status

NOT STARTED

Allowed:

- NOT STARTED
- IN PROGRESS
- BLOCKED
- COMPLETE

## Goal

Create an interruption-safe, phase-gated workflow for a clean-sheet rebuild of
the New Year Holiday Theme while preserving administrator authority, shared
Holiday Theme infrastructure, and every other Holiday Theme.

## Completed

- Read `AGENTS.md`, `docs/HOLIDAY_THEMES_PLAN.md`, and
  `docs/HOLIDAY_THEMES_STATUS.md` before creating this checkpoint workflow.
- Inspected the working tree, unstaged diff, staged diff, and recent commits.
- Recorded the ten redesign phases, permanent invariants, recovery protocol,
  checkpoint cadence, and stop conditions in
  `docs/NEW_YEAR_REDESIGN_PLAN.md`.
- Created this status file with Phase 1 deliberately left unstarted.

## In progress

- Setup-session documentation checkpoint only; no redesign phase has begun.

## Decisions

- For visual-design purposes the existing New Year theme is **not** a
  reference.
- The successful `День знаний` and `День весны` themes may be inspected as
  integration references only; their visual artwork must not be copied.
- New Year must receive a completely independent visual identity.
- The Santa hat on the square next to the homepage transport card is mandatory.
- The outer square remains fixed, and its inner icon remains
  administrator-configurable.
- The Santa hat is a separate holiday decoration attached to the outer square.
- Administrator-controlled transport-card settings remain authoritative.
- Other Holiday Themes must not visually regress.
- Each future session works only on the phase named here and stops after
  completing and committing it.

## Files changed

- `docs/NEW_YEAR_REDESIGN_PLAN.md` — created.
- `docs/NEW_YEAR_REDESIGN_STATUS.md` — created.
- No production files or existing Holiday Theme files were changed.

## Tests/checks run

- Repository state inspection completed before editing.
- `git diff --check` — passed.

## Known issues

- None for the workflow setup.
- No New Year visual-design or implementation work has been performed in this
  setup session.

## Next exact step

Start Phase 1 in a new Astra session.

## Do not redo

- Do not recreate this workflow unless repository inspection proves these files
  are missing or incomplete.
- Do not use the existing New Year visual treatment as a design reference.
- Do not redesign or modify production visuals during workflow recovery.
- Do not modify other Holiday Themes.
- Do not begin Phase 2 or any later phase while Phase 1 is current.

## Last checkpoint

- Baseline before this setup: commit `e892261` (`fix: position new year santa
  hat on icon corner`); the worktree and index were clean.
- At the time this checkpoint was written, valuable uncommitted documentation
  work exists in the two files listed above and must be recovered from
  `git diff -- docs/NEW_YEAR_REDESIGN_PLAN.md
  docs/NEW_YEAR_REDESIGN_STATUS.md` if the session is interrupted before the
  requested commit.
- Intended checkpoint commit message: `docs: add new year redesign workflow`.

## Recovery protocol

### AT THE START OF EVERY FUTURE SESSION

1. Read `AGENTS.md`.
2. Read `docs/NEW_YEAR_REDESIGN_PLAN.md`.
3. Read `docs/NEW_YEAR_REDESIGN_STATUS.md`.
4. Read `docs/NEW_YEAR_REDESIGN_DESIGN.md` if it exists.
5. Inspect `git status`.
6. Inspect `git diff`.
7. Inspect the staged diff.
8. Inspect recent commits.
9. Determine whether previous work is complete, partial, or interrupted.

Never automatically reset, checkout, clean, revert, or recreate existing work.

Uncommitted changes are valuable until inspected.

## Per-phase checkpoint protocol

Before starting a substantial sub-task, update this file with the next exact
intended step. After every meaningful completed sub-step, update it again. Do
not wait for the whole phase to finish.

Examples of meaningful completed sub-steps include:

- SVG artwork created;
- SVG integrated;
- desktop positioning complete;
- mobile positioning complete;
- header composition complete;
- visual pass 1 complete.

This file must remain detailed enough to make recovery possible even if a
session stops abruptly.

When a phase is complete, run its checks, update this file, commit the scoped
work, set the next phase to `NOT STARTED`, and stop. Do not start the next phase.
