# Set up a client subscription

Guide a member from Telegram onboarding to importing and refreshing the right client configuration.

1. Open the Mini App using the same Telegram account used for payment and complete its verification and agreements.
2. In **Explore**, inspect the offers visible to that account. For hourly access, review the minimum commitment and price per hour; paid hours include unmetered traffic. For traffic-priced access, review the rate per GB and the wallet balance.
3. Read `GET /api/v1/ai-assisted-control/subscription`. Check `ready`, `activeCombo` and `hosts` before discussing a client. Choose the client and its supported format or template in the app. Show `subscriptionUrl` or a host `link` only when the member asks you to; both are credentials.
4. Refresh the profile in the client, select one of the returned nodes and connect. After changing access or routing, wait for the app to confirm the change and refresh the existing profile.
5. For a failed import, ask which client, format, status and time were involved. Use `hosts[].linkErrorCode`, `ready` and `firstSyncedAt` to distinguish a missing host from an unavailable link. Keep the private URL, QR image and credentials out of conversations.

A client may omit incompatible endpoints. If a member sees no nodes, check whether hourly enrollment is ready, whether traffic-priced access is enabled and funded, and whether an existing fixed-term purchase currently grants access. Use the read endpoints for those checks. The assistant can read the owner link and explain the import, but the member still chooses the client and enters the credential on their device.
