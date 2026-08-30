# Agent instructions

Before modifying code:

1. Understand the existing architecture.
2. Prefer existing project patterns over new abstractions.
3. Never refactor unrelated code.
4. Keep changes scoped to the requested phase.
5. Preserve backwards compatibility.
6. Run relevant tests after changes.
7. Run typecheck/lint when available.
8. Do not proceed to another implementation phase unless explicitly requested.

For Holiday Theme work:

Read:
docs/HOLIDAY_THEMES_PLAN.md
docs/HOLIDAY_THEMES_STATUS.md

before making changes.

Holiday visual effects must:
- preserve readability;
- never block interactions;
- remain responsive;
- support prefers-reduced-motion;
- avoid visual clutter;
- remain performant.

Holiday-specific visual implementations should be genuinely distinct rather
than recolored copies of a generic theme.