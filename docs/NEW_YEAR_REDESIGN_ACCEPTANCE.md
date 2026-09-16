> Historical record. Superseded visually by the September 17, 2026 screenshot request and [its implementation report](NEW_YEAR_SCREENSHOT_REBUILD.md).

# New Year — final visual acceptance

Phase 10 COMPLETE, verified again 2026-09-16. Recovery baseline: `7c28190`.
Art direction remains **Winter Atelier**, as specified in
[NEW_YEAR_REDESIGN_DESIGN.md](NEW_YEAR_REDESIGN_DESIGN.md).

## Rendered review

Two separate visual passes used fresh headless Chrome renders from the rebuilt
`cmd/holidayreview` server, production templates, generated palette/card CSS,
and embedded assets. No mockup replaced the actual site.

| View | Evidence and result |
| --- | --- |
| Desktop 1920 / laptop 1366 | Homepage, stage, header, open dropdown, scrolled footer: content/card hierarchy leads; seasonal objects stay peripheral. |
| Tablet 768 | Copy-first layout, smaller evergreen, one bauble, two bulbs; real mobile menu and submenu remain clear. |
| Narrow mobile 390 / 320 | Dedicated terminal foliage, one steady bulb, no baubles/snow; hat remains visible and attached; no horizontal overflow. |
| Navigation | Pointer opens mobile navigation; Enter opens submenu, Escape closes it. Sampled submenu controls and footer links pass hit tests. |
| Interior | Actual content template at 1920/1366/768/320: quiet edge art, no homepage scene or animations; readable article/sidebar. |
| Configured preview | Custom icon, background image, green card, ivory custom label and hidden title at 1920/1366/768/320 retain their configured output and clear hat/icon separation. |
| Reduced motion | All five homepage widths: zero running animations after menu transitions settle; complete static artwork remains. |
| Frozen animation | Second-pass stage screenshots at all five widths remain coherent without motion providing visual interest. |
| Effects off / no JavaScript | 1920/320: static hat and foliage retained, zero animations, no overflow. No-JS smoke uses effects off. |
| Forced colors | 1920/320: seasonal art hidden, no overflow or seasonal motion. Shared forced-color styling was not redesigned. |

### PASS 1 — major acceptance defects

No major New Year acceptance defect was found.

- **Santa hat:** the cuff visibly bears on the rounded upper-left rim. Its
  contact shade stays local, its crown bends left, and its pom remains outside
  the icon. Both fallback and configured icons remain clear.
- **Artwork:** overlapping needle masses create lush, irregular evergreen
  silhouettes. The visible arrangement has depth and concealed stems; it does
  not read as bare sticks, a triangle tree or a repeated procedural stamp.
  Porcelain and champagne baubles have deliberate offset heights, small caps,
  short attachments and partial foliage occlusion.
- **Composition:** headline, calls to action, transport card and balance lead.
  The space between the hat and low foliage stays open. No ornaments appear
  around service cards, article text or navigation controls.
- **Header/footer:** the header fragment stays in the outer gutter, away from
  controls; it disappears when the gutter cannot fit it. Measured footer art
  clearance is 24px desktop, 30px tablet and 34px narrow mobile.
- **Modernity and identity:** muted cranberry and natural greens, satin objects
  and tiny lights support the existing blue OTK interface. No new scene,
  clip-art motifs, saturated panels or conspicuous animation were introduced.
- **Mobile:** the complete small foliage asset, steady bulb and corner-worn hat
  form an intentional compact composition while preserving native content order.

### PASS 2 — fine polish

Inspected frozen stage screenshots, enlarged hat/foliage detail and native-size
views for spacing, scale, saturation, shadows, highlights and glow. Retained the
accepted values: cuff contact is soft, ceramic highlights are restrained, and
the local bulb shadow is 7px at 0.14 alpha. No observed defect justified changing
artwork, layout, pigments or glow. Still screenshots look finished at normal
viewing size without relying on snow or breathing lights.

## Cleanup and regression verification

Updated one stale pre-motion comment. Recovery audit caught an incorrect
proposed removal: the depth-specific snow durations (`19s` and `16.5s`) still
control particles 2 and 6, which have no nth-child duration override. Both
declarations are retained. Actual snow timing and appearance remain unchanged.

Reference audit: all six New Year SVG assets are used; no unreferenced `--ny-*`
property remains; the two keyframes implement separate snow/light effects.
No abandoned selector, experiment or obsolete responsive hack was found.
Required reduced-motion guards, mobile reductions and the 320px body fix remain.
Shared infrastructure, JavaScript, all artwork and other themes are unchanged.

Post-cleanup Chrome repeats the five-width home/menu/footer/reduced-motion
matrix successfully. No horizontal overflow or blocked sampled controls; all
seasonal assets load. Functional geometry matches with seasonal CSS omitted
except at exact 320, where omitting Phase 9's intentional body-width correction
restores the baseline scrollbar overflow/reflow.

Checks passed:

- `make check`: formatting, vet, all Go tests, including theme/service/handler,
  renderer/template and development preview regressions.
- `make test`: full suite with race detector.
- `make build`.
- `node --check internal/delivery/web/static/js/app.js`.
- Browser JavaScript interaction checks: pointer mobile toggle, Enter/Escape
  submenu behavior. No standalone JavaScript unit-test runner exists here.
- `git diff --check`.

Installed Go binaries were invoked directly through
`PATH=/snap/go/current/bin:$PATH`, using the temporary build cache. Local preview
and Chrome required sandbox escalation for localhost sockets. No production
settings or database records were modified.

## Evidence and limits

Recovery on 2026-09-16 preserved the uncommitted Phase 10 report and cleanup,
then repeated both passes against a newly built production-template server.
Fresh ephemeral evidence:

- `/tmp/ny10-results-recovery-pass1.json`: five-width homepage, navigation,
  footer, geometry and reduced-motion checks.
- `/tmp/ny10-results-recovery-interior.json` and
  `/tmp/ny10-results-recovery-preview.json`: four widths each.
- `/tmp/ny10-recovery-detail-pass2-*`: frozen scenes and enlarged artwork at
  all five widths; corrected viewport-bounded crops avoid a screenshot-only
  reflow caused by beyond-viewport capture near the mobile right edge.
- `/tmp/ny10-recovery-final-static.json`: effects-off/no-JS/forced colors.
- `/tmp/ny10-results-recovery-final.json`: final five-width regression.

Drivers: `/tmp/ny-phase10-browser.mjs`, `/tmp/ny-acceptance-detail.mjs`,
`/tmp/ny-acceptance-static.mjs`. Start with `go run ./cmd/holidayreview` and
visit `http://127.0.0.1:18086/new-year`; supported fixture query fields are
recorded in the redesign status. This report preserves findings when temporary
evidence expires.

Review used representative fixtures, not a live authenticated CMS session.
The deliberately conspicuous custom background image is a configuration
preservation fixture, not approved default card artwork. Physical mobile
hardware and native browser zoom were not exercised. Prior Phase 9 breakpoint
and six-interior-template coverage remains recorded in the status document;
this phase's fresh interior visual sample is the content page.

The previously recorded artwork budget exception remains: 71,971 SVG source
bytes including inline baubles, above the original 40KB target. All assets are
used; acceptance does not justify changing approved artwork to meet that target.
Motion remains bounded to twelve snow particles and two breathing bulbs, with
no holiday JavaScript, continuous DOM creation or animated filters/shadows.

**Final disposition:** Phase 10 COMPLETE. Commit
`fix: complete new year redesign acceptance`, then STOP.
