# Preview and save account routing

Use the current inventory, revision and operation receipt to change only the member's requested routes.

1. Read `GET /routing`. Keep the current `plan.revision`, `templateRevision`, and full ordered `plan.choices`. Use the returned nodes, templates (`scope`: `"global"` or `"member"`), and endpoints when selecting an inbound, rule template, and outbound.
2. Construct the full proposed choice list. Each choice has `id`, `inboundNodeId`, `templateId` and `outboundNodeId`. The optional `inboundEndpointId` and `outboundEndpointId` select particular hosts. Preserve unrelated choices and their order. Up to 64 choices are supported. To create, edit, or delete custom member-owned templates before referencing them, see the `routing-templates` guide.
3. Validate with `POST /routing/preview`. Send `{"choices":[...],"start":"","destination":{}}` with the actual list to validate the graph. To trace a sample destination, use a configured inbound node as `start`, optionally its configured `startEndpointId`, and a `destination` such as `{"domain":"example.org","port":443,"network":"tcp"}`.
4. Explain the change and any conflicts returned by the preview. After approval, send `PUT /routing` with `{"revision":<current revision>,"choices":[...]}` and an `Idempotency-Key` unique to this edit. If transport fails, retry the same body with the same key.
5. A successful submission returns HTTP 202 and an operation receipt. Read `GET /operations/{id}` until it reaches a settled state. Finally read the plan again. Changes take effect as the server applies them.
6. On a revision conflict, fetch the latest plan, reapply the intended change and preview it. A new edit gets a new key. To undo a change, preview and save the former choices against the current revision. Deleting a member-owned template that is still referenced by a saved choice returns HTTP 409 (`ROUTING_TEMPLATE_IN_USE`); remove or repoint the referencing rule first.

A preview can return 422 when choices cannot be composed. Check the diagnostic code and any implicated rule IDs. If a node disappears, show the member what is currently available before substituting another path.

When the member changes routing together with connection tuning or split profiles, use the `diy-center` guide and its single revision-checked save instead of saving routing separately.
