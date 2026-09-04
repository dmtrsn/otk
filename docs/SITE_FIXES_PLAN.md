# Site fixes and CMS improvements: implementation plan

## Scope

This document plans the requested work only. It does not authorize product implementation. Each phase must be started explicitly, remain scoped to that phase, and update `docs/SITE_FIXES_STATUS.md` when complete.

The application is a Go/PostgreSQL SSR monolith. Changes must retain the existing dependency direction:

```text
web handlers and embedded SSR templates
  -> core services
  -> domain and ports
  -> PostgreSQL Store / file storage / external adapters
```

Use HTML forms, CSRF protection, service-layer authorization and validation, PostgreSQL migrations, audit records, and PRG/422 error rendering already used by the CMS. Do not add a client-side SPA or a parallel CMS API.

## Requirements

1. Card-description and tariff-description editing must use the same rich-text experience as news editing.
2. Administrators must be able to change a transport-card type's image as well as its accent/color.
3. The global logo must be configurable from the admin panel and used wherever the site logo appears, including header, footer, and favicon where suitable.
4. Invalid staff-user creation must reopen the creation dialog and clearly show field-level errors instead of closing the dialog or showing an unrelated generic error page.
5. Selecting or editing text inside the staff-user creation dialog must never close the dialog.
6. Administrators must be able to delete a user in the UI so it no longer appears on the Users page, while historical/audit data remains safe.
7. Administrators must be able to edit the support phone, support email, support information, and office data. The public map must show configured offices rather than a hard-coded search query.
8. Footer company/contact content must be editable from the admin panel.
9. Fiscal receipt lookup must be available anonymously, without registration.
10. A discoverable public section named `Банковские карты` must contain the NSPK passenger cabinet link and SberBilet link required by the technical specification.
11. The rich-text editor must let an administrator provide visible link text separately from its URL and control an inserted image's size.

## Preparation findings and constraints

- `GET` and `POST /fiscalization` are already public; the receipt lookup is rate-limited but is not wrapped in `requireUser`. Keep that behavior and add regression coverage rather than duplicating a public endpoint.
- The seeded CMS page `bank-cards` is published and already contains both required URLs (`https://bilet.nspk.ru` and `https://securepayments.sberbank.ru/sberbilet`), but it has `in_menu=false` and is therefore undiscoverable through the current menu.
- Offices are already editable by editors through the catalog, including latitude and longitude. The public contact summary, global header/footer, support recipient, and Yandex map iframe are hard-coded. The map currently uses a fixed Samara search query instead of the configured office coordinates.
- News and generic CMS pages share a browser-side rich editor in `app.js` with `contenteditable`, a hidden source textarea, and the server HTML sanitizer. Card and tariff descriptions are plain text fields today, are stored as text, and are escaped in public templates.
- The existing rich editor uses URL-only `window.prompt` calls. It needs a reusable accessible form/dialog interaction so link text and image size can be supplied without weakening URL or HTML sanitization.
- `card_products` has no image field; its public illustration is a fixed SVG composition selected only by the accent. Uploaded files already use the existing file-storage flow and should be referenced by a validated URL.
- There is no general editable site-settings model. Runtime configuration stays in environment variables; global editorial content should use a narrow, database-backed site-settings model rather than environment variables or a magic CMS page.
- Users are hard-deleted nowhere today. `payments.user_id` is `ON DELETE RESTRICT`, `transport_cards.user_id` is `ON DELETE CASCADE`, and audit actor references are `ON DELETE SET NULL`. A visible delete action must therefore be a soft deletion policy, not a physical row delete.

## Proposed phases

### Phase 1 — Rich-text foundation and catalog descriptions

**Goal:** extend the existing shared news/page editor so its safe, accessible editing experience is reusable for card and tariff descriptions.

**Relevant components:**

- `internal/delivery/web/static/js/app.js` rich-editor initializer;
- new/reused editor template partial(s), used by `admin-news-form.gohtml`, `admin-page-form.gohtml`, and `admin-catalog-form.gohtml`;
- `internal/platform/security/html.go` allowlist and sanitizer tests;
- `domain.CardProduct`, `domain.Tariff`, `service.Catalog`, catalog storage, and public `cards.gohtml`/`tariffs.gohtml` rendering.

**Implementation shape:** convert catalog descriptions to sanitized HTML and render them through the existing `safeHTML` convention only after sanitization. Replace prompt-only link/image insertion with reusable, labelled controls that keep a saved editor selection, accept visible link text and URL separately, and offer a bounded image-size choice. Extend the sanitizer with only the narrowly needed, validated image sizing attribute(s); do not accept arbitrary styles, classes, attributes, or URLs.

**Acceptance criteria:**

- News, pages, cards, and tariffs expose the same rich-text toolbar and retain their submitted values and field errors after a 422 response.
- A link can display text different from its URL, including an edit to selected text; unsafe URLs are rejected/removed by the existing server boundary.
- Image insertion has an explicit finite size control and public rendering is responsive; raw inline styles and unsafe attributes remain stripped.
- Existing stored plain-text catalog descriptions continue to render legibly.

### Phase 2 — Card-type image content

**Goal:** let editors select/change an image for each transport-card type.

**Relevant components:** `card_products` migration and repository methods, `domain.CardProduct`, `service.Catalog`, catalog handler/form, upload library, and public card/home templates and styles.

**Implementation shape:** add an optional, validated image URL column (default empty) through a forward-only migration. Reuse the existing `/admin/files` upload flow and URL validation; preserve the current SVG illustration as the backward-compatible fallback when no image is configured. Keep accent styling independent from the image.

**Acceptance criteria:**

- An editor can save a product image URL and replace or clear it later.
- Public card cards render the configured image with meaningful alternative text and stable responsive sizing; existing cards retain the current fallback.
- Invalid/external-disallowed image values cannot be persisted or emitted.
- Create, edit, listing, and public render paths are covered by tests.

### Phase 3 — Global site settings, branding, contacts, footer, and map

**Goal:** add a focused editable settings surface for global branding and contact/footer data, and make the offices map data-driven.

**Relevant components:** a new `SiteSettings` domain model and repository port, `Store` implementation and migration, a focused core service with audit writes, server wiring, admin route/handler/template/navigation, `ViewData`, layout and partials, contacts handler/template, and support-service recipient wiring.

**Implementation shape:** use a singleton database row with safe defaults for company name/about/copyright, support phone/email/information, office summary, and approved logo/favicon asset references. Preserve environment settings for infrastructure only. The form must reuse upload URLs, validate link/image MIME and URL boundaries, and have a code-owned fallback brand/favicon when nothing is configured. Build the public office map from stored latitude/longitude (for example a data-driven map link/marker representation) without encoding a fixed search query; it must remain usable without client JavaScript.

**Acceptance criteria:**

- Admins can edit the listed support, company, and footer values and changes appear in header, contact page, footer, feedback recipient, and related public metadata where applicable.
- The configured logo is used in header and footer; a valid configured favicon is used by the document head, with safe defaults for missing/invalid values.
- The map and office links represent every configured office coordinate, and an office edit is reflected publicly without source-code changes.
- Settings changes are authorized, CSRF-protected, validated, audited, and recover gracefully to defaults if configuration is absent.

### Phase 4 — Staff-user creation, dialog behavior, and safe deletion

**Goal:** repair staff-user form feedback and add a user-removal UI that retains historical data.

**Relevant components:** `auth.go`, `admin_handlers.go`, `admin-dashboard` and user-detail templates, `app.js` dialog handling, user repository/port, user schema migration, service and handler tests.

**Implementation shape:** re-render the Users section with HTTP 422, submitted non-sensitive fields, per-field validation errors, and a marker that reopens the dialog. Change backdrop handling so only a genuine backdrop click closes a dialog; events from selected text and all dialog descendants must not close it. For deletion, add a reversible soft-delete state (`deleted_at`, inactive, sessions revoked), omit deleted users from the normal listing, prevent login and self/last-admin deletion, retain related payment/card/audit records, and audit who deleted whom. Do not physically delete `users` rows.

**Acceptance criteria:**

- Invalid staff creation remains in the dialog with values (excluding password) and correctly associated Russian field errors; valid creation still uses PRG.
- Text selection, cursor placement, and interaction with form controls do not close the dialog; explicit close, Escape, and backdrop behavior remain accessible and intentional.
- An authorized admin can delete an eligible user; it immediately disappears from `/admin/users`, cannot authenticate, and active sessions are revoked.
- The deleted user's payments, cards/history, and audit trail remain queryable to the degree permitted by existing admin access; no foreign-key cascade or destructive data loss occurs.

### Phase 5 — Public navigation and regression hardening

**Goal:** expose already-present requirements and close cross-phase gaps without duplicating functioning endpoints.

**Relevant components:** page/menu data, public layout/menu/footer templates, route tests, sitemap tests if applicable, and documentation/status.

**Implementation shape:** make the published `bank-cards` CMS page discoverable under its required name using the established page/menu model (rather than a second hard-coded page), preserving the two seeded links and allowing CMS editing. Confirm `/fiscalization` stays public; do not add authentication or a parallel route. Review all new content paths for responsive SSR, CSP, CSRF, role boundaries, and accessibility.

**Acceptance criteria:**

- `Банковские карты` is reachable from ordinary public navigation and shows both required destinations.
- Anonymous GET and POST receipt lookup continue to work, including validation and rate limiting.
- All new UI works in SSR/no-JavaScript fallback where the existing application provides one, and enhancements do not block forms or navigation.

## Dependencies

```text
Phase 1 (rich text) ──────────────┐
                                 ├─> Phase 5 (public regression hardening)
Phase 2 (card images) ────────────┤
Phase 3 (site settings/map/logo) ─┤
Phase 4 (users/dialog/delete) ────┘
```

- Phase 2 is independent of the rich-text conversion but should reuse its upload/URL validation decisions where appropriate.
- Phase 3 is independent of Phases 1–2 and should land as a cohesive settings migration/service/UI/public-render change.
- Phase 4 is independent, but its tests should use the same 422 form-rendering pattern proven in Phase 1/3.
- Phase 5 follows all feature phases so navigation and anonymous receipt tests validate the completed public contract. Its two confirmed existing behaviors should receive regression tests early if a later phase touches those files.

## Testing strategy

For each phase:

1. Add service tests for authorization, normalization/validation, safe default behavior, persistence errors, and audit calls using repository fakes.
2. Add web handler tests for route access, CSRF, 303 success responses, 422 field errors with submitted values, and public SSR output. Keep anonymous fiscalization coverage explicit.
3. Add renderer/template tests whenever `ViewData`, global partials, or template composition changes. Verify configured and fallback logo/footer/contact data render safely.
4. Add sanitizer tests for every accepted rich-text link/image form and every rejected URL/attribute. Test XSS-resistant behavior, not only happy paths.
5. Add database tests for SQL scanner/order/filter changes where existing test conventions permit. Migrations must be forward-only and safe for existing seeded data.
6. Manually verify keyboard dialog behavior, selection inside the user dialog, link/image editor forms, responsive card images, map office links, favicon, and public navigation in a browser.
7. Run `make check`, `make test`, and `make build` after each implementation phase. Run `git diff --check` before review; report infrastructure-only test limitations separately from application failures.

Security regression requirements throughout: preserve `requireEditor`/`requireAdmin` authorization, CSRF, CSP, server-side URL validation, HTML sanitization, upload limits, session revocation, and append-only audit history.
