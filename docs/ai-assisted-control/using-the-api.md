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

## Start with the member's situation

The `new-and-returning-members` guide is the first playbook to follow. In short:

- For a member with existing access, ledger history or recorded usage, summarize recent usage and costs from `GET /usage/breakdown` and `GET /ledger`, then ask what they want to review.
- For a new member without current access, ask about destinations, device and duration before suggesting anything, then list the suitable squads from `GET /catalog`, `GET /payg` and `GET /hourly` with their live prices and caveats.

Do not spend, activate or change access during this orientation. Read `hosts-and-subscription`, `diy-center` and `settings` before performing those actions.

## Read the account

For "How much credit do I have?", read `GET /balance`. A wallet response may look like `{"balance":{"currency":"TXB","minor":"1250","display":"12.50 TXB"}}`. Use the amount actually returned. This example does not describe the member's account.

For a returning member, the useful reads are `GET /usage/breakdown`, `GET /ledger?size=25`, `GET /purchases`, `GET /hourly` and `GET /payg`. Read `GET /subscription` when the member asks about a client, a subscription link or a host; its links are credentials and must not be persisted or shared. Read `GET /diy` before discussing connection tuning or routing.

## Make changes only after approval

Ask what the member wants before changing a setting. When a choice enables metered spending, show the applicable squad and current price first. For an hourly activation, re-read `GET /hourly` and state the squad, hourly rate, minimum hours and exact required prepayment before submitting the request. For an hourly disable, state that access stops immediately and unused prepaid time is not refunded. After a write, read back the affected setting or track the operation receipt. Only describe changes the API confirmed. Refund and early-activation quotes are read-only.

The control grant can read the member's subscription link and hosts, read and save DIY center settings, manage preferences, display currency, the Telegram group tag and internal squad switches, and perform the other member operations in the API reference, including hourly activation and disable. It cannot read raw native configuration output, payment credentials, Telegram sign-in or colleague accounts. An administrator using the member app gets the same delegated capabilities as any other member. The member manages and revokes grants inside the Mini App.
