# Traffic-priced access

Explain traffic-based spending and change eligible PAYG squad selections with the member's approval.

Read `GET /payg` for the account's balance, measurement interval (`windowStart` to `asOf`), total `trafficBytes`, `spent`, and per-squad status. Read `GET /preferences` for the master `paygEnabled` switch and per-squad choices. Available squads and the effective prices are account-specific.

Statuses distinguish available, insufficient balance, disabled, synchronization pending, unavailable, active fixed-term coverage and queued fixed-term access. Report the returned state before suggesting a change. A positive balance is required to enable PAYG or a PAYG squad.

A targeted change to a known selection takes the shape `{"paygSquads":{"<returned-squad-id>":true}}` sent to `PATCH /preferences`. Use the squad’s returned `squad.groupId` as the choice ID. When turning on the whole feature is also intended, include `"paygEnabled":true`. Show the price and get the member's authorization before enabling charges. Read the saved preferences and recheck `/payg` for readiness.

An hourly enrollment has its own state and charges. For questions covering both modes, compare the two live account views and the ledger. Avoid inferring future charges from a short traffic sample without a stated usage assumption.
