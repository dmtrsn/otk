# New Year screenshot rebuild — 2026-09-17

The screenshot attached to the September 17 request is the sole visual reference.
Earlier `NEW_YEAR_REDESIGN_*` documents and previous entries in the holiday status
are historical. None of their accepted artwork or composition was retained.

## Implementation

The normal OTK hero, background/ring, typography, spacing, navigation, card,
balance chip, buttons, quick actions and footer remain the foundation. The
existing SSR plugin, activation, authorization, validation, greeting and palette
configuration remain in use. Other holiday implementations are unchanged.

New vector artwork consists of two different evergreen clusters with berries and
small snow deposits; a separately drawn compact cluster without berries; an
irregular card-edge snow cap; one folded red Santa hat attached to the existing
icon square; two cream/red parcels and a pine cone; a hanging right-edge garland
with warm lights; and one small footer branch. All artwork is presentational,
pointer-inert and excluded from accessibility output. Foliage and gifts sit below
the real card, including configurable labels. There is no holiday JavaScript,
snowfall, particle DOM, background illustration or animation.

The New Year default palette now matches OTK. Migration 021 upgrades only the
exact untouched previous default; custom palettes, greetings, saved effect
options and activation remain intact. Theme-aware palette generation expands
native OTK shades only for New Year's default field values. Explicit custom
values continue through the existing validated CSS generator. Admin help now
accurately states that saved snow/twinkle options do not animate this design.

## Responsive composition

| Width | Treatment |
| --- | --- |
| Large desktop | Two full asymmetric fir clusters, two gifts, one cone, snow and hat; horizontal garland confined to the spare right header gutter. |
| Desktop/laptop | Narrower branch spread and gift sizes below 1180 px; compact header corner at 1360–1559 px, no header art when the gutter is too small. |
| Stacked tablet, ≤980 px | Branches reposition around the native 410 px card, smaller gifts, no cone; header stays clear for navigation. |
| Compact tablet/mobile, ≤760 px | Dedicated low fir asset, no right branch/berries, smaller gifts and shorter hat overhang. |
| Mobile, ≤520 px | One small gift below the card, left of the balance chip; thin snow and one low fir cluster; native card and stage dimensions. |
| Narrow mobile, ≤360 px | Smaller parcel and independently positioned compact foliage; no extra stage height or horizontal clipping workaround. |

## File inventory

Added:

- `internal/delivery/web/static/img/holiday/new-year/card-snow.svg`
- `internal/delivery/web/static/img/holiday/new-year/fir-left.svg`
- `internal/delivery/web/static/img/holiday/new-year/fir-right.svg`
- `internal/delivery/web/static/img/holiday/new-year/fir-compact.svg`
- `internal/delivery/web/static/img/holiday/new-year/pine-cone.svg`
- `internal/platform/database/migrations/021_new_year_otk_palette.sql`
- This report.

Replaced artwork at existing paths:

- `header-garland.svg`, `header-corner-compact.svg`, `footer-bough.svg`,
  `santa-hat.svg`, `gift-ivory.svg`, `gift-parcel.svg` in the New Year asset directory.

Removed:

- `evergreen-bough.svg`, `evergreen-tip.svg`, `footer-bough-compact.svg`,
  `section-frost.svg`, `winter-crystal.svg` in that directory.
- Old snow-particle view/helper, snowfall/twinkle keyframes, crystal/background
  plane, connecting light strand, baubles, section frost and their CSS/markup.

Changed integration, verification and documentation:

- `internal/delivery/web/static/css/new-year-{composition,garlands,hat}.css`
- `internal/delivery/web/templates/holiday/new-year-{composition,garlands}.gohtml`
- `internal/delivery/web/templates/{home,layout,transport-card-visual,admin-holiday-themes}.gohtml`
- `internal/delivery/web/{render,render_test,holiday_handlers,holiday_handlers_test}.go`
- `internal/core/service/{holiday_themes,holiday_themes_test}.go`
- `cmd/holidayreview/{main,main_test}.go`
- `docs/HOLIDAY_THEMES_STATUS.md` and historical notices in the four old
  `NEW_YEAR_REDESIGN_*` documents.

`app.css`, public header/footer markup, production JavaScript, card configuration,
other holiday templates and other holiday defaults were not changed.

## Verification

- `make check`: formatting, Go vet and all Go tests passed.
- `make test`: all tests passed with the race detector.
- `make build`: production embedded binary built successfully.
- `node --check internal/delivery/web/static/js/app.js` and `git diff --check`: passed.
- Renderer coverage checks theme isolation, configurable card/icon preservation,
  hat/snow anchors, static effects, greeting/preview/interior behavior, navigation,
  retired assets and valid embedded references. Palette tests protect custom
  values and other themes.
- All 11 SVGs parse, with no scripts, external references or raster embeddings.
  Total source asset size is 168,883 bytes (about 55 KB with gzip; compression
  depends on the deployment).

Browser review uses `cmd/holidayreview` and actual production templates, embedded
assets, configuration defaults and palette/card CSS generators. Responsive
screenshots and audit results are captured under `/tmp/otk-christmas-*`.

Final Chrome matrix: **1920, 1440, 1280, 1024, 980, 768, 520, 390 and 320 px**.
Every width passed horizontal-overflow, visible gift/hat bounds, loaded assets,
pointer safety, card-snow clearance, dropdown open/Escape close, mobile-menu,
cookie dismissal, quick-action hit targets and footer-link checks. Normal and
reduced-motion modes both reported zero running animations. Screenshots of the
actual hero/stage, menus and footer were inspected during the passes. Review
found and corrected gift clipping at 1280 px and a gift crossing a card label at
1024 px; parcels now always sit behind the card.

The layout comparison with decorative layers disabled was identical at 390 px
and above. At a 320 px window with a classic scrollbar, the pre-existing
New-Year-only `min-width: 0` safeguard is retained to avoid the base body's
320 px minimum overflowing the available 305 px; no new stage spacing was added.

Additional custom-content review covered admin/account controls, a longer brand
with configured logo, seven navigation items, a multiline greeting, custom card
background/image/icon and a hidden title at desktop, tablet and narrow mobile.
Controls remained reachable, configured artwork was preserved, and decoration
stayed outside visible card text. The review harness includes reproducible
`user=admin`, `branding=long`, `menu=full`, `card=custom`, `image=on` and greeting
query variants. Server-side tests cover all six interior page templates and
neutral administrator/card-preview output.

## Limits

This is custom vector artwork, so its texture is cleaner than the photographic
reference. The reference's configured branding, card imagery and copy are not
substituted for the site's current administrator content. Header art is hidden
where no safe outer gutter exists. Optional configured greetings still render.
No PostgreSQL instance was used to exercise migration 021 against live data;
Go database package tests pass. No commit or deployment was made.
