# Troubleshooting connectivity

Diagnose connection failures methodically using read-only account endpoints before suggesting routing or DIY changes.

When a member reports that they cannot connect or that specific sites fail to load, gather live state before changing configuration.

## 1. Check entitlement and funding first

1. Read `GET /balance`, `GET /payg`, `GET /hourly` and `GET /purchases`.
2. Confirm whether the member has an active entitlement or positive wallet balance / unexpired PAYG credit.
3. Read `GET /internal-squads` and `GET /preferences` to verify the desired squad is not switched off by the member.

## 2. Inspect subscription inventory and client match

1. Read `GET /subscription` (do not echo private subscription URLs unless the member explicitly asks for them).
2. Check whether the expected hosts appear in the subscription inventory and whether any hosts show pending provisioning.
3. Ask the member which client app they are using and when they last refreshed their subscription profile. If credentials were recently revoked or DIY settings were saved, a stale client profile will fail authentication until refreshed.

## 3. Isolate destination vs global failure

Ask 2–3 targeted questions:

- Do **all** destinations fail, or only specific domains/apps?
- Does switching to a different host in the same subscription restore access?
- Is the device on a restrictive network (campus, corporate, mobile carrier) where UDP/QUIC or specific SNI/transports are throttled?

## 4. Check active routing rules and DIY overrides

1. Read `GET /routing` and check `plan.phase` and `plan.reason`. If `plan.phase` is not `active` or `disabled`, follow `GET /operations/{id}` before making further edits.
2. Use `POST /routing/preview` with the member's failing domain/IP as `destination` and their active entry node as `start` to verify which outbound path actually matches.
3. Read `GET /diy` to inspect custom `overrides` and `splitProfiles` plus `compatibility` warnings. Incompatible mux, TLS or XHTTP overrides can break specific client cores.

## 5. Escalation boundaries

- Route speed tests consume metered traffic and can only be started by the member in the Mini App.
- Never invent node health, server logs or IP reputation guarantees that the API does not return.
- If a node is unavailable across endpoints, tell the member clearly and offer available alternatives from live reads.
