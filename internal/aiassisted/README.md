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
administrator. Balance reads expose the amount and operating receipts are
limited to the owner's routing operations. `principal.go` binds a digest to the preference, display currency, and routing write transactions.
They recheck the current grant just before commit, taking a shared token lock
to serialize against revocation and renewal. Approved routing operations remain
durable after admission.

Member-facing documentation and HTTP paths are in `docs/ai-assisted-control/`
and `api/openapi.yaml`. New member capabilities require explicit route
registration, an owner/credential-bound data access review, OpenAPI and guide
updates, and rejection coverage for foreign resources or account selectors.
