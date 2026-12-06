# AI assisted control

Every onboarded member can open AI assisted control from Around TX. New members
also have a shortcut on Home. The canonical route is `/ai-assisted-control`.
Existing `/knowledgebase` links redirect there.

- `KnowledgeHomeCard.vue` opens the route through Vue Router and warms its view on intent.
- `KnowledgePage.vue` lays out a compact capability strip above a two-column desktop workflow (`KnowledgePrompt.vue` and `AssistantPairing.vue`) and full-width `AssistantTokens.vue` grid to minimize vertical whitespace.
  The route keys this component by account ID, so switching accounts disposes its state.
- `KnowledgeCapabilities.vue` states the delegated permission groups in the member's language:
  account reads, confirmed settings and subscription changes, and consent-gated spending.
  It is static copy and makes no request.
- `KnowledgePrompt.vue` renders and copies the one localized starter prompt. It
  includes the current panel origin, exchange, renewal, authenticated Markdown
  discovery, new-versus-returning orientation and subscription-link secrecy. It
  contains no account data or generated credentials. Manual text selection is
  available when clipboard permissions are restricted.
- `AssistantPairing.vue` accepts an optional assistant name and requests an OTP
  only on form submission. The code stays in component memory until it expires,
  is replaced, the page closes or the member session clears. The member shares
  this code with the assistant. The assistant exchanges it directly with the API.
- `AssistantTokens.vue` displays the account's token names, IDs, issuance,
  optional renewal and expiry times, an active badge and the revocation action.
- `useAssistantTokens.ts` loads live metadata on entry, return and refresh.
  It cancels stale reads around revocation and removes expired rows. Bearer
  secrets never enter the member UI.

The shared member HTTP transport signs all three management calls. Help articles
ship with the server and are discovered through its authenticated documentation
index; the new guides cover hosts and the subscription link, the DIY center,
settings and the new-versus-returning member playbook. Explore and DIY retain
their own billing and routing demonstrations.
