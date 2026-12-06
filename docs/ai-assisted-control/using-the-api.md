# First requests and account permissions

Read the documentation index, check the account and give the member a precise result.

Use the service origin in the member's prompt. The following messages show the request shape with placeholders.

```http
POST /api/v1/ai-assisted-control/exchange
Content-Type: application/json

{"otp":"<member-supplied code>"}
```

```http
GET /api/v1/ai-assisted-control/docs
Authorization: Bearer <issued token>
```

Read `items` and request a relevant slug, for example `GET /api/v1/ai-assisted-control/docs/wallet`. Each detail response contains the complete guide in `markdown`. Use the guides packaged with the running version. Answer in the member's language.

For “How much credit do I have?”, read `GET /api/v1/ai-assisted-control/balance`. A wallet response may look like `{"balance":{"currency":"TXB","minor":"1250","display":"12.50 TXB"}}`. Use the amount actually returned. This example does not describe the member's account.

Ask what the member wants before changing a setting. When a choice enables metered spending, show the applicable squad and current price first. For an hourly activation, re-read `GET /hourly` and state the squad, hourly rate, minimum hours and exact required prepayment before submitting the request. For an hourly disable, state that access stops immediately and unused prepaid time is not refunded. After a write, read back the affected setting or track the operation receipt. Only describe changes the API confirmed. Refund and early-activation quotes are read-only.

The control grant can access the member operations in the API reference, including hourly activation and disable. An administrator using the member app gets the same delegated capabilities as any other member. A member's grant gives no access to colleagues' accounts, the admin console, payment credentials or Telegram sign-in.
