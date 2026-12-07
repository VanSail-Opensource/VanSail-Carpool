# DIY center

Read, preview and save the member's connection tuning, split profiles and routing as one revision-checked document.

`GET /api/v1/ai-assisted-control/diy` returns the current DIY center:

- `settingsRevision` fences the encrypted client document, which is shared with member-owned routing templates (`GET /routing/templates` returns the same revision counter). A template save increments `settingsRevision`, and a DIY save increments `templateRevision`; on HTTP 409 always re-read before retrying.
- `overrides` holds the member's connection overrides.
- `routing` is the existing routing view with `plan.revision`, ordered `plan.choices`, nodes, templates and endpoints.
- `splitProfiles` holds the saved XHTTP split profiles.
- `fields` describes the applicable typed fields by group: connection groups (`tls`, `shadowsocks`, `mux`, `singboxMux`, `mihomoMux`) and XHTTP groups (`xhttp`, `xmux`).
- `splitHosts` lists upload hosts with their compatible download options and modes.
- `compatibility` reports applicability and fixed-off states.
- `inventoryPending` means queued traffic-priced provisioning is still arriving; wait for a later read before saving.

The four center categories are Connection, XHTTP, Routing and Compatibility. Compatibility is read-only evidence from the other sections. Saving settings affects the member's client on its next refresh; saving changed routing also queues the durable fleet deployment.

## Preview

Send the complete proposed document to `POST /api/v1/ai-assisted-control/diy/preview`. The body requires `settingsRevision`, `routingRevision`, `overrides` and `choices`; include `splitProfiles` only when it should change. Preview returns `valid`, `fieldErrors`, `paths` and `compatibility`, performs no write and is safe to repeat. Explain any field error or path diagnostic before proposing a save.

## Save

After the member approves the exact change, send `PUT /api/v1/ai-assisted-control/diy` with the same complete body and a unique `Idempotency-Key`. Both revisions are fences: a `409` means another change landed, so read `GET /diy` and rebuild the proposal. A `422` carries field errors. Never retry with a new key while an uncertain response is unresolved.

A successful save returns `changed`, `settingsRevision`, `routingChanged`, `deploymentChanged` and a durable `receipt`. A settings-only save takes effect on the next client refresh. When `routingChanged` or `deploymentChanged` is true, follow `GET /api/v1/ai-assisted-control/operations/{id}` until the receipt settles, then read the DIY view again. Do not present routing as active before the receipt succeeds.

Always send the full `overrides` and `choices` you intend the account to have. Omitting `splitProfiles` preserves the existing profiles; sending `[]` clears them. Do not invent typed field keys: use values and options from `fields` and `splitHosts`. Ask before disabling a connection option or changing routing that the member relies on. Route speed tests send metered traffic and remain a member action in the Mini App; this grant does not start them.
