# Manage account settings

Change notification, display, community and squad settings only when the member asks, then read the result back.

Read the current state first: `GET /api/v1/ai-assisted-control/preferences`, `GET /display-currency`, `GET /group-member-tag` and `GET /internal-squads`. Use the read value instead of assuming a default.

## Preferences and display currency

`GET/PATCH /api/v1/ai-assisted-control/preferences` covers notification categories, referral privacy, Around TX visibility, node price labels and traffic-priced squad choices. Patch only the fields the member named. The `preferences` guide lists the supported fields and PAYG rules.

`GET /display-currency` returns the selected presentation currency and configured rates. `PUT /display-currency` accepts `TXB`, `CNY` or `USD`. A `409` means that rate is not configured; read the rates again before offering another choice. Currency only changes presentation; accounting stays in TXB.

## Telegram group tag

`GET /group-member-tag` reports `groupJoined`, `editable`, the current `tag` and a `reasonCode`. Only offer an edit when `editable` is true. Send `PUT /group-member-tag` with:

```json
{"tag":"VanSail fan"}
```

An empty string clears the tag. Tags are limited to 16 characters; Telegram rejects emoji. A `409` means current membership or bot permissions prevent the edit, and `502` means Telegram is temporarily unavailable. Read the tag again after saving and repeat the confirmed value. This changes the member's visible tag in the configured Telegram group, so confirm the exact text first.

## Internal squads

`GET /internal-squads` returns the active and queued purchase (`activePurchase`, `queuedPurchase`), owned squads with their names and enabled flags, `mutable`, and the latest recoverable operation. Ownership and enabled access are different: disabling a squad keeps it owned but removes its access until re-enabled.

Ask which owned squad to switch and whether access should be on or off. Send `PUT /internal-squads/{uuid}` with the current purchase and state, plus a unique `Idempotency-Key`:

```json
{"purchaseId":"<current purchase id>","enabled":false}
```

Use the returned `uuid` and `activePurchase.id`; never invent either. At least one owned squad must remain enabled, so a last-squad disable returns `409 LAST_SQUAD_REQUIRED`. A `404` means the squad is not owned by this account. A successful `202` is a durable receipt; follow `GET /operations/{id}` until it settles, then read `GET /internal-squads` again. A switch can invalidate the member's current subscription output, so remind them to refresh the client after a confirmed change.

## Writing safely

When a choice enables metered spending, show the squad and current price before submitting. After every write, read the affected endpoint and describe only what the server confirmed. If a response is uncertain, retry a preference, currency or tag request only if the service says it is safe; retry a squad switch with the original key and exact body.
