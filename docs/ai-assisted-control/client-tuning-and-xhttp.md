# Client tuning and XHTTP split profiles

Use the DIY center to adjust connection overrides and XHTTP upload/download split profiles safely without breaking client compatibility.

Read `GET /diy` first to inspect `settingsRevision`, `overrides`, `splitProfiles`, `fields`, `splitHosts`, `compatibility` and `inventoryPending`.

## Check prerequisites before editing

1. **Wait if `inventoryPending` is true:** queued traffic-priced provisioning is still settling; re-read `GET /diy` before saving so split-host options are complete.
2. **Inspect `compatibility`:** review any fixed-off or client-specific applicability notices before proposing overrides. Some options apply only to Xray-based clients, while Sing-box and Mihomo/Clash expose their own mux and transport rules.
3. **Never invent field keys:** only use field keys and option values present in `fields` and `splitHosts`.

## XHTTP split profiles

- Each split profile pairs an upload host from `splitHosts` with a compatible download host and mode.
- Send `splitProfiles` in `POST /diy/preview` and `PUT /diy` only when intending to modify profiles. Omitting `splitProfiles` preserves existing saved profiles; sending `[]` removes them.
- Keep profile names short and descriptive so the member can distinguish them inside their client app.

## Shared revision fence

`settingsRevision` in `GET /diy` and `revision` in `GET /routing/templates` share the same encrypted `xnode_member_diy` revision counter. If a member edits routing templates and DIY settings in the same session, always re-read the latest revision before the next write.

## Safe save checklist

1. Ask which client app, platform and network symptom the member is targeting.
2. Validate the complete draft via `POST /diy/preview` and surface every item in `fieldErrors` or `compatibility`.
3. Explain that settings-only saves take effect after the member refreshes their client subscription; if routing also changed, poll `GET /operations/{id}` until settled.
