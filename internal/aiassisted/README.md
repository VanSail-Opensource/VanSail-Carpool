# AI assisted control

`otp.go` issues five-minute one-time codes to signed Mini App accounts. The HTTP layer
uses the normal member signature, session and entry challenge. Each owner has
one pending code. A mutex makes replacement and consumption atomic. The code
map holds a SHA-256 digest of a 128-bit random value, the member ID and the
account generation. A timer discards the binding on expiry. Process restarts
invalidate pending codes. A lost or failed exchange requires another code. `otp_test.go` checks
replacement, the expiry boundary and concurrent consumption.

`service.go` exchanges a valid code for a 256-bit opaque bearer. PostgreSQL stores its digest and
the member-visible grant metadata. The authoritative account generation, active
and onboarded state, panel block and native restrictions are checked on use.
A signed-in member can list or delete their own grants. Deletion is idempotent.
Up to 50 active grants may coexist per member. Rotation takes the existing row
lock, checks the previous digest and expiry, and atomically replaces the digest
for a further 24 hours from the database clock. The grant ID stays stable.

`expiry.go` runs one deadline-driven worker with its database ownership
context. It deletes already-expired rows on startup, receives an issuance
signal when idle, and sleeps for the duration computed by PostgreSQL until the
next expiry. Requests independently enforce exact deadlines and fail closed
on storage errors. Logical application backups omit delegated token data.

`internal/httpapi/ai_assisted_routes.go` declares the entire bearer surface.
The API uses the same eligibility, pricing and validation rules as its member
handlers. The delegated identity receives the ordinary member role even for an
administrator. The grant can read live hourly terms, queue an owner-scoped
hourly activation or disable with the same policy version, offer revision and
idempotency fence as the Mini App, and follow hourly, routing or DIY receipts. It can
read the owner's private subscription link and hosts, rename an owned host, read
and save the DIY center, read or change preferences and display currency, edit
the Telegram group tag, and switch owned internal squads. Fixed-term refund and
early-activation quotes are read-only: the member completes those financial
changes in the Mini App. Raw native configuration documents, Xray credentials
and payment material stay outside the surface. `principal.go` binds
a digest to the preference, display currency, routing, host-name, DIY and
squad-write transactions. They recheck the current grant just before commit,
taking a shared token lock to serialize against revocation and renewal. Hourly
commands authenticate against the live grant and exact account generation on
submission, then remain durable after admission. Approved operations remain
durable after admission.

`internal/httpapi/ai_assisted_tokens.go` limits receipt reads to operation kinds
this surface can start, now including DIY saves.

Member-facing documentation and HTTP paths are in `docs/ai-assisted-control/`
and `api/openapi.yaml`. New member capabilities require explicit route
registration, an owner/credential-bound data access review, OpenAPI and guide
updates, and rejection coverage for foreign resources or account selectors.
Every added action also needs a consent statement that matches the server's
billing and access semantics.
