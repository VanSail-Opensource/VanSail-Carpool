# Wallet, ledger and payments

Read the TXB balance, explain a debit or credit and help the member check a top-up.

- `GET /balance` returns a `balance` money object. TXB uses two decimal places. The string `minor: "12345"` represents 123.45 TXB. For arithmetic use integers or arbitrary-precision decimals. Use the server's display value for presentation.
- `GET /ledger?size=25` returns newest entries first. The supported size is 1–100. Each row includes the signed `delta`, `balanceAfter`, `kind`, `createdAt` and a reference. For another page pass the URL-encoded `page.nextCursor` as `cursor`; stop when it is null.
- For a question about an unexpected charge, compare the timestamp, amount, reference and subsequent entries. A refund has its own ledger entry. The latest wallet total can include activity outside the page being shown.
- `GET /display-currency` returns the selected presentation currency and configured rates. Changing it affects presentation. TXB accounting remains in TXB.

The member creates and checks top-ups in the Mini App wallet. For a stablecoin invoice, match its asset, network, exact receiving amount, destination and deadline. If a provider deducts its fee from the withdrawal, the receiving amount must still equal the invoice. If the fee is charged separately, keep enough balance to cover it. Use the app's live payment instructions for that specific order.

If a paid order is still pending, use the payment status and wallet ledger before making another payment. A support inquiry can include the order reference, network, timestamp and amount without exposing a private key, seed phrase, signed return URL or grant token.
