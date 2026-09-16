> Historical record. Superseded visually by the September 17, 2026 screenshot request and [its implementation report](NEW_YEAR_SCREENSHOT_REBUILD.md).

# New Year Redesign Plan

## Purpose

This document defines the durable, interruption-safe workflow for rebuilding
the New Year Holiday Theme across independent Codex sessions. It does not
authorize visual implementation by itself. Every session must work only on the
current phase recorded in `NEW_YEAR_REDESIGN_STATUS.md` and must stop after that
phase is completed and committed.

## Scope

- Rebuild only the New Year Holiday Theme visual layer.
- Preserve the existing Holiday Theme architecture and administrator controls.
- Preserve all other Holiday Themes without visual regressions.
- Keep each implementation phase independently recoverable and reviewable.
- Do not begin an implementation phase unless it is the current phase in the
  status file and the user has explicitly requested that phase.

## Permanent invariants

- For visual-design purposes the existing New Year theme is **not** a
  reference.
- The successful `День знаний` and `День весны` themes may be inspected as
  integration references only.
- Their visual artwork must not be copied.
- New Year must receive a completely independent visual identity.
- The Santa hat on the square next to the homepage transport card is mandatory.
- The outer square remains fixed.
- The inner icon remains administrator-configurable.
- The Santa hat is a separate holiday decoration attached to the outer square.
- Administrator-controlled transport-card settings remain authoritative.
- Other Holiday Themes must not visually regress.
- Decorations must preserve readability, never block interactions, remain
  responsive, support `prefers-reduced-motion`, avoid visual clutter, and
  remain performant.

## Required session-start recovery protocol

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

Reconcile the repository evidence with the status file before editing. If they
disagree, preserve the worktree, document what was found, and recover the
smallest safe continuation of the recorded current phase.

## Checkpoint protocol during every phase

Each session works **only** on its current phase.

Before starting a substantial sub-task, update
`docs/NEW_YEAR_REDESIGN_STATUS.md` with the next exact intended step. After
every meaningful completed sub-step, update it again. Do not wait for the whole
phase to finish.

Meaningful checkpoints include, but are not limited to:

- SVG artwork created;
- SVG integrated;
- desktop positioning complete;
- mobile positioning complete;
- header composition complete;
- visual pass 1 complete.

At every checkpoint, keep `Completed`, `In progress`, `Decisions`, `Files
changed`, `Tests/checks run`, `Known issues`, `Next exact step`, `Do not redo`,
and `Last checkpoint` accurate enough that another session can continue without
guessing.

When the current phase is complete:

1. Run the checks appropriate to that phase.
2. Update the status file with the completed work and verification results.
3. Commit only the scoped phase changes.
4. Set the next phase to `NOT STARTED` in the status file.
5. Stop. Do not start the next phase.

The only allowed phase states are `NOT STARTED`, `IN PROGRESS`, `BLOCKED`, and
`COMPLETE`.

## Phases

### Phase 1 — Visual architecture / design brief

Create the New Year visual architecture and design brief. Establish an original
concept, composition hierarchy, asset strategy, integration boundaries,
responsive reductions, accessibility behavior, motion principles, and visual
acceptance criteria without implementing production visuals. Record the result
in `docs/NEW_YEAR_REDESIGN_DESIGN.md`.

### Phase 2 — Clean old New Year visual layer

Remove or isolate only the obsolete New Year-specific visual markup, CSS,
assets, and focused expectations identified by Phase 1. Preserve shared Holiday
Theme infrastructure, administrator configuration, transport-card behavior,
and every other Holiday Theme. Leave a clean integration surface for the new
identity.

### Phase 3 — Santa hat

Create and integrate the mandatory Santa hat as a separate New Year decoration
attached to the fixed outer square next to the homepage transport card. Keep
the square geometry fixed, preserve the administrator-configurable inner icon,
and verify attachment, readability, pointer safety, and responsive behavior.

### Phase 4 — Homepage composition

Build the independent New Year homepage composition around the existing page
and transport-card integration points. Keep content and administrator-owned
card settings authoritative. Establish the major visual hierarchy before
adding the detailed evergreen, ornaments, garlands, snow, lights, or motion
assigned to later phases.

### Phase 5 — Evergreen / tree artwork

Create and integrate original New Year evergreen or tree artwork consistent
with the approved design brief. Art-direct its silhouettes, depth, scale, and
responsive simplification without copying artwork from any other theme.

### Phase 6 — Ornaments / static details

Add the approved ornaments and other static New Year details. Maintain a clear
hierarchy, bounded decoration count, accessible content contrast, and strict
isolation from administrator-controlled card and icon content.

### Phase 7 — Header / footer garlands

Create and integrate distinct New Year header and footer garland compositions.
Keep navigation, menus, branding, footer content, focus indicators, and all hit
targets clear and above non-interactive decoration at every breakpoint.

### Phase 8 — Snow / lights / motion

Add bounded snow, lighting, and motion behavior defined by the design brief.
Prefer transform and opacity animation, avoid unbounded or continuously created
DOM, and provide a complete static `prefers-reduced-motion` presentation.

### Phase 9 — Responsive / interior pages / preview

Complete breakpoint-specific composition and simplification, interior-page
restraint, the preview workflow, and checks at the repository's supported
widths including exact 320px. Verify menus, focus, overflow, long content,
reduced motion, and administrator configuration variants.

### Phase 10 — Final visual acceptance

Run the full New Year visual, responsive, accessibility, performance, and
regression acceptance matrix. Fix only in-scope New Year defects, verify all
other Holiday Themes remain unchanged, remove superseded New Year-only debris,
record final evidence, commit, and stop.

## Phase boundary rule

Work belonging to a later phase must not be pulled into the current phase for
convenience. If a discovery affects a later phase, record it in `Known issues`
or `Decisions` and leave the implementation for that phase. No session may
continue directly into the next phase after completing its current one.
