# Connect, renew and revoke

Exchange a one-time code for an account grant and use the deadlines returned by the server.

1. The member opens **AI assisted control** in Telegram, chooses an assistant label and generates a code. A code lasts five minutes. Issuing a replacement invalidates the previous unused code for that account. Restarting the panel clears pending codes.
2. Send `POST /api/v1/ai-assisted-control/exchange` with content type `application/json` and body `{"otp":"<one-time code>"}` to the service origin shown in the prompt. Send the code only in the body.
3. On success, store the returned `token` in the assistant's credential store and discard the code. Read `item.id`, `item.name`, `item.createdAt` and `item.expiresAt` for the grant information. Two exchanges cannot consume the same code successfully.
4. Present the token in the Authorization header. Keep request URLs, user-visible answers, screenshots and diagnostic logs free of secrets. Disable cross-origin redirects when sending credentials.
5. If the member wants assistance to continue, send `POST /api/v1/ai-assisted-control/renew` with the live bearer and no body before expiry. Replace the old secret immediately with the returned one. The grant keeps its ID and gets a new 24-hour deadline. Serialize rotation across assistant tasks.
6. If the response containing a new secret is lost, the member can revoke that grant and issue another code. Expiry requires a fresh exchange. The member can inspect grant information and revoke individual tokens at any time, including after rotation.

The app keeps only a verifier for issued tokens. Grant management uses the signed Mini App session. An assistant can renew its own active grant. Separate grants let a member discontinue one assistant while continuing to use another.
