# Hosts and subscription link

Read the member's private subscription link and hosts, then rename a host only when asked.

`GET /api/v1/ai-assisted-control/subscription` returns `ready`, `firstSyncedAt`, `activeCombo`, `subscriptionUrl` and `hosts`. The top-level `subscriptionUrl` imports the whole account configuration. Each entry in `hosts` describes one exported host: `uuid`, the displayed `name`, `publishedName`, optional `nameOverride`, `priceLabel`, `countryCodes`, route badges and a per-host `link`. A failed host link reports `linkErrorCode` instead of a URL. The link is `null` until the account has an enabled subscription to export.

Both links are credentials. Show them only when the member explicitly asks for one, then state which host or whole-account link it is. Do not store, log, quote in a group chat, render into a shared screenshot or send them to another service. Disable cross-origin redirects when requesting them. If the member thinks a link leaked, have them regenerate the subscription in the Mini App; the old link stops working after rotation.

When a member wants to connect a client, read `GET /subscription` first. Confirm whether `ready` is true, whether `activeCombo` grants access and which hosts apply. The member chooses the client, format and template in the app. Read the link aloud or show it in the member's private session only if they ask you to. A client may hide hosts that its protocol cannot represent; use the returned `hosts` and per-host `linkErrorCode` to explain a missing or failed host.

## Rename a host

Read the current hosts before writing. Use the exact `hosts[].uuid` returned for this owner; never construct a host ID. Send `PUT /api/v1/ai-assisted-control/subscription/hosts/{id}/name` with:

```json
{"name":"Tokyo edge {price}"}
```

The name is display-only and may contain the `{price}` placeholder. It is limited to 100 characters and cannot contain control characters. An empty string restores the published name. Read both responses back before describing the result. Renaming does not change the host configuration, its link or the member's access; clients receive the new display name on their next refresh. Ask before changing a name the member did not mention.
