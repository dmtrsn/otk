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

- Completed phases: Phase 1 — shared rich-text editor improvements; Phase 2 — transport-card and tariff CMS improvements; Phase 3 — administrator user-creation UX; Phase 4 — administrator user deletion; Phase 5 — global site-settings foundation and logo branding.
- Current phase: complete; do not begin another phase without explicit authorization.
- Phase 1 commits: `feat: improve shared rich text editor`; `feat: add exact rich text image dimensions`; `fix: correct rich text image sizing controls`.
- Phase 2 commit: `feat: enhance card and tariff editing`.
- Phase 3 commit: `fix: improve admin user creation errors`.
- Phase 4 commit: `feat: add safe user deletion`.
- Phase 5 commit: `feat: add site branding settings`.
- Phase 5 regression fix: `fix: repair site settings page`.
- Product functionality implemented in this phase:
  - News and generic CMS pages now use one reusable editor template partial and browser initializer.
  - The link dialog accepts independent visible text and URL, preserves selected text as the initial visible label, supports the existing internal/HTTPS/http/mailto/tel link rules, and offers safe `_blank` links with `noopener noreferrer`.
  - The image dialog accepts an image URL/path, optional alt text, and either a responsive percentage (25%, 50%, 75%, or 100%) or a validated exact pixel width/height. Existing selected images can be edited in place, with their stored sizing loaded into the matching mode.
  - Exact dimensions have optional aspect-ratio preservation when natural image dimensions are available. The helper text reflects whether automatic proportional updates are currently possible, and its checkbox/helper spacing follows the admin form layout.
  - Editor controls are explicitly non-submitting and their dialog fields do not participate in the surrounding admin form's native validation; page and news Save actions remain available.
  - Card and tariff descriptions now use that same shared editor in the catalog form. They are sanitized by the catalog service before persistence and sanitized again by the public content service before safe HTML rendering, so pre-existing plain text remains legible and out-of-band unsafe HTML cannot reach a public template.
  - Transport-card types now have an optional validated image URL/path. The admin form points editors to the Files upload workflow and shows a preview; public cards and the home-card listing use the configured image with the existing accent retained as a visual frame. Cards without an image keep the original accent-aware SVG/card illustration fallback.
  - Administrator user creation now rerenders the Users page with HTTP 422 for credential and role validation failures. The Add User dialog reopens automatically with Russian field-level errors and a form-level recovery message; submitted login, email, and role are preserved, while the password is never emitted back to the page.
  - Duplicate login/email conflicts are converted to useful login and email field errors by the authoritative authentication service. Successful staff creation keeps its normal 303 redirect.
  - Standard application dialogs no longer close on ambiguous backdrop clicks, so text selection, drag selection, Ctrl+A, editing, and replacement inside the Add User form cannot dismiss it. Explicit close/cancel controls and native Escape behavior remain available.
  - An administrator can delete another user from a clearly labelled danger zone on the user-detail page. The mutation is POST-only, uses the existing CSRF middleware, asks for explicit browser confirmation, and rejects self-deletion in the authentication service.
  - User deletion is a soft delete: the user row is marked with `deleted_at` and made inactive, while sessions are revoked and both login and session authentication reject tombstoned accounts. Deleted records are omitted from normal user lists and cannot be re-enabled through the active/inactive action.
  - A deleted user's detail URL remains an explicitly labelled, read-only tombstone so administrators can inspect retained cards, payments, transactions, and audit history without presenting the account as active or offering access/delete actions.
  - Every successful deletion appends an administrator-attributed `delete` / `user` audit entry containing the target ID, login, and role. The success response is not returned unless session revocation and audit persistence both succeed.
  - A focused site-settings pipeline now follows the existing domain → repository port → core service → PostgreSQL store → web delivery direction. Administrators can open `Настройки сайта`, configure an image URL/path, inspect the current logo, preview the new value, or clear it to restore the built-in brand.
  - Logo updates are admin-only, CSRF-protected, validated by the service, persisted in PostgreSQL, and recorded as bounded `update` / `site_settings` audit events. The form links to the existing Files workflow, whose uploaded raster URLs can be copied into the setting without a parallel uploader.
  - The configured logo is resolved once through shared `ViewData` for every SSR page and is used by the public and admin-rendered header/footer. The duplicated header/footer inline logo SVGs were replaced by the shared configured asset reference; transport-card artwork and other decorative OTK marks remain intentionally independent.
  - Configured SVG, PNG, JPEG, WebP, GIF, and ICO paths receive the matching favicon MIME type. The document retains the built-in favicon as a fallback candidate, and rendered logo images switch to the built-in mark if the configured image cannot load.
  - Empty, missing, invalid out-of-band, or temporarily unreadable settings fail safely to code-owned logo and favicon defaults. Header/footer text remains visible alongside the mark, preserving navigation even if an asset is unavailable.

## Phase 5 settings architecture

- `domain.SiteSettings` is the explicit persisted editorial model. It currently contains only `LogoURL`, updater identity, and timestamp; later contact/footer phases can add typed singleton columns without introducing untyped keys or per-handler configuration queries.
- `ports.SiteSettingsRepository` exposes one load and one save operation. PostgreSQL implements it with the singleton row `site_settings.id = 1`; the web layer never queries settings storage directly.
- `service.SiteSettings` owns admin authorization, whitespace normalization, URL/image-format validation, safe defaults, render-ready favicon metadata, persistence, and audit writes. `Server.baseData` asks this service for validated `SiteBranding`, so shared templates have one authoritative configured logo.
- Infrastructure configuration remains environment-backed. The new database row is intentionally limited to global editorial settings and is not a generic CMS key/value framework.

## Phase 5 regression repair

- Root cause: the affected existing database already contained an applied migration named `007_site_settings.sql` from an earlier release line. That historical migration created a wider `site_settings` singleton without the Phase 5 `logo_url` and `updated_by` columns. Phase 5 reused the same exact filename, so the filename-based migration journal treated the new file as already applied. Its `CREATE TABLE IF NOT EXISTS` would also not have evolved the existing table. The settings store consequently failed on `SELECT logo_url ...` with PostgreSQL's `column "logo_url" does not exist`, and the strict administrator settings load correctly surfaced that storage error as HTTP 500.
- Fix: forward-only migration `009_site_branding_logo.sql` uses a new immutable filename, creates the singleton table when absent, additively supplies `logo_url`, `updated_by`, and `updated_at` when an older table exists, and ensures the `id = 1` row. It preserves all pre-existing settings columns and data. No handler fallback masks schema errors; the existing legitimate no-row path still returns empty CMS settings and built-in branding defaults.
- The repair was applied to the affected local database through the application's normal embedded migration runner. The journal now contains `009_site_branding_logo.sql`; the existing singleton row and historical settings columns were preserved, and the required branding columns have the expected nullability/defaults.
- Phase 5 is complete after this repair. Phase 6 (or any later phase) has not started.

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

## Phase migrations

- `005_card_product_image.sql` adds `card_products.image_url text NOT NULL DEFAULT ''` with `ADD COLUMN IF NOT EXISTS`. It is forward-only and supplies the empty image value to existing card-product rows, preserving their established fallback illustration.
- `006_user_soft_delete.sql` adds nullable `users.deleted_at` with `ADD COLUMN IF NOT EXISTS` and an undeleted-user listing index. It preserves every existing user and all referencing rows.
- `007_site_settings.sql` creates a singleton `site_settings` table with an empty logo default, a bounded logo URL column, nullable updater reference, and timestamp. The seeded `id = 1` row makes existing installations deterministic while the service still handles an absent row safely.
- `009_site_branding_logo.sql` repairs upgrades from installations whose migration journal already contains a different historical `007_site_settings.sql`. It creates the table if absent, uses `ADD COLUMN IF NOT EXISTS` for the Phase 5 branding columns, and idempotently ensures the singleton row without removing older site-setting columns or data.

## Known existing partial implementations

- `/fiscalization` is already anonymously routable for both GET and POST; its POST remains rate-limited and does not require a session.
- The published CMS page `/bank-cards` already exists and contains the required NSPK passenger-cabinet and SberBilet URLs. It is hidden from menu navigation (`in_menu=false`), so it is not currently discoverable.
- Offices are already CMS-editable, including city, contacts, working hours, latitude, and longitude. The public map is still a hard-coded Yandex search iframe and does not consume the configured office coordinates.
- Card and tariff descriptions use the same shared rich-text editor as news and generic pages. The shared editor accepts independent link text/URL, controlled image sizes, and a server-side HTML allowlist remains the trust boundary.
- Card products retain their editable accent and now persist an optional validated image reference.
- Logo and favicon rendering now use the global site-settings foundation. Support phone/email/information, footer company/contact text, and the support-recipient email remain hard-coded for a later explicitly authorized phase.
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
