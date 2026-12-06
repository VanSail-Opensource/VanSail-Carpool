# Catalog and fixed-term purchases

Compare eligible access modes and distinguish a catalog listing from an existing entitlement.

`GET /catalog` shows definitions visible to the current member. A squad represents access to a set of nodes. Check availability, remaining capacity, activation conditions and pricing on the actual offer before describing what the member can use.

`GET /purchases` returns `items` newest first. Each item has the combo name, status, paid price, validity interval and selected squads. Use the server's dates and status when explaining an active, pending or historical purchase. A historical term may have different prices or limits from the current catalog. For an active eligible term, `GET /purchases/{id}/refund` quotes a refund and `GET /purchases/{id}/early-activation` quotes the next queued term. Both are read-only; the member completes any financial change in the Mini App.

New fixed-term sales are closed in this release. Members with existing terms can review their renewal status in the Mini App. Consult `GET /hourly` and `GET /payg` for current alternatives. The same region or node name can appear in multiple billing modes, so include the mode with each quote.

To compare time and traffic pricing, use the live hourly rate, its effective minimum enable hours, the traffic price and an expected usage assumption. Label the estimate and state the assumed hours and GB. Verify availability and paid-through boundaries separately. Presenting a comparison does not enable access.

For a new member, ask about their route, device, duration and expected traffic before listing offers, then present only the squads that fit. The `new-and-returning-members` guide has the full sequence.
