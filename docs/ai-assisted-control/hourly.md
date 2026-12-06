# Pay-by-hour access

Check the current terms and the member's informed consent before activating or disabling an hourly squad.

Read `GET /hourly` for the account-wide `policy` snapshot (`policy.policy.salesEnabled` and `policy.policy.activationHours`), `balance`, `legacyBlocked` and the owner's `squads`. Each entry pairs an `offer` with the current `enrollment`, `ready`, `reasonCode` and `requiredBalance`. The effective minimum enable hours are `offer.requiredHours` when positive, otherwise `policy.policy.activationHours`; `requiredBalance` is that duration multiplied by `offer.hourlyPrice`.

An active enrollment is time-billed. Paid hours include unmetered traffic, and the next hour is charged while the enrollment stays enabled, including when the member is idle. `enrollment.paidThrough` is the end of the paid interval. Disabling stops access immediately and does not refund unused prepaid time.

Before an activation or disable, re-read `GET /hourly` and show the member the squad name, hourly price, effective minimum hours, exact `requiredBalance`, and whether `policy.policy.salesEnabled` is true. Ask explicitly before spending TXB. Never activate from a stale policy version or offer revision.

| Reason code | Meaning |
| --- | --- |
| `insufficient_balance` | The balance cannot cover the required prepayment. |
| `legacy_blocked` or `ready` under `legacyBlocked` | A fixed-term purchase currently covers access. |
| `sales_paused` | New activations are paused; existing renewals continue. |
| `capacity` | Shared hourly and fixed-term stock is full; an existing enrollment may still renew. |
| `agent_incompatible` | Participating nodes are not ready. |
| `unavailable` | The offer is disabled or missing upstream. |

## Activate

Send `POST /hourly/activate` with a unique `Idempotency-Key` header and:

```json
{"groupId":"<offer.groupId>","policyVersion":"<policy.version>","offerRevision":"<offer.revision>"}
```

Include a `activationCode` only when the member supplied the squad's activation code. A successful request returns HTTP 202 and an operation receipt. Follow `GET /operations/<id>` until it settles, then read `GET /hourly` again. If transport fails, retry the exact body with the same key. A 409 means the reviewed terms changed; refresh and reconfirm.

## Disable

Send `POST /hourly/enrollments/<enrollment.id>/disable` with a unique `Idempotency-Key` header and:

```json
{"policyVersion":"<policy.version>"}
```

Confirm with the member that access stops immediately and unused prepaid time is not refunded. An eligible member can re-enable right away by confirming the current terms and prepaying a new minimum period. Retry uncertain transport with the same key and body.

## Receipts and states

The receipt `status` begins `queued` or `processing`; a terminal result can be `succeeded`, `failed`, `pending_review` or `partial`. Report the returned state and any safe terminal `errorCode`. A settled disable leaves a retained `paidThrough` financial boundary without granting access. When an enrollment cannot fund its next hour, the service suspends it; the member tops up and enables it again.

Member guides are release-specific. Report the exact status, receipt ID and time. Do not claim an activation, disable or charge that the API has not confirmed.
