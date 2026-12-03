# API reference

Use this directory to find the exact method and path for an account action.

Resolve every path in the table beneath `/api/v1/ai-assisted-control` on the HTTPS origin provided by the member's bootstrap prompt. Only the exchange uses the one-time code. For all other requests send `Authorization: Bearer <token>`. Use JSON for request bodies. Successful JSON responses are direct objects.

| Method | Path | Result |
| --- | --- | --- |
| POST | `/exchange` | Exchange `{"otp":"<code>"}` once for `token` and grant metadata in `item` |
| POST | `/renew` | Rotate the current bearer and receive a replacement with its expiry |
| GET | `/docs` | Discover available guide slugs, titles and summaries |
| GET | `/docs/{slug}` | Read one document's `markdown` field |
| GET | `/balance` | Current wallet balance |
| GET | `/ledger?size=25` | Account transactions and an optional next-page cursor |
| GET | `/purchases` | Fixed-term purchase history and term dates |
| GET | `/catalog` | Catalog visible to this member |
| GET | `/hourly` | Hourly offers, eligibility, current enrollments and allowance |
| GET | `/payg` | Traffic-priced squads, spending and quantities |
| GET | `/usage/breakdown` | Recent usage, attributable costs and reporting coverage |
| GET, PATCH | `/preferences` | Read or change member preferences, including traffic-priced squad choices |
| GET, PUT | `/display-currency` | Read rates or change the display currency |
| GET, PUT | `/routing` | Read the current plan or queue a revision-checked change |
| POST | `/routing/preview` | Validate choices and optionally trace a destination |
| GET | `/operations/{id}` | Follow an owned routing change using its receipt ID |

The member identity comes from the credential. The signed-in member manages grants inside the Mini App. When a task requires another capability, state which step the member can complete in the app. For examples of request bodies, read the `preferences` and `routing` guides.
