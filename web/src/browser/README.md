# Browser entrance and admin console

`router.ts` and `navigation.ts` expose `/admin/hourly`, an independent policy and
offer editor implemented by `../components/admin/hourly/HourlyAdminPage.vue`.
It follows console theme/session behavior and uses no Telegram interactions.

Desktop-first, mobile-compatible Vue/Vite experience independent of the member
Mini App. Shares typed clients and business workflows, but does not initialize
the Telegram SDK or load member shell/theme assets.

- `main.ts` initializes browser theme, Vue, Pinia, router, and Nuxt UI.
- `BrowserApp.vue` owns localized providers, renewal, and an expiry overlay that
  preserves mounted editors while the same administrator logs in through another
  tab. A different administrator identity replaces the console subtree so prior
  drafts, one-time secrets and operation context cannot transfer between actors.
- `router.ts` owns browser history, protected routes, aliases, and payment returns.
- `routeRecovery.ts` retries recognized lazy-chunk failures once at the failed
  destination, preserves query/hash, and exposes persistent errors through the
  existing startup retry UI. Runtime errors and unavailable session storage never
  trigger automatic document reloads; `routeRecovery.test.ts` covers these paths.
- `BrowserConsole.vue` composes dashboard navigation, command palette quick-jump, and route content.
  The location bar identifies nested profiles and pricing pages. Changing screens focuses the workspace; query-only tab and filter updates preserve keyboard focus.
- `ConsoleCommandPalette.vue` provides a `Cmd+K` / `Ctrl+K` command modal for instant navigation across all admin groups plus theme and language switching.
- `ConsoleNavigation.vue` filters the grouped directory by translated name, group or route identifier without making requests. The same directory is used in the compact rail and mobile drawer.
- `console.css` styles the surface-matched navigation rail, translucent top navbar, quick-jump trigger, route workspace, section headers, scrollable tabs and shared tables in both appearances.
- `BrowserApp.test.ts` covers draft continuity through expiry and console
  replacement when a different administrator takes over the browser session.
- `OperationsOverview.vue` is the protected default at `/admin/overview`. It links to specific operator tasks and reads up to five failed synchronization jobs independently of fleet status. The queue link opens the existing job inventory with its failed-status filter applied.
- `OverviewFleet.vue` reads the existing authenticated node snapshot on entry or request, showing its reporting time, offline names, and stale/error states. Pending reads abort when the view unmounts.
- `overview.css` contains the responsive overview layout and fleet summary.
- `navigation.ts` organizes admin workspaces into four balanced groups (`Operations`, `Accounts`, `Commerce`, `System`); `/admin/onboarding` and `/admin/api-access` redirect cleanly to their Settings tabs (`?settingsTab=onboarding` and `?settingsTab=api-access`).
- `BrowserPreferences.vue` provides independent locale and appearance controls.
- `BrowserLanding.vue` explains services, directs administrators to Mini App access links, and forwards members.
- `BrowserAccess.vue` removes the token fragment before one-use exchange. Focus changes on the one-use exchange and public receipt bypass the admin session refresh. Temporary service/network failures retain the token only in component memory for an explicit retry; invalid links, success and disposal erase it. `BrowserAccess.test.ts` verifies retry classification, exclusive submission and disposal without exposing the token in page content or storage.
- `BrowserLoading.vue` and `loading.css` provide the centered identity, one localized pending/slow status, and conditional recovery. Initial bootstrap failures retain the requested URL for a forced bootstrap retry; access-link failures keep their separate entrance action. Readiness immediately releases the destination with a noninteractive 160ms cover fade. Reduced motion is static and readable.
- `session.ts` restores identity, hydrates the neutral session projection,
  renews cookies, and revokes only the current browser device. Successful logout
  and access exchange invalidate earlier identity reads so late bootstrap or
  renewal replies cannot resurrect the old session or overwrite the new one.
  Exchanges also reject superseded identities and aborted entrance scopes before
  dispatch and before applying a reply; `sessionExchange.test.ts` covers logout,
  newer exchanges and disposal while configuration or exchange is pending.
  A verified same-administrator response resumes suspended metric and certificate
  observers; logout and disposal remain final for those mounted observers.
- `session.test.ts` covers bootstrap deduplication, browser/member separation,
  stable renewal, expiry without discarding editor identity, scoped cache
  isolation, logout revocation, and one-use exchange in hosted CI.
- `theme.ts` persists system/light/dark choice and observes system changes.
- `workspaceMotion.ts` observes section headings once and cancels owned motion
  when the console unmounts or reduced motion is enabled. Content remains visible.
- `styles.css` owns unified browser semantic tokens (single light/dark architectural slate + emerald system), experience root layout rules, and touch-target sizing.
  Text-control sizing excludes hidden fields; button sizing applies to actions
  and comboboxes, leaving switch/checkbox roles and Nuxt UI internals untouched.
- `overlays.css` owns browser-mode overlay architecture (backdrop blur, raised modal/slideover headers and sticky footers, `.amount-input` inline TXB alignment, and portal-scoped `<details>` accordions).
- `landing.css` lays out the Telegram entrance, its native admin-access disclosure, the bilingual onboarding steps and Hong Kong operator information in `LandingMemberGuide.vue`. Protected admin deep links expand the disclosure when the router returns an anonymous visitor to the entrance. A restored admin session opens the requested protected console route or Settings in the current tab. `BrowserLanding.test.ts` covers this handoff and rejects invalid return destinations. Members retain their delayed redirect, and a missing configured URL exposes a retry.

Browser cookies/signatures have their own scope. Snapshots include experience
and identity. No global member/admin preload runs here. Mutations retain audited
reasons, financial precision, validation, idempotency, and durable receipts.

Administrators generate a one-use console link in Mini App Settings > Admin
access. The token is consumed in the browser without sharing Mini App sessions.
Add new routes to both router and navigation, document their module, and validate
every state and both themes using Chrome DevTools MCP.

The landing hero uses a single, dimensioned WebP imported by Vite with a content-hashed URL. The coastal photograph is decorative. Its crop changes on small screens so visitors reach the membership actions first.
