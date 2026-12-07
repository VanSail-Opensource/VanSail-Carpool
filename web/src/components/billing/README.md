# Billing components

Built-in stablecoin instructions place the localized gas-fee notice beside the
exact amount: network fees are additional and must not reduce the received amount.

- `BalancePaymentSheet.vue` resumes valid pending orders before provider selection and drives coupon funding plus the durable provider-operation lifecycle from Home.
- `BalancePaymentConfiguration.vue` is the billing flow entrypoint. It keeps provider selection, channel selection, coupon redemption, and order actions coordinated without changing the payment API contract.
- `PaymentProviderStep.vue` renders the first Add TXB step, choosing one stable provider-account profile or the coupon funding source. An empty provider list explains that funding is unavailable and omits the unusable next-step action; the sheet's labelled close control remains available.
- `PaymentChannelStep.vue` renders the second Add TXB step with a range-aware Nuxt UI slider, `PaymentAmountPresets.vue` quick-pick TXB pills, live projected-balance preview, and an exact two-decimal amount field in the member's display currency. The field shows the selected-currency suffix and range while the flow keeps one canonical TXB-minor amount for limits, reissue/pending hydration, and order creation; a localized approximation line states the TXB credit when the display currency is not TXB. A persisted display currency whose stored rate is unavailable falls back to TXB entry instead of pricing through a missing rate. It then starts or rechecks the provider operation without overlapping controls.
- `PaymentCryptoChannelPicker.vue` splits BEPUSDT selection into white-logo currency and network controls backed by discovered rails.
- `WalletPaymentSuccess.vue` shows the wallet credit and a single Done action for a confirmed receipt. It never polls providers or changes balances.
- `CryptoPaymentInstructions.vue` and `CryptoPaymentTransfer.vue` separate the exact transfer amount, receiving network and address from order expiry and recovery actions. No provider URL is exposed. Transfer details adapt from a vertical mobile card to a compact side-by-side QR and address grid at `480px+`, with QR reveal/scanner shimmer, copy-state feedback, and urgency timer styling (`<= 120s`). While a stablecoin order is pending (or cancelling), `StablecoinWatch.vue` shows the unified animated network-watch/cancelling panel without duplicating a secondary waiting bar beneath it. `WalletPaymentSuccess.vue` labels the short confirmation sequence as “Transfer detected” before “Balance credited” (coupon grants use “Credit applied”). The receipt page shows the same watch panel for a pending provider return.
- `BalancePaymentConfiguration.vue` animates step transitions synchronously via CSS keyframes under `prefers-reduced-motion: no-preference`.
- `usePaymentConfirmation.ts` starts wallet feedback only after the server reports a tracked pending payment order from any provider as paid. The animation pauses outside the focused, visible sheet; reduced motion and previously paid receipts show a static result. Positive coupon credits use the same sequence; noncash grants show a redemption receipt instead; idempotent redemption replays are static. Closing the sheet cancels the sequence, not the payment.
- `paymentOptions.ts` owns the typed provider and channel option contracts and resolves the shared monochrome logos in `web/public/assets/payments/`. Currency and network artwork uses white foregrounds with transparent backgrounds and cutouts so every consumer has the same appearance without CSS filters. Provider glyphs use the same white foreground in `billing-02.css`; selection checks retain their semantic feedback colors. Add new channel or network logos to the existing resolver and keep their artwork monochrome.
- `PaymentReceiptDetails.vue` renders the browser-safe provider-return receipt with localized amount, payment ID, provider, channel, status, and timing metadata using Nuxt UI surfaces; exact amounts and identifiers wrap instead of truncating.

A temporary status-read failure offers an explicit retry of the original receipt lookup.
Receipt access denial clears details and stops polling through `usePaymentReturn`.
The shared receipt exposes a native Telegram entrance link when owner
authentication is needed; it never imports browser-admin initialization into the Mini App.
- Coupon redemption retains an attempt key per normalized code after ambiguous failures and retires it after confirmed success, matching the server's uppercase/trimmed code contract.
- `BalancePaymentSheet.test.ts` verifies provider labels stay distinct from provider-owned payment channels, such as EZPay and Alipay, the two-step transition, and safe coupon redemption retries.

Provider and channel changes use semantic selection feedback with a 140ms Motion check reveal and an opacity-only reduced-motion path; navigation is soft, order confirmation is rigid, retries are light, and order cancellation is heavy.

`PaymentCryptoChannelPicker.vue` keeps a currency available when any of its networks is available, even if its first listed network is disabled.

`PaymentReceiptDetails.test.ts` verifies that only a server-paid receipt claims
credited balance. Pending and terminal receipts identify the order value, and
crypto amounts use a neutral label rather than implying settlement.
`CryptoPaymentInstructions.vue` resets address/amount copy feedback when the
order or payment target changes.

Closing the funding sheet suspends both order and operation observers and retires
any pending receipt/QR presentation or delayed paid callback. Reopening prepares
a fresh authoritative view while unresolved create keys remain reusable. Coupon
entry is locked during submission and late responses from a retired configuration
cannot publish a grant into another sheet. `BalancePaymentSheet.test.ts` covers
this coupon lifecycle; the payment composable tests cover closed-sheet recovery.
