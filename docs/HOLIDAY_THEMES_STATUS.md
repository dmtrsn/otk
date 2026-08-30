# Holiday Themes implementation status

## Completed work

- Completed Phases 1–5. New Year and Spring now have separate public visual
  implementations; cross-theme hardening/documentation remains.
- Added Spring-specific sparse corner botanicals for the header and footer, a
  hero vine following the route geometry, and a small posy integrated with the
  transport-card edge. The composition does not reuse New Year placement or
  markup.
- Integrated the existing Spring palette and configured greeting shell with a
  warm botanical treatment while preserving text contrast and interaction.
- Applied the validated Spring options: `petal_count` renders a fixed 3–12
  localized-petal bound, intensity adjusts petal opacity, `petal_drift` controls
  gentle hero-only movement, and `botanical_growth` controls one-shot
  stem/leaf/bloom reveal.
- Effects-off output retains the complete static botanical composition.
  Breakpoints simplify secondary ornaments, reduced motion shows the final
  static state, and forced colors remove decorative layers.
- Added focused renderer/static coverage for Spring composition, option-driven
  output, effects-off behavior, global/home isolation, cross-theme isolation,
  motion fallback, pointer safety, and forced-colors handling.

## Important architecture decisions

- Spring uses the existing frontend plugin boundary: its registry entry loads
  one code-owned template that independently replaces the header/footer/home
  hooks. No shared Holiday Theme data contract or rendering architecture
  changed.
- All Spring artwork is theme-specific inline SVG/CSS. It adds no JavaScript,
  asset request, generic particle component, persisted presentation value, or
  new configuration field.
- Header, hero, and footer each have one `aria-hidden`/
  `data-holiday-decoration` root. Decorations are pointer-inert and clipped or
  positioned within bounded structural areas; petals remain localized to the
  hero.
- Growth is finite; only petal float repeats. Mobile density reductions are
  code-owned and do not mutate saved configuration.

## Relevant files

- Spring plugin registration: `internal/delivery/web/holiday_handlers.go`
- Spring hook implementations:
  `internal/delivery/web/templates/holiday/spring.gohtml`
- Visual, responsive, forced-colors, and motion rules:
  `internal/delivery/web/static/css/app.css`
- Renderer/static coverage: `internal/delivery/web/render_test.go`

## Tests executed

- `make check` (`gofmt`, `go vet ./...`, `go test ./...`) — passed.
- `make test` (`go test -race ./...`) — passed.
- `CGO_ENABLED=0 go build -trimpath -o /tmp/otk-site-spring ./cmd/server`
  — passed.
- Headless Chrome visual review: desktop 1440px, full-page/footer, tablet
  834px, exact 320px emulation, configured maximum 12 petals, and 1440px
  reduced motion. At 834px and 320px, measured document/body widths equal the
  viewport; reduced-motion emulation reported zero active animations.

## Known issues / constraints

- No known Spring visual defect remains. Browser captures and the preview
  harness were temporary acceptance artifacts and were not committed.
- PostgreSQL integration tests remain unavailable, unchanged from earlier
  phases.

## Exact next implementation phase

**Phase 6 — Cross-theme hardening and documentation only.** Run the complete
disabled/New Year/Spring automated and manual matrix, fix holiday-related
regressions only, document administrator usage and the code steps for adding a
holiday, and finalize production asset/performance review.
