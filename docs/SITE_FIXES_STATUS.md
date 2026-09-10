# Site fixes and CMS improvements: status

## Baseline

- Current branch: `main`
- Baseline commit: `e16179e810ba9997ee068ee9faf3084fe744e26b` (`feat: fix themes`)
- Working tree before preparation: clean.
- Baseline checks: passed outside the sandbox with the installed Snap Go toolchain:
  - `make check` — passed (`gofmt` check, `go vet ./...`, `go test ./...`)
  - `make test` — passed (`go test -race ./...`)
  - `make build` — passed (`CGO_ENABLED=0 go build ... ./cmd/server`)
- Pre-existing failures: none in the application. The first sandboxed check could not start Go because Snap's `snap-confine` lacks a sandbox capability; the same commands passed when rerun with approved execution permission.

## Phase status

- Completed phases: Phase 1 — shared rich-text editor improvements; Phase 2 — transport-card and tariff CMS improvements; Phase 3 — administrator user-creation UX; Phase 4 — administrator user deletion; Phase 5 — global site-settings foundation and logo branding; Phase 6 — contact/support settings and office map; Phase 7 — administrator-controlled footer content; Phase 8 — fiscalization and public banking-card compliance; final acceptance review; post-acceptance navigation fixes; post-acceptance managed header navigation Phases 1–2; post-acceptance administrator UI polish; managed catalog reference lists; focused admin/header visual correction; administrator Users search, pagination, and deleted-user separation; administrator Audit / Action Log date filtering, sorting, and pagination; focused Site Settings autofocus and transparent-logo handling; focused final acceptance review of the post-acceptance administrator improvements; post-acceptance homepage transport-card customization; focused acceptance review of the latest post-acceptance changes.
- Current phase: the focused acceptance review of the homepage transport card, shared admin shell, and saved-content Preview is complete. Authenticated transport-card/account semantics and normal public publication rules remain unchanged.
- Phase 1 commits: `feat: improve shared rich text editor`; `feat: add exact rich text image dimensions`; `fix: correct rich text image sizing controls`.
- Phase 2 commit: `feat: enhance card and tariff editing`.
- Phase 3 commit: `fix: improve admin user creation errors`.
- Phase 4 commit: `feat: add safe user deletion`.
- Administrator Users improvement commit: `feat: improve admin user management`.
- Phase 5 commit: `feat: add site branding settings`.
- Phase 5 regression fix: `fix: repair site settings page`.
- Phase 6 commit: `feat: make contacts and office map configurable`.
- Phase 7 commit: `feat: make footer content configurable`.
- Phase 7 follow-up commit: `feat: make site brand name configurable`.
- Phase 8 commit: `fix: expose fiscalization and banking card section`.
- Homepage transport-card customization commit: `feat: add homepage transport card customization`.
- Focused latest-changes acceptance review commit: `fix: complete homepage and admin UX acceptance review`.
- Managed header navigation Phase 1 commit: `feat: add independent managed navigation`.
- Managed header navigation Phase 2 commit: `feat: use managed public header navigation`.
- Product functionality implemented in this phase:
  - News and generic CMS pages now use one reusable editor template partial and browser initializer.
  - The link dialog accepts independent visible text and URL, preserves selected text as the initial visible label, supports the existing internal/HTTPS/http/mailto/tel link rules, and offers safe `_blank` links with `noopener noreferrer`.
  - The image dialog accepts an image URL/path, optional alt text, and either a responsive percentage (25%, 50%, 75%, or 100%) or a validated exact pixel width/height. Existing selected images can be edited in place, with their stored sizing loaded into the matching mode.
  - Exact dimensions have optional aspect-ratio preservation when natural image dimensions are available. The helper text reflects whether automatic proportional updates are currently possible, and its checkbox/helper spacing follows the admin form layout.
  - Editor controls are explicitly non-submitting and their dialog fields do not participate in the surrounding admin form's native validation; page and news Save actions remain available.
  - Card and tariff descriptions now use that same shared editor in the catalog form. They are sanitized by the catalog service before persistence and sanitized again by the public content service before safe HTML rendering, so pre-existing plain text remains legible and out-of-band unsafe HTML cannot reach a public template.
  - Transport-card types now have an optional validated image URL/path. The admin form points editors to the Files upload workflow and shows a preview; public cards and the home-card listing use the configured image with the standard site-owned frame. Cards without an image keep the standard SVG/card illustration fallback.
  - Administrator user creation now rerenders the Users page with HTTP 422 for credential and role validation failures. The Add User dialog reopens automatically with Russian field-level errors and a form-level recovery message; submitted login, email, and role are preserved, while the password is never emitted back to the page.
  - Duplicate login/email conflicts are converted to useful login and email field errors by the authoritative authentication service. Successful staff creation keeps its normal 303 redirect.
  - Standard application dialogs no longer close on ambiguous backdrop clicks, so text selection, drag selection, Ctrl+A, editing, and replacement inside the Add User form cannot dismiss it. Explicit close/cancel controls and native Escape behavior remain available.
  - An administrator can delete another user from a clearly labelled danger zone on the user-detail page. The mutation is POST-only, uses the existing CSRF middleware, asks for explicit browser confirmation, and rejects self-deletion in the authentication service.
  - User deletion is a soft delete: the user row is marked with `deleted_at` and made inactive, while sessions are revoked and both login and session authentication reject tombstoned accounts. Deleted records are omitted from normal user lists and cannot be re-enabled through the active/inactive action.
  - Administrator Users now has separate `Пользователи` and `Удалённые` views. Both use case-insensitive, surrounding-whitespace-trimmed database search over the actual identity fields (`login` and `email`), filtered counts, and deterministic database-backed pagination of at most 20 rows per page. Search survives tab and pagination navigation; malformed, non-positive, and out-of-range pages resolve safely.
  - The deleted view remains admin-only and read-only: it selects only tombstoned rows, exposes no restore, access-toggle, or staff-creation controls, and renders no password hash or session data. Login lookup, session creation/lookup, access changes, deletion, and identifier uniqueness retain the Phase 4 security semantics.
  - A deleted user's detail URL remains an explicitly labelled, read-only tombstone so administrators can inspect retained cards, payments, transactions, and audit history without presenting the account as active or offering access/delete actions.
  - Every successful deletion appends an administrator-attributed `delete` / `user` audit entry containing the target ID, login, and role. The success response is not returned unless session revocation and audit persistence both succeed.
  - A focused site-settings pipeline now follows the existing domain → repository port → core service → PostgreSQL store → web delivery direction. Administrators can open `Настройки сайта`, configure an image URL/path, inspect the current logo, preview the new value, or clear it to restore the built-in brand.
  - Logo updates are admin-only, CSRF-protected, validated by the service, persisted in PostgreSQL, and recorded as bounded `update` / `site_settings` audit events. The form links to the existing Files workflow, whose uploaded raster URLs can be copied into the setting without a parallel uploader.
  - The configured logo is resolved once through shared `ViewData` for every SSR page and is used by the public and admin-rendered header/footer. The duplicated header/footer inline logo SVGs were replaced by the shared configured asset reference; transport-card artwork and other decorative OTK marks remain intentionally independent.
  - Configured SVG, PNG, JPEG, WebP, GIF, and ICO paths receive the matching favicon MIME type. The document retains the built-in favicon as a fallback candidate, and rendered logo images switch to the built-in mark if the configured image cannot load.
  - Empty, missing, invalid out-of-band, or temporarily unreadable settings fail safely to code-owned logo and favicon defaults. Header/footer text remains visible alongside the mark, preserving navigation even if an asset is unavailable.
  - Administrators can now edit the support/hotline phone, support email, and support hours/information in the existing site-settings form. Values are normalized and validated in `service.SiteSettings`, stored on the same typed singleton, protected by the established admin/CSRF boundary, and included in the existing bounded settings audit event.
  - Validated support values are loaded once into global `ViewData`. The public Contacts page, site-wide header hotline, and FAQ hotline use the configured display phone, normalized `tel:` target, email, and support text. Missing, blank legacy, unreadable, or invalid out-of-band contact settings fall back to the prior code-owned values.
  - New feedback notifications resolve their recipient from the same configured support email at send time, with the prior mailbox retained as a safe fallback. This avoids a separate infrastructure or handler-level contact value.
  - The existing Office records remain the sole office source. Editors continue using the catalog form for city, office name, address, optional phone/email/hours, coordinates, and order; phone/email length and syntax, working-text length, finite coordinate ranges, and the missing `0,0` placeholder are now rejected before persistence.
  - The Contacts page now includes optional office email and normalized phone links. Every office with valid stored coordinates has a server-rendered selector, exact displayed coordinates, and a direct Yandex Maps link based on its own database values.
  - The embedded Yandex map follows the selected office through `GET /contacts?office=<id>` and falls back to the first valid configured office. The implementation works without JavaScript, keeps the current responsive iframe layout, and shows an actionable empty state for legacy invalid/missing coordinates.
  - The fixed Samara coordinates and generic `ОТК Самара` search were removed. No office coordinate or address is hard-coded in the public template.
  - Administrators can now edit the footer's legal company name, short organization description, and primary address in the same focused site-settings form. The values are bounded plain text, normalized and validated in `service.SiteSettings`, stored in the existing singleton, and included in its established audit event.
  - Footer phone and email now render from the existing Phase 6 global support contacts, including the validated normalized `tel:` target. No parallel footer contact fields or settings system was created.
  - `Server.baseData` resolves validated `SiteFooter` values alongside branding and contacts, preserving code-owned defaults when the singleton is missing, unavailable, or contains invalid out-of-band footer data. The configured Phase 5 logo remains the footer logo.
  - Existing footer links remain their current route-driven implementation; no unrestricted HTML content field was introduced.
  - Follow-up: administrators can now edit the short and full visual brand names in the existing `Брендинг` section next to the logo. The default short name is `ОТК`; the default full name is `Объединенная транспортная карта`.
  - The same validated `SiteBranding.ShortName` and `SiteBranding.FullName` values render in the header and footer logo blocks, including the header's accessible home-link name. Empty submitted or legacy values intentionally fall back to those code-owned defaults; bounded overlong values receive field-level validation errors.
  - Fiscal receipt lookup remains a public `GET`/`POST /fiscalization` flow: it does not depend on a registered account or `requireUser`, accepts either ticket number or payment identifier, renders receipt/validation results server-side, keeps anonymous CSRF protection, and remains limited to 15 POST attempts per client IP per minute.
  - The existing editable `bank-cards` CMS page remains the single public banking-card section. Forward-only migration `013_expose_bank_cards_page.sql` changes only its persisted menu visibility, so both new and already-created databases expose `Банковские карты` as a submenu of `Виды карт` without duplicating the page or replacing its CMS content.

## Site-settings architecture (Phases 5–7)

- `domain.SiteSettings` remains the explicit persisted editorial model. Phase 6 additively extends it with typed `SupportPhone`, `SupportEmail`, and `SupportText` fields; Phase 7 adds `FooterCompanyName`, `FooterDescription`, and `FooterAddress`; its small follow-up adds `BrandShortName` and `BrandFullName`; the homepage-card feature adds one typed nested `HomeTransportCardSettings` value. It does not add an untyped key/value system or a second settings path.
- `ports.SiteSettingsRepository` exposes one load and one save operation. PostgreSQL implements it with the singleton row `site_settings.id = 1`; the web layer never queries settings storage directly.
- `service.SiteSettings` owns admin authorization, whitespace normalization, logo/contact/footer/home-card validation, safe defaults, render-ready metadata, persistence, and audit writes. `Server.baseData` asks it once for `SiteBranding`, `SiteContacts`, `SiteFooter`, and the decorative homepage-card configuration, so shared templates use one authoritative settings source.
- Infrastructure configuration remains environment-backed. The new database row is intentionally limited to global editorial settings and is not a generic CMS key/value framework.

## Phase 6 map provider decision

- The existing site used a no-key Yandex Maps iframe. Yandex's supported Static API can fit multiple dynamic placemarks, but its request contract requires an API key; adding that API would introduce a new credential and commercial integration not present in this project. Yandex Map Constructor embeds instead require a separately authored `um` map ID, which would become a second manually maintained office source rather than reflecting database edits automatically.
- Phase 6 therefore retains the existing Yandex iframe origin but renders one exact database-managed office point at a time. The selected-office query is server-rendered, every valid office has its own selector and direct coordinate link, and the office address plus coordinates remain visible alongside the map. This is the strongest no-secret option compatible with the existing stack and SSR fallback.
- CSP remains intentionally unchanged and narrow: frames are allowed only from `https://yandex.ru` and `https://yandex.com`; no wildcard frame, script, connect, geolocation, or additional map-provider permission was added.
- Provider references reviewed: [Yandex Static API request format](https://yandex.com/maps-api/docs/static-api/request.html) and [Yandex Map Constructor](https://yandex.com/maps-api/docs/constructor/index.html).

## Phase 5 regression repair

- Root cause: the affected existing database already contained an applied migration named `007_site_settings.sql` from an earlier release line. That historical migration created a wider `site_settings` singleton without the Phase 5 `logo_url` and `updated_by` columns. Phase 5 reused the same exact filename, so the filename-based migration journal treated the new file as already applied. Its `CREATE TABLE IF NOT EXISTS` would also not have evolved the existing table. The settings store consequently failed on `SELECT logo_url ...` with PostgreSQL's `column "logo_url" does not exist`, and the strict administrator settings load correctly surfaced that storage error as HTTP 500.
- Fix: forward-only migration `009_site_branding_logo.sql` uses a new immutable filename, creates the singleton table when absent, additively supplies `logo_url`, `updated_by`, and `updated_at` when an older table exists, and ensures the `id = 1` row. It preserves all pre-existing settings columns and data. No handler fallback masks schema errors; the existing legitimate no-row path still returns empty CMS settings and built-in branding defaults.
- The repair was applied to the affected local database through the application's normal embedded migration runner. The journal now contains `009_site_branding_logo.sql`; the existing singleton row and historical settings columns were preserved, and the required branding columns have the expected nullability/defaults.
- Phase 5 remained complete after this repair; Phase 6 extended the repaired singleton through a new forward-only migration rather than editing either applied Phase 5 migration.

## Phase 4 deletion strategy and historical-data safety

- Migration `006_user_soft_delete.sql` adds nullable `users.deleted_at` with `ADD COLUMN IF NOT EXISTS` and a partial index for normal undeleted listings. Existing rows remain undeleted without a data rewrite, so the migration is safe for existing databases.
- No `users` row is physically deleted. Consequently, `payments.user_id` (`ON DELETE RESTRICT`), `transport_cards.user_id` (`ON DELETE CASCADE`), `audit_log.actor_id` (`ON DELETE SET NULL`), feedback assignees, uploads, and holiday-theme updater references all keep their current foreign-key targets and historical meaning.
- `active=false, deleted_at=NULL` continues to mean a reversible access suspension. `deleted_at IS NOT NULL` is the separate terminal deletion state used by list, authentication, session, and access-management queries.
- Login and email reuse is intentionally not enabled. The existing case-insensitive unique indexes remain unchanged and include tombstones, preventing a new person from inheriting an identifier that historical payments or audit records associate with the deleted user.
- Session creation itself also verifies that the target user is active and not deleted. Together with session-row revocation and deleted-user filtering during every session lookup, this closes both stale-session and concurrent login/deletion paths.

## Rich-text HTML and sanitizer contract

- Image size is stored either as `data-size="25"`, `data-size="50"`, `data-size="75"`, or `data-size="100"` on an `img` element, or as standard positive integer `width` and/or `height` attributes in pixels. The two representations are mutually exclusive when the editor inserts an image.
- When an existing image is edited, switching modes removes the obsolete sizing attributes before saving the current mode, so percentage and exact dimensions never conflict.
- CSS maps percentage values to responsive widths and constrains all rich-content images with `max-width: 100%` and automatic height, so both percentage and exact dimensions fit mobile containers without distortion.
- The server-side allowlist remains the trust boundary. It permits only the four exact `data-size` values and positive digit-only `width`/`height` values up to 4000 on `img`; arbitrary `style`, `class`, event-handler, and other attributes remain removed.
- Sanitizer coverage verifies allowed internal, HTTPS, mailto, and tel links; `_blank` rel protection; safe image URLs, percentage and exact dimensions; rejection of JavaScript URLs and unsafe dimensions; and removal of styles and event handlers.

## Checks for Phase 1

- `node --check internal/delivery/web/static/js/app.js` — passed.
- `go test ./internal/platform/security ./internal/delivery/web` — passed.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (the sandboxed invocation still lacks the required Snap capability).

## Checks for Phase 2

- `node --check internal/delivery/web/static/js/app.js` — passed.
- `go test ./internal/core/service ./internal/platform/security ./internal/delivery/web` — passed.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (`gofmt` check, `go vet ./...`, `go test ./...`).

## Checks for Phase 3

- `node --check internal/delivery/web/static/js/app.js` — passed.
- `go test ./internal/core/service ./internal/delivery/web` — passed outside the sandbox with the approved Snap Go toolchain.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (`gofmt` check, `go vet ./...`, `go test ./...`).
- Added handler regression coverage for HTTP 422 invalid-password and duplicate-conflict responses, preserved non-sensitive input values, automatic dialog reopening, omitted password values, and the success redirect.

## Checks for Phase 4

- `go test ./internal/core/service ./internal/delivery/web ./internal/platform/database` — passed outside the sandbox with the approved Snap Go toolchain.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (`gofmt` check, `go vet ./...`, `go test ./...`).
- `make test` — passed outside the sandbox with the approved Snap Go toolchain (`go test -race ./...`).
- `make build` — passed outside the sandbox with the approved Snap Go toolchain (`CGO_ENABLED=0 go build ... ./cmd/server`).
- Added regression coverage for rejected self-deletion, successful soft deletion, POST/CSRF and confirmation UI, exclusion from `/admin/users`, the read-only deleted detail state, audit persistence, session revocation, blocked password login, and rejected stale sessions.

## Checks for Phase 5

- `node --check internal/delivery/web/static/js/app.js` — passed.
- `go test ./internal/core/service ./internal/platform/database ./internal/delivery/web` — passed outside the sandbox with the approved Snap Go toolchain.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (`gofmt` check, `go vet ./...`, `go test ./...`).
- Added service coverage for missing/default, lookup-failure, invalid persisted data, authorization, normalization, save, clear, favicon MIME, and audit behavior. Added handler/template coverage for admin/CSRF boundaries, validation recovery, persistence/clear flows, admin navigation, shared header/footer rendering, favicon references, and code-owned fallbacks.

## Checks for the Phase 5 regression repair

- `go test ./internal/platform/database ./internal/core/service ./internal/delivery/web` — passed.
- `make check` — passed (`gofmt` check, `go vet ./...`, `go test ./...`).
- `make test` — passed (`go test -race ./...`).
- `make build` — passed (`CGO_ENABLED=0 go build ... ./cmd/server`).
- Added regression coverage for the embedded additive repair migration, database-row scan destinations, the legitimate missing-row/empty settings state, built-in logo fallback, and shared public/admin rendering during a branding lookup failure.
- End-to-end verification against the migrated PostgreSQL installation passed: `GET /admin/site-settings`, `GET /admin`, and `GET /` returned HTTP 200 from the repaired application; the empty settings form rendered the built-in logo and favicon. The already-running local deployment also returned HTTP 200 for `GET /admin/site-settings` immediately after the normal migration completed.

## Checks for Phase 6

- `go test ./internal/core/service ./internal/platform/database ./internal/delivery/web` — passed.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (`gofmt` check, `go vet ./...`, `go test ./...`).
- Added service coverage for support normalization, validation, safe public fallback, audit metadata, dynamic feedback recipient selection, and office phone/coordinate validation (including NaN, infinity, and the missing `0,0` point).
- Added database coverage for the additive migration and expanded singleton row scanner. Added handler/template coverage for configured public contacts, normalized `tel:`/`mailto:` links, per-office coordinate URLs, selected-office behavior, removal of the legacy search/coordinates, and the restricted map CSP.

## Checks for Phase 7

- `go test ./internal/core/service ./internal/platform/database ./internal/delivery/web` — passed outside the sandbox with the approved Snap Go toolchain.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (`gofmt` check, `go vet ./...`, `go test ./...`).
- Added service coverage for footer normalization, bounds validation, audit metadata, safe defaults, and invalid persisted footer fallback. Added database migration/scanner coverage and handler/template coverage for field-error recovery, persistence, configured company/address/copyright rendering, and global support phone/email reuse.
- Follow-up coverage verifies missing and cleared brand-name defaults, bounded validation, persistence, the additive migration/scanner, configured logo continuity, and identical custom header/footer short/full name rendering.

## Checks for Phase 8

- `go test ./internal/delivery/web ./internal/platform/database` — passed outside the sandbox with the approved Snap Go toolchain.
- `make check` — passed outside the sandbox with the approved Snap Go toolchain (`gofmt` check, `go vet ./...`, `go test ./...`).
- Added handler regressions for anonymous fiscalization GET, CSRF-protected receipt results and lookup errors, CSRF rejection, rate limiting, and a public `Банковские карты` CMS page with its required external links and exactly one CMS-menu entry. Added migration coverage for the persisted menu-visibility update.

## Final acceptance review

- Reviewed `AGENTS.md`, this plan/status pair, the complete technical specification in `ТЗ сайта_14-07-26.docx`, the clean starting worktree, the full baseline-to-HEAD diff, all 13 site-fixes commits, and the complete affected domain/service/repository/handler/template/JavaScript/CSS/migration paths. The status document was treated as a claim to verify, not as evidence by itself.
- Final-review fix: the document head now emits exactly one resolved favicon. A configured logo/favicon can no longer compete with the built-in favicon in browser icon selection; the built-in favicon remains the resolved default when no configured asset exists.
- Final-review fix: configured transport-card images are layered over the standard illustration. The illustration is present as the no-image/no-JavaScript fallback, and JavaScript removes a failed configured image so the established fallback is restored after a load error.
- Final-review hardening: the staff temporary-password field declares `autocomplete="new-password"`; the server-rendered form continues to contain no submitted password value.
- No new database migration was required by the final review. The complete project migration set added by the implementation remains `005_card_product_image.sql`, `006_user_soft_delete.sql`, `007_site_settings.sql`, `009_site_branding_logo.sql`, `010_contact_support_settings.sql`, `011_footer_content_settings.sql`, `012_site_brand_names.sql`, and `013_expose_bank_cards_page.sql`.

### Final test results

- ✅ `make check` — passed after the final-review fixes (`gofmt` check, `go vet ./...`, `go test ./...`).
- ✅ `make build` — passed outside the sandbox with the approved Snap Go execution path (`CGO_ENABLED=0 go build ... ./cmd/server`).
- ✅ `node --check internal/delivery/web/static/js/app.js` — passed.
- ✅ `git diff --check` — passed.
- ⚠️ `make test` — the final race-enabled run was attempted, but Snap `snap-confine` cannot start race mode inside this sandbox because `cap_dac_override` is unavailable. The escalation service did not make that run available. The same target passed earlier in this implementation series, and the final non-race full suite passes; the final patched tree still requires one race rerun in a host environment with a working Go installation.
- ⚠️ Live browser/database walkthrough — Chrome and Firefox are installed, but no local application/PostgreSQL listener is running and access to the local Docker daemon is denied. Handler/renderer regression tests cover the affected SSR pages and admin flows, but final interactive keyboard, image-load, responsive viewport, and cross-browser checks require a runnable local deployment.

## Post-acceptance navigation fixes

- Root cause of duplicate `Новости`: the shared public header rendered a hard-coded `/news` link before rendering CMS menu entries. A persisted `news` CMS page therefore produced a second visible link in both desktop and mobile views, which use the same navigation markup.
- Interim fix at that stage: the header rendered CMS menu entries as its sole source of public section links. Forward-only migration `014_correct_public_header_navigation.sql` ensured the existing `news` page record was in the root Page menu, and menu generation defensively ignored repeated repository entries. Managed-navigation Phase 2 below supersedes that temporary Page-menu source.
- Root cause of `Пассажирам` pointing home: the initial `home` CMS record was titled `Пассажирам`, and `pageURL` correctly maps the special `home` slug to `/`; there was no dedicated passenger CMS page.
- Fix: migration `014_correct_public_header_navigation.sql` hides only the untouched legacy home menu item and creates or reuses the root `passengers` CMS page at `/passengers`. The logo/home route remains `/`.
- Tests performed: `go test ./internal/delivery/web ./internal/platform/database`, `make check`, `make build`, and `git diff --check` — passed. Regression coverage verifies one header `Новости` item, a non-root `/passengers` page, independent home availability, unique menu generation, and the persisted migration contract.

## Post-acceptance: managed header navigation

- Phase 1 establishes a strict responsibility boundary: Pages own content, publication, and canonical slugs; Navigation Items own header labels, target choice, parent/child structure, enabled state, new-tab behavior, and sibling order. Creating a Page does not create a Navigation Item, a Navigation label can differ from its Page title, and Navigation mutations do not rewrite Page content.
- `domain.NavigationItem` and the dedicated `ports.NavigationRepository` / `service.Navigation` / PostgreSQL store / administrator-only web workflow follow the existing domain → port → service → adapter → delivery direction. Navigation is relational data in `navigation_items`, not JSON, HTML, or a generic setting.
- Administrator-facing target types are `Страница сайта` (`page`), `Своя ссылка` (`custom_url`), and `Без ссылки` (`none`). Page targets store a restrictive foreign key to `pages.id`; the Page slug is joined at read time and remains the only canonical public path. Custom targets accept internal paths beginning with one `/` and absolute HTTPS URLs, while protocol-relative, HTTP, credential-bearing, backslash-containing, and executable schemes are rejected. Linkless groups persist no Page/URL and cannot retain new-tab state.
- Navigation supports exactly two levels. The service rejects self-parenting, missing parents, cycles, grandchildren, and attempts to make an item with children into a child. A PostgreSQL hierarchy trigger adds storage-level protection against self-parenting, depth greater than two, and child-with-children states. A parent may be a Page/custom clickable item or `Без ссылки`; changing its target does not touch its children.
- Ordering is Navigation-only. New and newly reparented items append within their sibling group. Explicit up/down controls reorder and normalize only top-level siblings or children of the same parent in one transaction; no Page field is changed.
- Deleting a Navigation Item never deletes its referenced Page. Parent deletion is rejected until children are moved or removed, with `ON DELETE RESTRICT` as a database backstop. Page deletion is rejected with an administrator-facing message whenever one or more Navigation Items reference it. Multiple Navigation Items may intentionally reference the same Page.
- The Page editor no longer exposes `in_menu`, `menu_order`, or `parent_slug`, and new Pages receive no legacy menu placement. Phase 1 retained those columns and `domain.Page` fields because the public header still read them during the transition; editing Page content preserved their current values without treating them as Page UX, and the Page list no longer used them for display or sorting.
- Forward-only migration `015_managed_navigation.sql` creates the new relational schema and copies every legacy `in_menu=true` Page into a Page-target Navigation Item. Root items are inserted first; child `parent_slug` values are mapped to the matching new parent item; legacy sibling order is preserved; unpublished configured Pages become disabled items; Page IDs are referenced without copying slugs or creating duplicate Pages. Orphan legacy children whose parent is not configured for the menu were not part of the rendered header and are intentionally not materialized.
- Phase 1 deliberately leaves `Server.baseData`, desktop/mobile header rendering, and sitemap generation on the legacy Page menu so the running public header is not disrupted. Phase 2 must switch those consumers together to enabled Navigation Items, resolve Page targets through their current canonical Page slug, omit unpublished/missing Page targets safely, and then retire the Page navigation fields and repository menu query. At that point Navigation Items become the single public-header source of truth.
- Tests added cover Pages without Navigation Items; valid Page/custom/linkless targets; multiple references to one Page; independent labels and Page titles; clickable and linkless parents with intact children; self-parent, cycle, and third-level rejection; dangerous URL rejection; disabled state; root/child sibling ordering; Navigation deletion without Page deletion; safe parent deletion; referenced-Page deletion prevention; admin form/list rendering; and the migration's relational/reference contract.
- Checks executed for this phase: focused `go test ./internal/core/service ./internal/delivery/web ./internal/platform/database` — passed; `node --check internal/delivery/web/static/js/app.js` — passed; `make check` — passed (`gofmt`, `go vet ./...`, `go test ./...`); `make build` — passed; `git diff --check` — passed. Go commands were run through the approved host path because the installed Snap Go toolchain cannot start inside the restricted sandbox.

### Phase 2 — managed public header

- Navigation Items are now the only ordinary public-header source. `Server.baseData` loads the public Navigation projection through `service.Navigation`; the legacy `Content.Menu` service/repository method and PostgreSQL Page-menu query were removed. The shared desktop/mobile header and sitemap consume the same managed targets. The site logo/home link, hotline, admin/account link, and login button remain separate application controls.
- The duplicate `Новости` root cause was the former competition between a hard-coded `/news` header link and the `news` Page produced by the legacy Page-menu query. Phase 2 does not hide or skip either occurrence at render time: it removes the Page-menu source and represents one normal `Новости` Page target in managed Navigation. Migration `016_public_managed_navigation.sql` also consolidates duplicate initial `Новости` Navigation records if a partially prepared database contains them.
- Page `in_menu`, `menu_order`, and `parent_slug` remain persisted and preserved during Page edits for backwards-compatible schema/data handling, but no public header path reads them. The Page form has no header visibility, label, order, parent, or dropdown controls; all those responsibilities are managed in `/admin/navigation`.
- Forward-only migration `016_public_managed_navigation.sql` resolves existing Pages by stable slug and reuses the Navigation Items copied by Phase 1. It neither creates nor copies Pages and assumes no production UUIDs. It preserves unrelated useful top-level/child items and intentional additional Page references, consolidates only duplicate `Пассажирам`/`Новости` entries, flattens the former `bank-cards`-under-`cards` relationship, and is idempotent in addition to the filename migration journal.
- The initial hierarchy is clickable `Пассажирам` → existing `home` Page → `/`, with four independently targeted siblings in order: `Виды карт` → `cards` → `/cards`; `Банковские карты` → `bank-cards` → `/bank-cards`; `Тарифы` → `tariffs` → `/tariffs`; and `Способы оплаты` → `payment-methods` → `/payment-methods`. The existing `/passengers` Page is retained unchanged but is not the initial header target. `Новости` references the existing `news` Page and canonical `/news` route.
- Changing `Пассажирам` between `Страница сайта` and `Без ссылки` updates only its target fields; the four children remain attached. Existing Navigation admin operations continue to reorder siblings, disable individual items, create another linkless/clickable top-level group, and attach existing Pages without Page editing.
- Desktop rendering exposes children on hover and keyboard focus and shows a chevron. A clickable parent retains a real label link while a separate button controls expansion; a `Без ссылки` parent is a real expandable button and never a fake anchor. Escape closes an explicitly opened submenu and returns focus to its control.
- Mobile rendering uses the same semantic DOM with responsive behavior: a clickable parent label navigates and its separate 42-pixel chevron button expands/collapses the children; a `Без ссылки` group uses its full-width button row for expansion. The implementation uses local item listeners rather than a new global dropdown click handler.
- Every expansion control has `aria-expanded` and `aria-controls`, submenus have stable IDs and accessible labels, exact active links receive `aria-current="page"`, and a parent receives a section-active state when one of its children is active. Existing global `:focus-visible` treatment remains in effect.
- Regression coverage verifies a single managed `Новости`, one clickable `Пассажирам` target at `/`, the four-child sibling hierarchy, managed ordering, disabled/unpublished/unsafe items being omitted, legacy Page `in_menu` state having no header effect, active child/parent states, clickable-parent and linkless-group semantics, responsive expansion hooks, Page-form control removal, child preservation across clickable/linkless changes, and the logo/home link.
- Checks executed for Phase 2: focused `go test ./internal/core/service ./internal/delivery/web ./internal/platform/database` — passed; `node --check internal/delivery/web/static/js/app.js` — passed; `make check` — passed (`gofmt`, `go vet ./...`, `go test ./...`); `make build` — passed through the host toolchain after the sandboxed Snap invocation hit its known `cap_dac_override` limitation; `git diff --check` — passed. No live database/browser walkthrough was available because PostgreSQL was not listening and the Docker daemon was inaccessible; migration and SSR behavior are covered by repository/service/render/handler contract tests.

### Managed navigation acceptance review — 2026-09-06

- ✅ passed — Pages and Navigation remain independent: Page edits do not control header visibility, order, nesting, labels, or item targets; standalone Pages are supported; deleting a Navigation Item does not delete its Page.
- ✅ passed — Navigation is the sole ordinary public-header and sitemap source, supports CMS Page/custom URL/no-link targets, omits disabled or unavailable items, preserves sibling ordering, and renders exactly one initial `Новости` item.
- ✅ passed — The safe forward-only migrations use Page slugs to resolve existing records, create no Pages, use restrictive references, and establish `Пассажирам` → `/` with the four required direct children, including `Банковские карты` beside—not beneath—`Виды карт`.
- ✅ passed — Service and database constraints enforce a maximum of two levels, prevent invalid tree changes, retain children when a parent changes between a Page target and `Без ссылки`, and support additional generic dropdown groups.
- ✅ passed — Desktop clickable parents use a link plus a separate expansion button; no-link groups use buttons rather than fake links. Desktop pointer entry now synchronizes the visible submenu with `aria-expanded`; Escape returns focus to the expansion control.
- ✅ passed — Mobile uses distinct navigation and expansion controls for clickable parents, semantic full-width buttons for no-link groups, and responsive submenu behavior. Links render as `<a>` and expansion-only controls as `<button>`.
- ✅ passed — Logo/home navigation and authentication/account controls remain outside managed ordinary-header items and retain their existing routes and responsive layout.
- ⚠️ environment-dependent — the restricted sandbox cannot start its Snap Go executable (`cap_dac_override` unavailable). The requested `make check` and `make build` passed with the approved host toolchain; JavaScript syntax and `git diff --check` also passed.
- No ❌ managed-navigation acceptance items remain.

### Post-acceptance administrator UI polish — 2026-09-06

- The shared `.editor-aside` is now sticky as one action column, so publication/settings and the adjacent destructive action remain together for pages, news, FAQ, documents, cards, tariffs, offices, and the other shared editor forms. At the existing single-column breakpoint it returns to normal document flow, so it cannot cover mobile form fields.
- Shared prefixed slug controls retain their quiet grey static prefix while the editable input alone receives the existing accessible focus border and ring; the enclosing prefix control no longer appears focused.
- Clickable and `Без ссылки` header groups share the same neutral, hover, and keyboard-focus color treatment. Their non-color distinction remains explicit in the Navigation editor's destination text and in public markup: links are anchors, while no-link groups are expansion buttons.
- File-row copy controls now have a neutral normal state, visible hover/focus and press states, and retain the existing temporary green copied-success state.
- Checks passed: `node --check internal/delivery/web/static/js/app.js`, `make check`, `make build`, and `git diff --check`.

### Managed catalog reference lists — 2026-09-06

- `domain.City` is the one shared persisted City directory for Card Products, Tariffs, and Offices. Each catalog record stores `city_id`; PostgreSQL joins the current City name into the domain model for administrator lists and public Card/Tariff/Office rendering. There are no card-, tariff-, or office-specific city lists.
- `domain.TariffPeriod` is the separate persisted tariff-period directory. Tariffs store `period_id` and receive the joined current period name for public and administrator rendering.
- Both directories follow domain → `ports.ReferenceRepository` → `service.References`/`service.Catalog` → PostgreSQL `Store` → administrator delivery. The administrator-only `Справочники` area supports listing, adding, renaming, enabling/disabling, ordering, and deleting unused values.
- Card, Tariff, and Office editors submit reference IDs through managed `<select>` controls. The catalog service authoritatively rejects missing/nonexistent IDs and disabled values for new assignments. An existing record may retain its currently referenced disabled value, and that value alone is added back to its edit options.
- Forward-only migration `017_managed_catalog_references.sql` gathers trimmed distinct legacy City strings from all three source tables and all distinct Tariff period strings before backfilling references. Exact duplicates after surrounding-whitespace normalization share a record; case/spelling variants remain distinct. The six required municipalities are inserted only when a case-insensitive equivalent is absent, and their initial display order keeps Самара as the default tariff selection.
- Referential integrity uses non-null foreign keys with `ON DELETE RESTRICT`. Directory deletion converts a PostgreSQL reference violation into a clear administrator validation message naming the dependent Card/Tariff/Office records; disabling never removes existing references.
- Card `accent` had no purpose outside the retired per-card color customization. The migration cleanly removes the column, the domain/store/form no longer expose it, and public cards use the site's standard blue card presentation and image frame. Existing optional card images and readable no-image illustration remain intact.
- Coverage includes one shared City migration/port, legacy City/Period backfill structure, duplicate-safe required cities, restrictive deletion, directory authorization/normalization/options/deletion errors, catalog ID and disabled-reference validation, City selects in all three editors, the Tariff Period select, removal of Card color controls/classes, and joined public Card/Tariff/Office names.
- Checks passed: focused `go test ./internal/core/service ./internal/platform/database ./internal/delivery/web`, `make check`, `make test` (race-enabled), `make build`, and `git diff --check`. The repository has no live-database integration harness; the local PostgreSQL credentials did not authenticate and Docker access was unavailable, so the forward migration was verified by the available embedded-migration/database contract tests rather than applied to that local instance.

### Focused admin/header visual correction — 2026-09-06

- The prior editable-field state stacked the global 3px keyboard outline with the control's 3px focus shadow and blue border, creating a heavy double-looking ring. Shared inputs, selects, textareas, and the rich-text surface now use a blue-700 border plus one restrained 2px low-intensity ring; the explicit replacement remains visible for keyboard focus. Prefixed slug fields retain focus only on their editable input, not the static prefix.
- The public-header difference came from the no-link group's combined `.nav-group-toggle.submenu-toggle`: the later generic `.submenu-toggle` rule overrode its base label color with the muted chevron color. The more-specific combined control now restores the shared group-label color while its SVG intentionally keeps the common muted chevron color.
- Clickable anchors and semantic no-link buttons retain their distinct behavior and now share the same normal label treatment, hover/focus state, and open-state background on desktop and mobile.
- Checks passed: `go test ./internal/delivery/web`, `node --check internal/delivery/web/static/js/app.js`, `make check`, `make build`, and `git diff --check`. The full make checks ran through the approved host Go toolchain because the sandboxed Snap Go executable cannot start without `cap_dac_override`.

### Administrator Users improvement — 2026-09-07

- `/admin/users` remains the normal non-deleted view, while its explicit `view=deleted` tab lists only soft-deleted users. Both routes pass through the existing `requireAdmin` boundary. Deleted rows remain read-only tombstones with no restore, active/inactive, delete, or add-staff controls; their detail pages keep the retained historical-data view.
- The `User` model has no separate nickname, username, or display-name field. Search therefore covers the two real identity fields, `login` and `email`, with a trimmed parameter and case-insensitive PostgreSQL comparison. The handler does not construct SQL and no Go/template/JavaScript in-memory filtering is used in production.
- `ports.UserRepository` now exposes explicit filtered count and paginated-list operations. `service.Admin.Users` owns administrator authorization, a fixed 20-row page size, safe page normalization/clamping, and the small numbered navigation window. PostgreSQL owns active/deleted filtering, search, `LIMIT`/`OFFSET`, and stable `created_at DESC, id DESC` ordering; every user-supplied value remains a query parameter.
- The existing authentication and deletion queries were not broadened: login lookup still requires `deleted_at IS NULL`; session creation and lookup still require `active` plus `deleted_at IS NULL`; active-state changes and soft deletion still affect only undeleted rows. Restore and identifier reuse remain outside the implemented scope.
- Coverage verifies active/deleted isolation, read-only deleted UI and sensitive-field omission, login and email search, case-insensitivity and whitespace trimming, search combined with both deletion states, 20-row maximum pages, second-page offsets, query/view retention in pagination links, malformed/non-positive/out-of-range page handling, and editor denial. The pre-existing deleted-login and stale-session authentication tests continue to pass.
- Checks passed: focused `go test ./internal/core/service ./internal/platform/database ./internal/delivery/web`; `make check` (`gofmt`, `go vet ./...`, `go test ./...`); `make build`; and `git diff --check`. The first sandboxed build hit the known Snap `cap_dac_override` limitation; the approved host-toolchain rerun passed.

### Administrator Audit / Action Log improvement — 2026-09-08

- `/admin/audit` remains administrator-only at both the existing `requireAdmin` route boundary and `service.Admin`. The feature is read-only: no audit action, historical entry, retention rule, actor relationship, or access control was changed.
- The query parameter `sort` accepts only `newest` (the default) and `oldest`. Unknown or malformed values fall back to newest-first; malformed/non-positive pages resolve to page 1 and out-of-range pages clamp to the final available page.
- The GET filter accepts optional native-date `from` and `to` values. Calendar dates follow the application's existing `time.Local` convention: `from` is parsed as the start of that local day and `to` is converted to the start of its following local day. PostgreSQL receives the resulting typed timestamps as `created_at >= from` and `created_at < next_day_after_to`, so the full selected end date is included without an arbitrary end-of-day precision value. Malformed/impossible dates and an inverted range return an administrator-facing validation message with the submitted values retained.
- Audit rows are counted with a separate `COUNT(*)` query and fetched in database-backed 50-row pages. Both use the identical parameterized date predicate, while the page query retains its single `LEFT JOIN users` actor lookup, so totals remain correct and actor logins do not cause N+1 queries. Pagination links provide previous/next, a compact page-number window, and preserve `from`, `to`, and sort direction; the reset link returns to unfiltered newest-first page one.
- Both orders are deterministic in PostgreSQL: newest-first uses `created_at DESC, id DESC`; oldest-first uses `created_at ASC, id ASC`. Migration `018_audit_log_pagination.sql` replaces the initial timestamp-only `audit_created_idx` with `audit_created_id_idx (created_at DESC, id DESC)`. PostgreSQL can reverse-scan that composite B-tree for the oldest-first query, so it serves both orders without retaining a redundant timestamp-only index.
- Coverage verifies default newest-first ordering, oldest-first ordering, ID tie handling, all no/start-only/end-only/full-range combinations in both orders, inclusive selected end dates, 50-row and second-page queries, filtered counts/pagination, query retention across pagination, malformed date/sort/page fallback, inverted-range validation, and administrator-only access. Database SQL contract coverage verifies the shared parameterized half-open date predicate, bounded `LIMIT`/`OFFSET`, and `(created_at, id)` ordering clause.
- Checks passed: focused `go test ./internal/core/service ./internal/platform/database ./internal/delivery/web`; `make check` (`gofmt`, `go vet ./...`, `go test ./...`); `make build`; and `git diff --check`. Go checks ran through the approved host toolchain because the sandboxed Snap executable cannot start without `cap_dac_override`.

### Focused Site Settings / logo handling — 2026-09-08

- Autofocus root cause: the Site Settings template put the native `autofocus` attribute directly on the `Адрес изображения` (`#site-logo-url`) input. The shared JavaScript has no page-load focus call for that field; its logo focus call runs only after an editor explicitly chooses `Очистить и использовать встроенный`, and reusable dialog focus remains scoped to dialogs opened explicitly.
- Autofocus fix: removed that template attribute without assigning focus to another field. The existing DOM order remains unchanged, so normal keyboard tab order is preserved.
- PNG white-background root cause: uploads are streamed to disk and served unchanged; there is no image decode, conversion, JPEG encoding, or alpha flattening in the configured-logo path. Header and footer logo images also have no background rule. The Site Settings current/preview wrapper (`.site-logo-surface`) introduced a white/blue gradient behind transparent images.
- PNG fix: removed the forced preview-surface background. Transparent PNGs now show the real surrounding surface, while the existing byte-preserving upload, path/type validation, configured PNG favicon MIME selection, SVG/other supported formats, and built-in fallback handling remain unchanged.
- Coverage added: Site Settings rendering contains no `autofocus`; configured PNG logos render in both header and footer and as `image/png` favicon; the preview CSS has no forced background; storage retains the exact transparent PNG bytes, `.png` path, and `image/png` MIME type; upload serving returns the exact PNG bytes with `image/png`.
- Checks passed: focused `go test ./internal/platform/storage ./internal/delivery/web ./internal/core/service`; `node --check internal/delivery/web/static/js/app.js`; `make check`; `make build`; and `git diff --check`.

### Focused final administrator improvements acceptance review — 2026-09-08

- ✅ passed — Shared `.editor-aside` behavior keeps publication/settings and destructive actions together while pages, news, catalog entities, navigation, Site Settings, and holiday-theme forms scroll.
- ✅ passed — The sticky action column starts below the sticky desktop header, stays in its own grid column, and becomes static when the editor layout collapses at the mobile breakpoint.
- ✅ passed — The grey slug/address prefix remains a non-focusable static element and does not receive a focus-within border or ring.
- ✅ passed — The editable prefixed input now retains the shared high-contrast blue focus border and restrained focus ring; the late slug-input rule no longer cancels the border through the CSS cascade.
- ✅ passed — Clickable navigation groups and semantic `Без ссылки` group buttons use the same label colors and interaction states while remaining anchors and buttons respectively.
- ✅ passed — Card Products no longer persist, render, or expose the retired administrator-controlled `accent` / `Цвет` value.
- ✅ passed — Card Products, Tariffs, and Offices all use the one `cities` directory and persist `city_id`; no per-entity City directory or free-text administrator field remains for these entities.
- ✅ passed — Tariffs use the administrator-managed `tariff_periods` directory and persist `period_id`.
- ⚠️ environment-dependent — Migration `017_managed_catalog_references.sql` collects and trims every legacy Card Product, Tariff, and Office City and every Tariff period before backfilling non-null references and dropping the legacy columns. Contract tests pass, but no local PostgreSQL is configured and Docker daemon access is denied, so the migration could not be exercised against a live copy of production data in this review.
- ✅ passed — City and Tariff Period foreign keys use `ON DELETE RESTRICT`; repository/service error mapping gives administrators a validation message instead of leaving a dangling reference.
- ✅ passed — File-row copy buttons have a neutral normal state plus explicit hover, keyboard-focus, active/press, and copied-success feedback.
- ✅ passed — Users exposes separate normal and `Удалённые` views; the database predicates are mutually exclusive and deleted rows remain read-only.
- ✅ passed — User search covers the model's real identity fields, login and email, with trimmed case-insensitive parameterized SQL in both views.
- ✅ passed — User list counts and 20-row pages are database-backed, deterministically ordered by `created_at DESC, id DESC`, and preserve search/view parameters in page links.
- ✅ passed — Deleted users remain rejected by login lookup, login service checks, session creation, and session authentication; deletion also revokes stored sessions.
- ✅ passed — The global Audit / Action Log supports deterministic newest-first and oldest-first order; newest-first is the safe default for missing or invalid input.
- ✅ passed — Global audit counts and 50-row pages are database-backed, preserve date/sort parameters in pagination, and use parameterized half-open date bounds.
- ✅ passed — Composite index `audit_created_id_idx (created_at DESC, id DESC)` matches filtering/order and supports reverse scans for oldest-first history.
- ✅ passed — Site Settings contains no native autofocus and shared JavaScript does not focus the logo-address field during page load; the remaining focus call follows an explicit Clear action.
- ✅ passed — PNG uploads are validated and streamed byte-for-byte without decode, JPEG conversion, or alpha flattening, and configured-logo CSS adds no white image background.
- ✅ passed — Header, footer, favicon, current-logo view, and preview use the shared validated branding path for SVG, PNG, JPEG, WebP, GIF, and ICO, with the built-in SVG fallback retained.
- Scoped corrections in this review: restored the prefixed editable input's focus border after its later base rule had overridden it, and added the file-copy control's missing control-specific `:focus-visible` state. No unrelated templates, services, queries, or migrations were refactored.
- Checks passed: focused `go test ./internal/delivery/web ./internal/core/service ./internal/platform/database ./internal/platform/storage`; `make check`; `make build`; `node --check internal/delivery/web/static/js/app.js`; and `git diff --check`. The race-enabled `make test` was blocked by the Snap confinement capability limitation inside the sandbox and passed when rerun through the approved host execution path.
- No ❌ focused administrator-improvement acceptance items remain.

### Post-acceptance homepage transport-card customization — 2026-09-09

- `Настройки сайта` now contains a dedicated `Главная` → `Транспортная карта` panel rather than mixing homepage illustration fields into global branding. The existing administrator-only route, CSRF boundary, singleton save, and bounded `update` / `site_settings` audit entry remain authoritative; editors retain their existing Files access but cannot mutate Site Settings.
- The configuration model is `SiteSettings.HomeTransportCard`, a typed structure persisted as explicit singleton columns. It contains background color, safe `Фирменный градиент`/`Сплошной цвет` fill choice, optional background image URL, the predefined `cover`/`contain` image mode, optional adjacent-icon URL, and five labels using the same enabled/text/color structure. No HTML, CSS declaration, or editable JSON blob is stored.
- The five configurable inscriptions are the complete set previously rendered inside the homepage card: `ОТК`, `Транспортная карта`, the decorative demo number `•••• •••• 4382`, `Самарская область`, and `Единый билет`. Each has an independent visibility toggle, text value, and normalized `#RRGGBB` color. Disabled rows are omitted publicly and collapsed in the preview; bounded wrapping/clamping prevents long values from escaping the card at desktop, tablet, or mobile widths.
- The homepage card and its demo number are decorative and have no repository/service connection to `transport_cards`. Authenticated account cards continue to render their real service-provided `MaskedNumber`, city, name, balance, and history; global homepage text cannot replace those values.
- Background color is always retained as the safe base/fallback. `Сплошной цвет` renders that exact validated color; `Фирменный градиент` retains the current code-owned highlight/shading treatment and is the migration default. An optional validated raster image is layered within the same rounded card and uses only `cover` or `contain`; transparent areas, contain-mode margins, empty settings, and load failures reveal the configured color treatment. Clearing the URL returns to color-only rendering. No arbitrary background CSS is accepted.
- The adjacent square is the existing fixed 72×72 responsive bus chip. A validated PNG/JPEG/WebP/GIF URL supplies only a contained inner icon; its fixed white surface, radius, shadow, dimensions, alignment, and responsive sizing remain code-owned. Empty and failed image values restore the built-in bus SVG.
- The admin preview and public homepage use the same `transport-card-visual.gohtml` partial and public CSS selectors. Plain-text/image/visibility changes update that shared markup client-side. Colors update through an administrator-only same-origin preview stylesheet endpoint that applies the same service validation as persistence, preserving the existing CSP (`style-src 'self'`) without inline styles or a second CSS implementation.
- Migration `019_home_transport_card_settings.sql` additively supplies non-null typed columns and current-design defaults for existing rows: blue background, empty background/icon URLs, `cover`, all five labels enabled with their current text/colors, and the current built-in bus fallback. Missing, unreadable, or invalid out-of-band values fall back to the same code-owned card defaults.
- Coverage verifies migration defaults, default rendering, normalized color/image/mode persistence, unsafe/insecure/unsupported image rejection, clearing/fallback behavior, all five text/color values, independent label visibility, public homepage consumption, generated safe CSS, adjacent-icon configuration and fallback, transparent PNG presentation, administrator-only preview access, and separation from authenticated card data. Checks passed: focused `go test ./internal/core/service ./internal/platform/database ./internal/delivery/web`; `make check`; race-enabled `make test`; `make build`; `node --check internal/delivery/web/static/js/app.js`; and `git diff --check`. The existing byte-preserving upload/serve tests continue to cover PNG alpha preservation. Go commands ran through the approved host toolchain because sandboxed Snap Go cannot start without `cap_dac_override`.

### Post-acceptance administrator navigation shell — 2026-09-09

- Every normal authenticated administration surface now renders through one `admin-shell` template. The shell owns the contextual heading slot, optional top content, persistent left navigation, content column, and responsive layout; Page, News, catalog, Navigation, Site Settings, and Holiday Theme editors no longer bypass it.
- `admin-nav` remains the sole navigation-markup definition. Its established `AdminSection` active-state mapping and role checks remain authoritative: nested editors preserve their logical parent section, user detail remains under Users, and administrator-only routes remain absent for editors. Login, public error surfaces, and the authenticated preview stylesheet endpoint do not use the shell.
- On desktop the navigation is sticky below the site header, bounded to the remaining dynamic viewport height, and scrolls independently when needed. It stays in normal layout flow, so it stops before the footer. At the existing narrow breakpoint it becomes the compact horizontally scrollable navigation row, with content constrained against horizontal page overflow.
- Rendering regressions cover dashboard, Pages, News, FAQ, Documents, Cards, Tariffs, Offices, Files, Feedback, Users/deleted users/detail, Audit, Navigation, Cities/tariff periods, Site Settings, and Holiday Themes; they assert one shell/navigation, the expected active item, editor role filtering, and no navigation on login. CSS coverage verifies the sticky desktop and compact mobile rules.
- Checks passed: `node --check internal/delivery/web/static/js/app.js`, `make check`, `make build`, and `git diff --check`. Go checks used the approved host toolchain because sandboxed Snap Go cannot start without `cap_dac_override`.

### Administrator Preview restoration — 2026-09-09

- Original behavior: the saved Page and News editors each showed `Предпросмотр` only after initial persistence, but their plain new-tab GET links pointed directly at the normal public URL. No JavaScript serialized the current form and no preview request posted or saved form values, so the intended semantics are previewing the **saved** version, not unsaved edits. Catalog image and Site Settings previews are inline/live visual controls, not public-content Preview actions.
- Root cause: public handlers always called `Content.Page` / `Content.NewsItem` with draft inclusion disabled. The service and PostgreSQL repository already accepted an `includeDraft` flag, but no route or handler passed `true`; an unpublished saved record therefore reached the ordinary anonymous publication filter and returned 404. The Page link also hand-built `/<slug>` instead of using the special `home` path and could not safely render a draft through route-specific public layouts.
- Authorization and publication model: read-only `GET /admin/pages/{id}/preview` and `GET /admin/news/{id}/preview` are protected by the existing `requireEditor` boundary and by the content service's editor-role check. They load by saved entity ID, never persist or change publication state, and re-sanitize rich HTML before the existing `safeHTML` templates render it. Normal public URLs remain published-only, so an anonymous visitor cannot fetch a draft. CSRF is not applicable because Preview is GET-only and has no mutation.
- Rendering parity: Preview calls the same public rendering helpers as production. Generic Pages use `content`; News uses `news-detail`; home, cards, tariffs, FAQ, documents, contacts, and fiscalization retain their route-specific public templates and supporting published data. The special `news` Page is only the managed-navigation target for the separate public news list; its body is not publicly rendered, so its misleading Preview control is omitted and a direct preview request returns an administrator-facing explanation.
- Affected content entities: saved Pages and NewsItems. No new preview route was added for catalog records, files, Site Settings, or Holiday Themes because their existing visual controls are not public-content Preview actions.
- Regression coverage: editor preview of saved unpublished Page and News content; anonymous/public draft denial; non-editor and missing-target denial; no save/publication mutation; rich HTML sanitization; production generic, News, and cards renderer reuse; published public News continuity; safe new-tab action URLs; and the navigation-only `news` Page behavior. Focused `go test ./internal/delivery/web ./internal/core/service` and `node --check internal/delivery/web/static/js/app.js` pass.

### Focused latest post-acceptance changes review — 2026-09-10

#### Homepage transport-card label reset — 2026-09-10

- Each configurable homepage transport-card label now has a secondary `Сбросить` button. It restores only that label's visibility, text, and text color in the unsaved form and immediately refreshes the shared visual preview.
- `Сбросить все подписи` restores those three properties for all five labels after the project's existing lightweight browser confirmation. It deliberately leaves the card background, background image, adjacent square icon, and other Site Settings unchanged.
- The reset values are server-rendered from `service.DefaultHomeTransportCard()`, the existing code-owned default used by safe public rendering and persistence fallback. The editor does not maintain a separate JavaScript default table; changes remain reversible until `Сохранить`, matching the existing background-image reset behavior. Because the established typed columns are non-null and the form saves a complete settings value, saving a reset persists those canonical default values rather than adding nullable per-label overrides.

#### Homepage transport-card fixed icon container — 2026-09-10

- Root cause of the bus/custom-icon overlap: the shared partial emitted both the `#bus` SVG and custom `<img>`, attempting to hide the SVG with its `hidden` attribute. The global author rule `img, svg { display: block; }` overrode the browser's hidden-state rule for the SVG, leaving the bus visible beneath the image in both public rendering and the live preview.
- The adjacent `.bus-chip` remains invariant public and preview markup: its shape, responsive dimensions, white background, radius, shadow, rotation, and surrounding composition remain the fixed site design whether or not an administrator supplies an icon URL.
- The square now has exactly one inner icon node: server rendering emits a contained `<img class="bus-chip-image">` when a custom URL exists, otherwise only the `#bus` fallback SVG. The preview replaces that one node atomically between the image and SVG on edit/reset or image-load failure; it never relies on opacity, layering, or an always-present fallback node.
- The configured raster is centred inside a bounded 58% content area with `object-fit: contain`. Square, portrait, landscape, and transparent images therefore preserve their aspect ratio, cannot crop meaningful content by default, and cannot grow or recolor the outer square; transparent pixels reveal the square's existing surface.
- Rendering/CSS regression tests verify default-only, custom-only, reset-to-default, one-icon-only, shared preview/public semantics, fixed-square styling, and absence of `background-image`, mask, or pseudo-element icon sources.

#### Homepage transport card

- ✅ 1. The administrator-only Site Settings form persists the card background color through the typed settings service and singleton repository.
- ✅ 2. Optional PNG, JPEG, WebP, and GIF internal/upload paths or HTTPS URLs pass the shared safe-image validation and render as the card background.
- ✅ 3. Clearing the background URL removes the image; load failures reveal the validated color/gradient fallback. The fallback now also handles an image that failed before deferred JavaScript attached its error listener.
- ✅ 4. Code-owned defaults and migration `019_home_transport_card_settings.sql` reproduce the established blue gradient, five inscriptions, and bus icon for missing and existing deployments.
- ✅ 5. All five intended in-card inscriptions have independent enabled fields and controls through one shared label-field pattern.
- ✅ 6. Each of the five inscriptions has independently persisted, bounded plain text.
- ✅ 7. Each inscription has an independently validated `#RRGGBB` text color.
- ✅ 8. Server rendering omits empty middle/bottom rows and the live admin preview collapses rows when all of their labels are hidden.
- ✅ 9. Homepage visual settings remain a decorative `HomeTransportCardSettings` value; authenticated account cards still render repository-backed `TransportCard` values such as `MaskedNumber`.
- ✅ 10. Persistence and the administrator preview stylesheet reject non-hex colors; generated CSS receives only normalized hex substitutions and fixed fill choices.
- ✅ 11. Image settings reject JavaScript/data/insecure/protocol-relative/unsupported references through the service boundary; SVG is not accepted for card background/icon settings.
- ✅ 12. The card retains bounded fluid width and established tablet/mobile sizing rules.
- ✅ 13. Background images are absolutely bounded to the card dimensions, inherit its rounded corners, and use only fixed `cover`/`contain` classes.
- ✅ 14. The adjacent fixed square accepts the same validated raster-image path contract for its inner icon only; its dimensions, radius, background, padding/alignment, and surrounding layout are not configurable.
- ✅ 15. Empty, invalid persisted, and failed inner images restore the built-in bus; the load fallback now covers both later error events and already-failed images without altering the square.
- ✅ 16. The upload/serve path remains byte-preserving, while transparent custom icons retain alpha over the square's code-owned white surface and all inner aspect ratios use `contain`.
- ✅ 17. Initial and live administrator preview state uses the submitted text, visibility, image, mode, icon, fill, and validated colors; invalid transient values show a preview status instead of becoming CSS.
- ✅ 18. Public and administrator preview output use the same `transport-card-visual.gohtml` partial, selectors, generated stylesheet function, and base responsive CSS.

#### Admin layout

- ✅ 19. Every normal authenticated admin template renders the single shared `admin-shell`.
- ✅ 20. The shell renders exactly one shared `admin-nav` on dashboard, listing, detail, and editor pages.
- ✅ 21. Desktop navigation is sticky below the site header, viewport-bounded, and independently scrollable.
- ✅ 22. Navigation remains a normal grid column, starts below the sticky header, and is constrained by the admin section before the normal footer.
- ✅ 23. At the existing narrow breakpoint the layout becomes one column, the navigation becomes a contained horizontal scroller, and the content column permits shrinking.
- ✅ 24. `AdminSection` keeps the parent item active across list/edit pairs, references, and user detail.
- ✅ 25. Editor-visible content sections remain present while Navigation, References, Users, Audit, Site Settings, and Holiday Themes remain administrator-only.
- ✅ 26. Login uses the unauthenticated `auth` template and does not invoke the admin shell/sidebar.
- ✅ 27. `admin-nav` has one template definition; the retired per-template sidebar wrappers and `.admin-editor` layout source remain absent.

#### Preview

- ✅ 28. The two saved-content Preview controls target authorized Page/News Preview routes; inline image/logo/card previews retain their existing visual behavior.
- ✅ 29. The original unpublished-content 404 was repaired with authenticated ID-based reads and shared public render helpers, not by hiding the controls or weakening public filters.
- ✅ 30. Both Editor and Administrator roles pass the route and content-service authorization boundaries for supported saved Page/News previews.
- ✅ 31. Anonymous requests redirect to login and authenticated non-editor users receive 403 before draft content is loaded.
- ✅ 32. Preview routes are read-only GET handlers, call no save/audit/publication mutation, and now return `Cache-Control: no-store`.
- ✅ 33. Normal public Page and News handlers still request published-only records.
- ✅ 34. Generic, News, home, cards, tariffs, FAQ, documents, contacts, and fiscalization previews call their normal public render helpers/templates.
- ✅ 35. Page and News rich bodies are re-sanitized at the preview service boundary before reaching the established safe-HTML renderer.
- ✅ 36. Preview controls are non-submitting anchors outside the forms and open a separate protected tab, leaving the editor form in place.
- ✅ 37. Both controls now state `Предпросмотр сохранённой версии`, making their saved-not-unsaved behavior explicit and consistent.
- ✅ 38. Missing UUID targets return the normal 404; malformed identifiers are rejected before PostgreSQL UUID comparison, preventing invalid URLs from becoming HTTP 500 responses. Navigation-only `news` Page preview still returns its explicit 422 explanation.

#### Corrections and verification

- Scoped corrections: handled already-failed homepage background/icon assets in the existing JavaScript fallback path; rejected malformed Preview entity UUIDs at the HTTP boundary; marked privileged draft responses `no-store`; and made saved-only Preview semantics visible in both edit forms. No unrelated refactoring or migration change was made.
- ✅ passed — Focused `go test ./internal/core/service ./internal/platform/database ./internal/platform/storage ./internal/delivery/web`; JavaScript syntax check; `make check`; `make build`; and `git diff --check`.
- ⚠️ environment-dependent — No `DATABASE_URL` is configured, PostgreSQL is not listening on local port 5432, and Docker daemon access is denied. Migration 019 passed embedded migration/scanner/default contract tests but could not be applied to a live production-shaped database in this review.
- ⚠️ environment-dependent — No interactive browser session is available. Responsive/sidebar/card bounds, transparent images, live preview synchronization, and image-error recovery were verified from shared SSR output, CSS/JavaScript paths, syntax checks, and regression tests rather than a manual multi-viewport browser walkthrough.
- No ❌ items remain.

### Final acceptance checklist

- ✅ Card descriptions use the shared news/page rich-text editor, are sanitized before persistence and again on public read, and are rendered only through the sanitized rich-content path.
- ✅ Tariff descriptions use the same shared editor and the same write/read sanitization boundary.
- ✅ Transport-card images are editable, persisted by the catalog repository, URL-validated, previewed, and rendered on cards and the home page with meaningful alternative text, responsive sizing, and the standard readable load/no-image fallback.
- ✅ The resolved global logo is used by the shared header and footer, and the resolved configured/default asset is the single favicon candidate where appropriate.
- ✅ Invalid staff creation returns HTTP 422, reopens the dialog, shows field errors, preserves login/email/role, and does not render or invite current-password autofill into the temporary-password value.
- ✅ Staff-dialog text selection and editing cannot trigger backdrop dismissal; explicit close controls and Escape remain available.
- ✅ User deletion is exposed from user detail, soft-deletes the account out of normal user lists, rejects self-deletion, blocks login/session access, revokes stored sessions, and retains user, card, payment, transaction, and audit records.
- ✅ Administrator Users separates active and deleted accounts, searches real login/email fields in PostgreSQL, and paginates each filtered list at 20 rows without changing authentication or restore semantics.
- ✅ Global support phone, email, and support information are administrator-managed through the typed site-settings singleton.
- ✅ Office address, contact, hours, and validated coordinates remain managed through Office catalog records.
- ✅ Public map selectors, direct links, coordinates, and iframe state are derived from actual Office records; the legacy generic `ОТК Самара` search and fixed map point are absent.
- ✅ Footer legal/company/about/address fields are administrator-managed; footer phone/email reuse the single global support-contact model rather than duplicate settings.
- ✅ Anonymous fiscalization GET and POST remain outside authentication middleware while global CSRF and the 15-per-minute POST limiter remain active.
- ✅ The CMS-managed `Банковские карты` Page is a direct child of managed `Пассажирам`, alongside `Виды карт`, and contains the required NSPK and SberBilet links.
- ✅ The shared link dialog accepts visible text independently from its URL and safely restores the editor selection.
- ✅ Rich-text images have bounded percentage or pixel sizing; the sanitizer restricts the attributes and public/editor CSS keeps images within mobile containers.
- ✅ The sanitizer rejects scripts, executable/dangerous URLs, event handlers, inline styles, unsafe elements, unsupported image sizes, and invalid dimensions.
- ✅ Existing CMS page/news editors, persistence, public templates, navigation, CSRF, and authorization behavior remain covered by the passing full test suite.
- ✅ Existing public templates retain semantic labels/alternative text, keyboard-focusable navigation/forms, responsive layouts, table overflow handling, and responsive rich/content/card imagery.
- ⚠️ Real Sber, transport SOAP, SMTP, production TLS, and external map availability require their production credentials/contracts/network and were not exercised by this local acceptance review.

### Final architecture decisions

- The shared rich-text partial and one browser initializer remain the only editor implementation; server-side allowlist sanitization remains the trust boundary.
- Card/tariff descriptions receive defense-in-depth sanitization on the public read path before `safeHTML`; no additional raw-HTML template helper was introduced.
- Card-product image references remain optional catalog data. The existing code-owned card illustration is retained in the DOM beneath configured content instead of introducing a second image-setting or upload path.
- Global branding, support, and footer content remain one typed singleton resolved once into shared `ViewData`; Office records remain the only map/location source.
- Configured branding resolves to one favicon URL/MIME pair. Missing or invalid settings resolve to the code-owned favicon before rendering rather than emitting competing icon declarations.
- User removal remains a tombstone operation with authentication-time filtering and session revocation; no historical foreign-key target is physically deleted.

## Phase migrations

- `005_card_product_image.sql` adds `card_products.image_url text NOT NULL DEFAULT ''` with `ADD COLUMN IF NOT EXISTS`. It is forward-only and supplies the empty image value to existing card-product rows, preserving their established fallback illustration.
- `006_user_soft_delete.sql` adds nullable `users.deleted_at` with `ADD COLUMN IF NOT EXISTS` and an undeleted-user listing index. It preserves every existing user and all referencing rows.
- `007_site_settings.sql` creates a singleton `site_settings` table with an empty logo default, a bounded logo URL column, nullable updater reference, and timestamp. The seeded `id = 1` row makes existing installations deterministic while the service still handles an absent row safely.
- `009_site_branding_logo.sql` repairs upgrades from installations whose migration journal already contains a different historical `007_site_settings.sql`. It creates the table if absent, uses `ADD COLUMN IF NOT EXISTS` for the Phase 5 branding columns, and idempotently ensures the singleton row without removing older site-setting columns or data.
- `010_contact_support_settings.sql` additively supplies `support_phone`, `support_email`, and `support_text` on the same singleton. Existing blank/null legacy values receive the prior public defaults, existing non-empty values are preserved, and no applied migration is rewritten.
- `011_footer_content_settings.sql` additively supplies non-null `footer_company_name`, `footer_description`, and `footer_address` on the same singleton. Existing blank/null legacy values receive the prior public footer values, existing non-empty values are preserved, and no applied migration is rewritten.
- `012_site_brand_names.sql` additively supplies non-null `brand_short_name` and `brand_full_name` on the same singleton. Existing blank/null legacy values receive the code-owned header/footer defaults, existing non-empty values are preserved, and no applied migration is rewritten.
- `013_expose_bank_cards_page.sql` is a forward-only data migration that sets `in_menu=true` only for the existing `bank-cards` page. It preserves the page's slug, title, parent placement, publication state, and CMS-managed body, while updating already-created databases as well as fresh installations.
- `015_managed_navigation.sql` creates relational Navigation Items with restrictive Page/parent references and target/hierarchy constraints, then prepares Phase 2 by copying the currently configured legacy Page navigation without duplicating Page content or slugs.
- `016_public_managed_navigation.sql` reuses existing Navigation/Page records by stable Page slug, makes `Пассажирам` target the `home` Page at `/`, establishes its four required direct children, consolidates `Новости`, preserves unrelated useful Navigation Items, and creates no Pages. The legacy Page navigation columns remain non-destructively retained but are no longer queried for the public header.
- `017_managed_catalog_references.sql` creates the City and Tariff Period directories, migrates every legacy string value into a reference before dropping the old text columns, adds the six missing default municipalities without duplicating existing equivalents, applies restrictive foreign keys, and removes the retired Card accent column.
- `018_audit_log_pagination.sql` replaces the timestamp-only audit index with one composite `(created_at DESC, id DESC)` index. It preserves all audit rows and supports deterministic forward and reverse pagination scans.
- `019_home_transport_card_settings.sql` additively extends the typed `site_settings` singleton with explicit background, image mode, icon, and five enabled/text/color label groups. Non-null defaults reproduce the pre-feature decorative homepage card for every existing installation and do not touch the separate `transport_cards` table.

## Known existing partial implementations

- `/fiscalization` is already anonymously routable for both GET and POST; its POST remains rate-limited and does not require a session.
- The published CMS page `/bank-cards` contains the required NSPK passenger-cabinet and SberBilet URLs. Managed Navigation exposes it as a direct child of `Пассажирам`, and its content remains editable through the normal CMS page form.
- Offices remain CMS-editable through the established catalog. The public map and map links now consume those actual records and their validated coordinates; there is no parallel office or map-marker store.
- Card and tariff descriptions use the same shared rich-text editor as news and generic pages. The shared editor accepts independent link text/URL, controlled image sizes, and a server-side HTML allowlist remains the trust boundary.
- Card products retain their optional validated image reference and use the site's standard card presentation; per-product accent customization has been removed.
- Logo/favicon, support phone/email/information, and footer company/about/address/copyright now use the global site-settings singleton. Footer phone/email bind to global `SiteContacts`; there are no independent footer contact settings.
- Staff creation preserves non-sensitive submitted fields and reports validation/conflict errors in its reopened dialog. Users now supports access enable/disable and safe soft deletion as distinct operations.

## Important architecture notes

- Go 1.26 SSR application: `cmd/server` wires the standard-library HTTP server, services, PostgreSQL store, security, storage, mail, payment, and transport adapters.
- HTTP routes and middleware are in `internal/delivery/web`; all mutations use CSRF-protected POST forms. CMS success uses 303 redirects; form validation convention is HTTP 422 with field errors.
- Core services depend on domain models and ports only. `Store` in `internal/platform/database` implements repository ports, and numbered, embedded SQL migrations run transactionally.
- SSR templates and public assets are embedded. `ViewData` is the global render contract; header/footer/favicon changes require a deliberate safe-default path for every template render.
- Rich text is sanitized server-side by `internal/platform/security/html.go`; only sanitized HTML may pass through the existing `safeHTML` template helper.
- `editor` can edit content; global/high-impact user and settings operations should remain `admin`-only unless a future phase explicitly changes policy.
- User records are referenced by sessions, cards, payments, and audit data. Physical deletion is unsafe for the requested retention behavior; plan a soft-delete with session revocation and listing filters.

## Recovery instructions

1. Stop after the current explicitly authorized phase; do not start a later phase automatically.
2. Inspect `git status --short`, `git diff --check`, and `git diff` before any edit. Preserve unrelated user work and never reset, checkout, or discard it.
3. Read `docs/SITE_FIXES_PLAN.md` and this file before resuming. Confirm the recorded baseline commit and identify the intended phase.
4. For database work, add a new forward-only migration; never edit an applied migration. Back up PostgreSQL before production migration and use the repository's documented `scripts/backup.sh`/`scripts/restore.sh` flow.
5. If an implementation fails partway through, keep diagnostic changes separate, revert only the known phase files by a reviewed patch, and preserve audit, payment, card, and user history. Never use physical user deletion to recover.
6. Re-run `make check`, `make test`, and `make build`; if the Snap Go toolchain cannot run inside the sandbox, use the approved execution path and record the environment limitation separately from test results.
7. Update this status file with completed phase, commit, checks, known issues, and exact next phase before handing off.
