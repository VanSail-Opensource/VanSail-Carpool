# Preferences and display currency

Read the member's settings, change a single choice and verify the saved value.

`GET /preferences` returns the notification flags, visibility and subscription settings, PAYG choices and `activeCombo` eligibility. Patch only fields the member requested. Unmentioned choices keep their values.

| Intent | Request |
| --- | --- |
| Turn off activity notifications | `PATCH /preferences` with `{"notifications":{"activity":false}}` |
| Show prices in node names | `PATCH /preferences` with `{"includeNodePrices":true}` |
| Change referral username visibility | `PATCH /preferences` with `{"showReferralUsername":false}` |
| Check the present currency and rates | `GET /display-currency` |
| Show amounts in CNY | `PUT /display-currency` with `{"currency":"CNY"}` |

`notifications` accepts `combos`, `traffic`, `money`, `activity` and `account`. Other boolean fields include `showAroundTx`, `showActivity` and `paygEnabled`. `paygSquads` is a sparse map keyed by the squad's `groupId`; a missing opt-out normally means enabled. A patch merges the supplied entries. The `activeCombo` field is read-only. The server enforces eligibility when saving.

The available display currency codes are `TXB`, `CNY` and `USD`. Use the current rates returned by the service for conversions. A currency with an unconfigured rate cannot be selected. Read the current rates after a 409 response. A currency choice affects how the app presents amounts. To explain wallet movement, use the original ledger currency and minor units.

The Telegram group tag and internal squad switches live in the `settings` guide. Read that guide before changing either one.
