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

- Completed phases: none.
- Current phase: preparation.
- Product functionality implemented in this phase: none.

## Known existing partial implementations

- `/fiscalization` is already anonymously routable for both GET and POST; its POST remains rate-limited and does not require a session.
- The published CMS page `/bank-cards` already exists and contains the required NSPK passenger-cabinet and SberBilet URLs. It is hidden from menu navigation (`in_menu=false`), so it is not currently discoverable.
- Offices are already CMS-editable, including city, contacts, working hours, latitude, and longitude. The public map is still a hard-coded Yandex search iframe and does not consume the configured office coordinates.
- Card and tariff descriptions are plain textarea fields, stored/rendered as text. News and generic pages already use a shared rich-text editor backed by server-side HTML sanitization.
- The existing editor only prompts for a URL; it does not separately collect visible link text or a controlled image size.
- Card products have an editable accent but no persisted image reference.
- Logo, favicon, support phone/email/info, footer text/contact values, and the support-recipient email are currently hard-coded; no general CMS site-settings model exists.
- Staff creation currently renders generic error output on failure; Users has access enable/disable but no deletion action.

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
