# Dedicated IPv6 egress

Explain how dedicated IPv6 squads work, what the squad badge means, and how dual-stack traffic behaves without overpromising third-party outcomes.

Some squads carry a Dedicated IP badge in the Explore catalog and member settings. Use this guide when answering questions about IPv6 egress identity.

## What dedicated IPv6 provides

- **Per-account IPv6 egress lane:** on nodes where the dedicated IPv6 switch is enabled, each member's outbound IPv6 traffic is isolated onto a dedicated SLAAC-style IPv6 identity rather than sharing one static datacenter IPv6 address with other members.
- **Automatic rotation:** dedicated IPv6 egress identities rotate on a daily cadence without requiring the member to change subscription URLs or client profiles.
- **Dual-stack IPv4 fallback:** dedicated addressing applies only to IPv6 destinations. Connections to IPv4-only destinations continue over the node's shared IPv4 egress address so dual-stack browsing stays compatible.

## Important boundaries to state honestly

1. **Squad badge is display-only:** the badge on a squad indicates that the squad is positioned for dedicated IPv6, while actual egress behavior is governed per node by the node's individual dedicated IPv6 switch.
2. **Never guarantee IP reputation or third-party acceptance:** third-party websites, streaming platforms, payment processors and AI services maintain their own independent risk checks and ASN rules. Describe dedicated IPv6 as cleaner per-account isolation — never promise that any specific site will accept traffic or remain unblocked.
3. **Target compatibility:** remind the member to check whether the service they care about actually connects over IPv6, because IPv4-only endpoints will still use shared IPv4 egress.

## Questions to ask before recommending a squad

- Do your target services support IPv6, or are they IPv4-only?
- Which regions and billing mode (Traffic-priced PAYG vs Hourly) match your usage pattern?
- Are you comparing squads for fresh enrollment or troubleshooting an existing node?
