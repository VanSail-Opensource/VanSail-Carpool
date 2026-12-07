# Security and credential revocation

Understand what happens when a member revokes their subscription, what credentials rotate immediately, and what steps must be completed in the Mini App.

If a member suspects their subscription link, an individual host URI or a client device has been exposed, act quickly while explaining the exact blast radius.

## What Revoke changes immediately

When a member confirms **Revoke** on the Mini App Home screen:

1. **Bearer subscription token rotates:** the previous subscription URL stops returning configuration immediately.
2. **Proxy credentials rotate atomically:** the member's underlying proxy protocol credentials rotate at the same time — including owned PAYG and active Hourly child principals. Old exported host links and already-imported client configs stop authenticating.
3. **Active proxy sessions close:** the control plane wakes node synchronization and issues best-effort `connections.close` commands to connected agents so existing sessions using the revoked credentials are terminated rather than lingering.
4. **Accounting history is preserved:** revoking credentials does not erase wallet balances, active periods, usage accounting or immutable financial records.

## What stays outside this bearer grant

- This AI-assisted control grant **cannot** revoke the member's subscription or rotate proxy credentials directly. Guide the member to open the Mini App Home screen and tap **Revoke**.
- Never echo raw subscription links or host URIs unless the member explicitly requests them, and never store or transmit them outside the active conversation.
- If the member also suspects an AI assistant token was leaked, remind them to revoke unused grants under **Settings → AI-assisted control** in the Mini App.

## Questions to ask before guiding revocation

- Which link or device may have been exposed?
- Are you ready to re-import the replacement subscription link on all of your own devices right after revoking?
- Do you want to check recent 72-hour usage (`GET /usage/breakdown`) and ledger entries (`GET /ledger`) first to see whether unexpected traffic occurred?
