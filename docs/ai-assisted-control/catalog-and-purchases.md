# Catalog and fixed-term purchases

Compare eligible access modes and distinguish a catalog listing from an existing entitlement.

`GET /catalog` shows definitions visible to the current member. A squad represents access to a set of nodes. Check availability, remaining capacity, activation conditions and pricing on the actual offer before describing what the member can use.

`GET /purchases` returns `items` newest first. Each item has the combo name, status, paid price, validity interval and selected squads. Use the server's dates and status when explaining an active, pending or historical purchase. A historical term may have different prices or limits from the current catalog.

New fixed-term sales are closed in this release. Members with existing terms can review their renewal status in the Mini App. Consult `GET /hourly` and `GET /payg` for current alternatives. The same region or node name can appear in multiple billing modes, so include the mode with each quote.

To compare time and traffic pricing, use the live rate, minimum hourly commitment and expected traffic. Label the estimate and state the assumed hours and GB. Verify allowances, reduced-speed terms and availability separately. Presenting a comparison does not enable access.
