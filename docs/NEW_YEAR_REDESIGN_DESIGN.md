> Historical record. Superseded visually by the September 17, 2026 screenshot request and [its implementation report](NEW_YEAR_SCREENSHOT_REBUILD.md).

# New Year redesign — authoritative visual specification

Phase 1 decision, 2026-09-15. Art direction: **Winter Atelier**.

This is the visual authority for Phases 2–10 of
[the redesign plan](NEW_YEAR_REDESIGN_PLAN.md). The plan controls phase scope;
this document controls appearance. Historical New Year descriptions, assets,
palettes, and screenshots carry no design authority. No production artwork,
CSS, template behavior, configuration, or migration is implemented in Phase 1.
Later sessions must follow these decisions rather than reopen the art direction.

## Evidence and real integration map

Repository baseline: `42ad315`; initial worktree, unstaged diff, and staged diff
were clean. Read `AGENTS.md`, both redesign workflow documents, and the Holiday
Theme architecture/status documents. Historical visual descriptions encountered
in recovery are not design inputs. Existing New Year artwork was not rendered
or used as inspiration; structural inspection of shared files establishes only
ownership and integration boundaries.

Primary implementation references:

- `internal/delivery/web/templates/layout.gohtml`: global header, optional
  greeting before page content, footer, cookie notice, stylesheet order.
- `internal/delivery/web/templates/partials.gohtml`: actual logo/brand,
  configurable menu, dropdowns, account controls, and footer columns.
- `internal/delivery/web/templates/home.gohtml`: copy and actions followed by
  `.hero-visual.transport-card-stage`; four quick actions overlap the hero's
  lower boundary; products, statistics, news, FAQ, and support follow.
- `internal/delivery/web/templates/transport-card-visual.gohtml`: route rings,
  configured card, balance chip, fixed outer `.bus-chip`, uploaded inner icon
  or fallback bus symbol, and a separate holiday decoration hook/flag.
- `internal/delivery/web/static/css/app.css`: actual layout and responsive rules.
- `internal/delivery/web/templates/content.gohtml`: breadcrumbs/title/lead,
  article and help sidebar; also inspected public page template inventory.
- `internal/delivery/web/render.go` and `templates/holiday/hooks.gohtml`:
  server-rendered theme variants with header/footer/home hooks.
- `templates/holiday/spring.gohtml`, `templates/holiday/knowledge-day.gohtml`,
  and their scoped CSS: integration references only. They demonstrate bounded
  edge decoration, stage anchoring, responsive reductions, and content stacking.
  Their art and direct card styling are not patterns to copy.
- `templates/admin-holiday-themes.gohtml`: saved settings, theme selection,
  palette/greeting/effect controls, and an **Открыть сайт** link. There is no
  live Holiday Theme iframe or unsaved visual preview in this form.
- `cmd/holidayreview/main.go`: development preview uses the production renderer
  and embedded assets with fixture data. This is separate from the production
  server and from the administrator's transport-card preview.

### Rendered inspection, not an invented mockup

Headless Chrome inspected the production-rendered neutral homepage at 1440,
980, and exact 320 CSS px; Spring (`spring`, corresponding to the requested
«День весны») at 1440 and 760; Knowledge Day at 1440 with an open dropdown and
520; and the neutral `content` template at 1440. Full desktop captures included
the real footer. The exact-320 capture included the open baseline mobile menu.
The interior fixture was rendered through `web.NewRenderer`, with sample text
and no navigation records; its empty menu is a fixture limitation.

Observed anchors, in CSS px (untransformed sizes unless stated):

| Element | Actual constraint |
| --- | --- |
| Content container | Maximum 1240; desktop gutters 20, small-screen gutters 14 |
| Header | Sticky, global z-index 100; 30px utility bar + 78px main row + border |
| Logo | Default 44px mark and OTK name/subtitle; configurable image may be up to 104px wide; compact branding at small widths |
| Desktop hero | Two columns, 80px gap; gap becomes 32px at 1180 |
| Stage | 390px minimum height; at 1440 fixture about 556px wide |
| Card | Top 45, left 45; width up to 410, height 245; existing rotation remains |
| Icon square | 72 × 72, top 5, right 35, radius 20, rotation +7 degrees |
| Inner uploaded icon | Contained in central 58%, inset 21%; fallback SVG has its own size |
| Balance chip | Right 0, bottom 28, minimum width 205; must remain readable |
| At 980 and below | Utility bar hidden, 70px header row, mobile menu; hero stacks copy then centered stage up to 580px wide |
| At 760 and below | Stage height 325; card left 15, width stage minus 40, height 205; square right 5; balance bottom 5 |
| At 520 and below | Stage height 285; card top 35, height 180; square 55 × 55; balance minimum width 180; actions stack |
| Footer | Four columns above 980, then three, two at 760, one at 520; existing upper padding supplies a quiet decorative margin |

All sampled homepage widths reported no horizontal overflow. The Spring 1440
fixture reported one covered quick-action center while the cookie notice was
visible; the capture shows the notice in that region. This is not evidence of
a holiday pointer defect or permission to modify Spring. Later hit tests must
identify the covering element and test cookie-visible and cookie-dismissed
states separately. The baseline exact-320 open menu rendered as a narrow
centered panel; do not assume a full-width panel or redesign shared navigation.

Evidence files were captured under `/tmp/ny-phase1-*` (screenshots and
`ny-phase1-evidence.json`); they are session-local, not durable dependencies.
These observations and source references are the durable record. The harness
has empty product/news/FAQ fixtures; database-backed content, saved custom
branding/card variants, and production administrator access were not visually
validated. Phase 1 is design research, not acceptance of future New Year art.

## 1. Design concept

**Winter Atelier:** OTK's familiar blue transport interface in soft winter
daylight, with a small arrangement of natural evergreen, satin ceramic objects,
and warm miniature lights. The tactile detail feels carefully made: supple
fabric, clustered needles, porcelain, brushed metal. Use restrained dimensional
vector illustration with soft local shading and precise silhouettes.

The page stays light, clean, contemporary, and recognizably OTK. Typography,
logo, card identity, navigation, and service actions lead. The seasonal story
is a thoughtfully dressed everyday journey. No replacement scenery, shop-window
stage, new slogan, invented transport map, or full-screen winter landscape.

## 2. Palette

These are the target default roles; saved administrator palettes remain
trusted only through existing validation and remain authoritative. Fixed
illustration pigments do not override configurable content or card colors.

| Role | Exact color | Use |
| --- | --- | --- |
| Base surface | `#FFFFFF` | Panels, navigation row, readable negative space |
| Winter base | `#F4F7F6` | Hero field, gently warmed winter white |
| OTK primary | `#0B6AA9` | Existing OTK blue identity, links and primary actions |
| OTK dark | `#083D68` | Utility bar, headings/brand token where applicable |
| Text | `#172B3A` | Body copy and configured text token |
| Footer base | `#092F4C` | Familiar OTK dark footer |
| Winter/cool accent | `#9DB9C7` | Quiet frost edges and small reflected highlights |
| Soft cool field | `#E5EFF2` | Soft accent background; no extra floating halo |
| Evergreen | `#35594C` | Main needle masses |
| Evergreen depth / tip | `#243F37` / `#779184` | Small shadow pockets / occasional lit tips |
| Warm light | `#FFE6BC` | Tiny ivory-amber luminous core |
| Light socket / metal | `#9A825D` | Small brushed champagne hardware |
| Ornament | `#F0EBDF` / `#B5A386` | One porcelain bauble, one muted champagne bauble |
| Santa hat | `#A44751` | Muted cranberry fabric; the only notable red object |
| Hat shade / highlight | `#773740` / `#BF7377` | One fold shadow and restrained fabric highlight |
| Hat trim | `#FFF9ED` / `#DDDCD3` | Warm ivory with small contact shading |
| Snow | `#FFFFFF` / `#C6D8DF` | White on foliage, cool edge on light backgrounds |

Default palette-field mapping: Primary → OTK primary; PrimaryDark → OTK dark;
Accent → `#9A825D`; AccentSoft → soft cool field; HeroBackground → winter base;
FooterBackground → footer base; Surface → base surface; Text → text.
Warm metal and frost are decorative pigments, never low-contrast body text.
At least 85% of the visible first screen should read as normal UI and quiet
surface; red remains confined to the hat. No broad red/green panels.

Later palette work must pass every existing service contrast pair, including
retained white panels and footer secondary text. Do not overwrite saved custom
palettes, labels, uploads, greetings, or card backgrounds to match this table.

## 3. Homepage composition

The functional focal point remains the headline/actions and the actual OTK
card. The **primary seasonal focal detail** is the hat worn by the small square
at the stage's upper right. Its color and physical contact supply recognition
without a second hero illustration.

The **secondary group** is a low evergreen arrangement emerging from behind the
card's lower-left perimeter, horizontally weighted, with two small ornaments
inside that group. Target desktop footprint: 160–190px wide, 85–105px high,
within the stage's leftmost 40%, approximately y=245–350 in the 390px stage.
These are artwork envelopes, not viewport coordinates. Keep the visible tips
below/left of the card silhouette, not over its labels. Stop before the balance
chip and at least 24px above the stage bottom. Reduce the group if the actual
rotated card leaves insufficient room; do not move the card to make art fit.

Negative space is intentional: no motifs in `.hero-copy`, the column gap,
actions, security note, greeting text, or quick-action strip. Leave the space
between the hat and the low branch group open. Do not fill it with crystals,
floating ornaments, oversized glow circles, or a tree.

Layer order, back to front:

1. Quiet winter field and the existing route context; no additional large ring.
2. Sparse stage-local snow and low foliage behind the card.
3. Existing card at its normal layer; square and balance chip at theirs.
4. Hat over the square's rim only. No seasonal foreground layer over content.

Do not establish a decorative ancestor stacking context that lifts the whole
home hook over the card. Preserve the current card/square/balance ordering
(2/3/4 in the base CSS); foliage must remain below the card.

## 4. Santa hat: the square wears it

Attach a newly drawn hat to the square's **upper-left corner**, with the crown
and drooping tip leaning left, toward the stage interior. This keeps the tip
away from the page's tight right edge on mobile. The square itself does not
move, resize beyond its existing breakpoints, or gain another rotation.

Use the square's local coordinate system, before its existing +7-degree
rotation. Let its side be S:

- Target hat envelope: approximately x=-0.20S to 0.70S, y=-0.58S to 0.13S.
  This gives about 65 × 51px at S=72 and 50 × 39px at S=55.
- Seat the trim along the upper-left rounded rim, with a continuous contact
  section around x=0.25S–0.60S at the square's top edge. Curved trim follows
  the corner and dips no more than 0.13S onto the face.
- No transparent gap is allowed between trim and rim. A narrow, soft contact
  shadow immediately beneath the trim establishes weight; no floating shadow.
- The crown rises above the square and bends left about 20–30 degrees relative
  to its local upright. A fabric fold supports the bend. The pom falls outside
  the upper-left side; it must not hang across the icon or card text.
- The majority of the hat lies outside the square. The brim grips the corner;
  it is not a centered cap stretched across the whole top edge.
- Protect the central icon area (at least x/y=18%–82%). Keep uploaded icon
  geometry, clipping, object-fit, opacity, color, visibility, and fallback
  behavior untouched. Never incorporate the icon into hat artwork.

A decoration sibling anchored to a geometry-matched wrapper, or a separate
hat layer with an independently preserved icon clip, can solve overflow later.
Do not simply unclip administrator imagery to expose the hat. Do not rely on
global `.bus-chip svg` sizing for the hat. Structural choice belongs to Phase 3;
the visible contact and protected icon area are mandatory acceptance criteria.

No hat animation. Inspect isolated crops at 72px and 55px square sizes, both
with uploaded icons and fallback, then in the full hero. The attachment must
read immediately at exact 320px without zooming.

## 5. Evergreen/tree strategy

Choose **branch composition**, with neither full nor partial tree. The card
already fills the right column and mobile stage; a tall silhouette would compete
with the hat and become cramped behind the square/balance chip.

Create one original, low, asymmetric arrangement of two connected boughs with
different lengths and bends. Needles form overlapping, irregular tapered fans
around mostly concealed stems. Use three depth values, some gaps between fans,
and uneven tapered tips. It must read as evergreen at normal browser scale,
not as skeletal lines, feather shapes, or a mirrored fern.

No repeated branch stamp along a spine. Needle details may be economical, but
visible bough silhouettes must be individually composed. Add at most three
short snow deposits on upward-facing needle masses. No snowbank or tree topper.

## 6. Ornament strategy

Two baubles belong on desktop, both within the low evergreen group: a 22–26px
porcelain sphere and a 14–18px champagne sphere. Offset their heights and allow
one partial foliage overlap. Each has a believable small cap and short thread
attached to a bough; no unsupported floating objects.

Use a satin highlight and restrained lower shading, with one consistent light
source from above-left. No mirrored chrome, sparkle stars, ribbon bows, gifts,
berries, pinecones, dates, lettering, or extra ornament clusters. On mobile keep
one small porcelain bauble at most; at 520 and below remove both.

## 7. Header: the real safe zone

The utility bar contains regional text and a hotline; the main row contains
branding, navigation, submenu controls, and account access. **Neither row is a
decorative canvas.** Configurable branding and menus mean there is no guaranteed
free gap between those elements.

At widths above 1180 only, use a short horizontal evergreen-and-light garland
fragment at the **lower outer-right edge of `.site-header`**, outside the main
row. Limit it to 120–150px wide and 14px high, extending down from the header's
bottom edge; keep it inside the viewport's outer gutter and out of the central
content container. Preserve at least 8px clearance from any text/focus bound.
Unlike the reference themes, do not let this fragment rise into account space.

This is an edge fragment with two miniature shaped bulbs, not a full-width
swag. If the outer gutter cannot contain it, hide it. At 1180 and below the
header fragment disappears, including all mobile-menu widths. Header height,
logo artwork, and menu positions stay unchanged.

Place the fragment below header controls/dropdowns in local stacking order.
The decorative wrapper may clip itself; never put `overflow:hidden` on the
whole header to contain art, because it would clip dropdowns. Keep the skip
link and keyboard focus above it. A hidden/long greeting cannot be its anchor:
check the no-greeting case against the actual hero and interior breadcrumb area.

## 8. Footer

Use a separately drawn, flatter bough fragment in the existing upper padding of
`.site-footer`, aligned with the container's left edge. Desktop envelope:
160 × 28px, top 12px; footer content begins below it. Two static warm bulbs,
no baubles, no hat, no falling snow. The silhouette is related to the hero's
needle language, not a scaled duplicate of its composition.

At 980 and below reduce to 112 × 22px and one bulb; at 520 and below to
88 × 18px. Preserve at least 16px to the brand/content bounds; if text metrics
consume that space, omit the fragment. Do not decorate the copyright/privacy
row, contacts, support strip, or column headings. Do not add footer height for
art or put foliage behind text. Interior pages use the quieter variant below.

## 9. Snow

Snow is atmospheric, **confined to `.hero-visual`**, behind all card content,
never fixed across the viewport. No falling snow over header, greeting, hero
copy, quick actions, footer, or interior-page reading areas.

Target default: eight moving pieces on desktop, with a hard visible ceiling of
12. Respect configured density as an upper bound, including zero, and the
existing effects/intensity contract; responsive caps may reduce it further.
Use low intensity cap 6, medium cap 12, without changing the stored schema.

Depth distribution: approximately two-thirds distant specks, 1–2px at opacity
0.12–0.22; the remainder soft irregular near flakes, 3–4px at 0.22–0.38. No giant
foreground flakes, uniformly spaced dots, or new crystal focal objects.
Travel mostly down, with 8–20px lateral drift over 16–24 seconds and staggered
starts. Use bounded transforms/opacity, no scale pulse or rapid rotation.

Static presentation consists of the bough's small snow deposits. When effects
are off or reduced motion is requested, omit moving snow instead of freezing
particles over the card. No continuous node creation, canvas, or holiday JS loop.

## 10. Lighting

Micro-lights are small physical bulbs with an ivory core, a muted metal socket,
and a short visible attachment to foliage. Hero: three bulbs; header: two;
footer: two. Desktop total maximum seven, regardless of snow intensity. Bulbs
are roughly 2 × 4px, with a local warm halo no wider than 10px and opacity no
higher than 0.16. The evergreen remains visible around them.

Header/footer bulbs stay static. Only two hero bulbs may gently vary opacity
from 0.80 to 1 over 10–14 seconds, out of phase, when both effects and the
existing light-twinkle option permit it. No on/off blinking, traveling chase,
whole-branch glow, animated blur, or animation of the hat/baubles/foliage.

## 11. Desktop hierarchy

| Priority | Objects | Rule |
| --- | --- | --- |
| Functional primary | OTK brand, headline, actions, card/balance information | Always clearest and fully legible |
| Seasonal primary | One corner-worn hat | Only concentrated cranberry accent |
| Seasonal secondary | One low bough group, two small baubles | Below/behind card, less contrast than hat |
| Peripheral | Short header fragment, quieter footer fragment | Never become competing illustrations |
| Atmospheric | Sparse snow, three hero micro-lights | Notice after the content and physical objects |

No ornaments on individual product cards, stats, news, FAQ, help or account
controls. The design is complete with effects disabled.

## 12. Mobile composition

Follow existing breakpoints rather than adding new layout breakpoints.

| Width | Required composition |
| --- | --- |
| Above 1180 | Full bounded hero group; header fragment only if gutter fits; quiet footer |
| 981–1180 | Header art removed; bough width at most 160; retain hat and two baubles only if clear of the card/balance |
| 761–980 | Copy then existing centered stage; bough at most 140 × 80; one bauble; at most 6 snow pieces; two hero bulbs |
| 521–760 | 325px stage; bough at most 105 × 65 near its lower-left, below card; one bauble only if unobscured; at most 4 snow pieces; one static hero bulb |
| 320–520 | 285px stage, 55px square; full readable hat; one short 72 × 40 bough tip at lower-left, no baubles or moving snow; one static hero bulb |

For the smallest stage, target bough envelope x=0–72, y=225–265, below the
rotated card and left of the balance chip. Keep the hat attached in square-local
coordinates, never positioned against viewport width. At every width, shrink
or remove secondary foliage if the real card's rotated bounds invade its
visible envelope. Do not move or shrink the fixed square, card, or icon.

Keep existing copy-first order, stacked action buttons, greeting wrapping,
mobile navigation, and footer reflow. No additional seasonal vertical spacer,
horizontal scrollbar, or clipped hat. At 320px prioritize hat/contact and icon
legibility over foliage details. Review breakpoint boundaries ±1px and 200%
zoom, including menu-open and multiline greeting states.

## 13. Interior pages

Interior pages receive the validated palette, existing optional greeting, and
at most the small static desktop header fragment. Footer uses the 112 × 22px
one-bulb variant on desktop and 88 × 18px on small screens. No hero group,
hat, baubles, falling snow, or twinkling on interior pages.

Keep `.page-hero` breadcrumbs, title, lead, prose, help sidebar, card/tariff
lists, forms, account information, and documents unadorned. Do not add a
transport-card stage to pages which lack one. The common greeting remains plain
administrator-owned text, with no new artwork behind it. Admin pages and the
standalone transport-card configuration preview remain neutral.

## 14. Reduced motion, accessibility, performance, and preview

- `prefers-reduced-motion: reduce`: no holiday animations/transitions or falling
  pieces; preserve hat, foliage, static deposits and steady bulbs. Do not reset
  placement transforms when stopping animation.
- Effects disabled: complete static design; density zero removes snow;
  light-twinkle disabled leaves bulbs steady. Controls must retain their existing
  semantics. Low/medium never means a different, busier composition.
- All decorative roots/descendants are pointer-inert, hidden from assistive
  technology, and non-focusable. Keep text selectable and focus rings clear.
- Forced colors hides seasonal art and preserves the system-readable UI.
- Text and control contrast must meet existing validation and 4.5:1 normal-text,
  3:1 large-text/UI targets. Do not apply opacity to content ancestors.
- Preserve no-JS SSR identity and static art. The existing JS-dependent mobile
  menu is a baseline limitation, not a reason to add holiday JavaScript.
- Prefer code-owned compact vector assets through the embedded asset pipeline;
  no raster generation is required. Draw purpose-built hat, hero bough,
  header fragment, and footer fragment; reuse pigments, not visible stamp art.
  No external assets, full-screen filters, animated shadows, layout animation,
  unbounded DOM, or requests that delay core content. Target combined new vector
  source at most 40KB uncompressed and at most 12 moving snow nodes.
- Keep existing theme registry, generated same-origin palette CSS, CSP,
  persistence, failure fallback, administrator authority, and other themes.
- Preview must render the same assets and hooks as the real homepage. The
  existing development harness's hard-coded palette/options must be reconciled
  in the appropriate later phase; it is not the source of the new defaults.
  Use real page templates for interior checks, not a fabricated hero mockup.
- The admin **Открыть сайт** workflow reflects saved active settings, not
  unsaved edits or merely the selected configuration. Preserve that distinction;
  do not introduce an iframe/editor redesign as part of this work.

## 15. Anti-goals

Explicitly prohibited:

- CSS triangle tree, or any full/partial tree competing with the card.
- Foliage made of sticks, bare branch skeletons, repeated branch stamps.
- Dot-only garland, equal-spacing bulb necklaces, full-width festive borders.
- Clip-art or emoji appearance, heavy cartoon outlines, plastic toy shading.
- Excessive particles, giant flakes, snow on navigation or reading surfaces.
- Navigation obstruction, decoration over logos, controls, focus or greetings.
- Excessive glow, full-scene bloom, neon greens, saturated red/green overload.
- Random decoration everywhere, extra gifts/stars/berries/ribbons/characters.
- Floating or centered hat; trim detached from the square; hat over inner icon.
- Editing administrator content, moving the square, or restyling the card to
  compensate for art which does not fit.
- Copying current New Year visuals, or copying Spring/Knowledge Day artwork.

## Later-phase handoff and acceptance

Phase 2 identifies and removes/isolates obsolete New Year-only markup, CSS,
asset links and obsolete focused assertions. The structural inventory includes
`templates/holiday/new-year.gohtml`, `static/css/new-year.css`, the conditional
stylesheet link in `layout.gohtml`, and the New Year-only decoration inside the
shared transport-card template. Inspect dependencies before removal; do not
remove shared hooks, the icon/card contract, registry, saved configuration,
non-New-Year rules, or unrelated tests. Phase 2 must not draw replacement art.

Phase 3 implements only the new hat and its safe attachment. Phases 4–8 build
composition, distinct boughs, ornaments, header/footer fragments, then bounded
motion in the plan's order. Phase 9 reconciles responsive/interior/preview
behavior; Phase 10 performs final acceptance. No phase is implicitly authorized
by this brief.

Acceptance for later implementation:

1. At 1440/1366 the OTK headline/actions/card lead; hat reads as worn and the
   secondary arrangement is low, coherent, and visibly subordinate.
2. At 1180/980/760/520/320 and boundaries ±1px, no artwork covers text, icon,
   balance, controls, focus, or creates overflow. Square/card geometry matches
   the unthemed baseline. Check full pages and isolated hat crops.
3. Real open desktop dropdown and mobile menu remain readable and operable;
   test pointer and keyboard, cookie visible/dismissed, scroll and sticky header.
4. Empty/160-character title/500-character multiline greeting, long navigation,
   configured branding, logged-in header, uploaded icon and fallback, custom
   card colors/backgrounds/hidden labels, and custom valid palettes remain safe.
5. Static effects-off, density-zero, low/medium, reduced motion, forced colors,
   no-JS and 200% zoom variants meet this document without content regression.
6. Interior article, forms, lists and account pages remain quiet; admin and
   standalone card preview stay neutral; development preview matches public art.
7. Other themes and disabled rendering are unchanged. Run relevant regression
   tests, `make check`, implementation-phase checks required by the plan, and
   `git diff --check`. Capture actual visual evidence before claiming completion.

**Phase 1 exit:** visual decisions recorded; no production design implemented.
Phase 2 remains **NOT STARTED** until explicitly requested.


## Phase 4 composition implementation / handoff

Implemented against the real production-rendered homepage, 2026-09-15.
The accepted Phase 3 hat SVG, attachment stylesheet, square and icon template
are unchanged. This section records placement; it does not authorize Phase 5.

- `.hero.new-year-home` owns the composition tokens. Field aliases inherit
  the validated palette; fallback winter base is `#F4F7F6`. Existing routes use
  cool `#9DB9C7` at 0.45 opacity. The broad background halo/ring is removed.
  Saved palette/default reconciliation remains a later-phase responsibility.
- Existing `.hero-visual` is the coordinate origin. The empty home-hook root
  fills it without establishing a stacking context. Its atmosphere child fills
  and clips to the stage at z=0; no snow is instantiated. Existing routes and
  the bounded bough slot are z=1, below the unchanged card/square/balance 2/3/4.
- The bough slot is the only future secondary object group. Ornaments will
  attach within that group after foliage exists; no independent floating
  ornament anchors or foreground canvas are created. The hat remains the only
  foreground art, anchored to the square's upper-left rim by Phase 3 geometry.

| Existing breakpoint | Stage height | Bough origin (x,y) | Maximum envelope | Bottom clearance |
| --- | --- | --- | --- | --- |
| >1180 | 390 | 0,250 | 180×100 | 40 |
| 981–1180 | 390 | 0,250 | 160×100 | 40 |
| 761–980 | 390 | 0,270 | 140×80 | 40 |
| 521–760 | 325 | 0,236 | 105×65 | 24 |
| 320–520 | 285 | 0,225 | 72×40 | 20 |

All coordinates are stage-local CSS pixels. Width is additionally capped at
40% of the stage and at stage width minus the native balance minimum width
(205px, 180px at ≤520) minus 16px clearance. At exact 320 the measured balance
gap is 40px. The card occludes the group's upper-right part on larger stages;
later foliage must use the visible left/bottom area. The envelope itself is
empty and invisible; temporary browser debug rectangles are not shipped.

Spacing/hierarchy intentionally keeps the existing 80px desktop column gap,
32px gap at ≤1180, native hero padding, copy/action/note spacing and quick-action
overlap (40px desktop, 25px at ≤760). No seasonal vertical spacer, content
reordering, typography change, header/footer anchor or decoration is added.
Keep the copy column, greeting, hat-to-bough interval, quick actions and every
following content section free of new seasonal objects.

Chrome passes inspected desktop composition, negative space and responsive
placement; measured functional bounds were identical with composition CSS
on/off across 18 widths from 1920 to exact 320. This validates the empty
composition envelopes, not final foliage silhouettes or later-phase artwork.
With classic scrollbars, a 320px outer viewport leaves 305px client width; the
shared 320px body minimum causes the same 15px scroll range on neutral and themed
pages. Composition introduces no additional overflow; see status limitations.
