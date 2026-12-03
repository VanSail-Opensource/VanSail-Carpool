# Errors, retries and support

Respond to API errors without duplicating a write, losing a grant or exposing credentials.

| HTTP status | Next step |
| --- | --- |
| 400 | Read the error code and correct the request body, field, page size or cursor. |
| 401 | For exchange, have the member generate a fresh one-time code. For a bearer request, check whether another worker rotated it, the deadline passed, or the member revoked it. |
| 403 | The account or credential lacks this action. Ask the member to check account access in Telegram. |
| 404 | Re-read the document index or the receipt returned to this account. |
| 409 | Refresh the state implicated by the error, such as current wallet balance or plan revision. Confirm a revised proposal before writing. |
| 422 | Revise the routing choices using diagnostics from the preview. |
| 429 | Allow the limit to clear before another attempt. Honor a Retry-After header when present. |
| 5xx | Retain the request time and request ID. Back off on reads. For an uncertain routing save, retry the original key and exact body. |

The normal error body has `code`, `message`, and sometimes `details` and `requestId`. Report these along with the HTTP method and path, the time and the action the member requested. Redact Authorization, code payloads, private subscription links and payment links.

A routing receipt can be queued or processing. A failed, partial or pending-review result needs investigation. Report the returned state and safe error details. Avoid resubmitting the same intended change under a different key while a receipt is unresolved.

If the member no longer wants an assistant to act, direct them to revoke its named grant in **AI assisted control**. A new code can restore access later with a fresh grant.
