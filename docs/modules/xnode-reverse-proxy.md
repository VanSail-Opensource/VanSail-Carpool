# X-Node reverse-proxy terminal and automatic dedicated IPv6

## Ownership

This module owns the administrator-facing terminal node mode that auto-configures
a member entry profile as a reverse-proxy pair, plus the optional per-node
private IPv6 egress enabled via `dedicatedIpv6` (squad `dedicatedIp` flags are
display-only). X-Node remains authoritative for node processes, users, native
validation and accounting. The panel never asks an administrator for portal tags, bridge
credentials, encryption keys or IPv6 prefixes.

## Contracts

`xnode_nodes.mode` is `normal` (default) or `reverse_proxy` (a terminal). A
terminal stores `xnode_nodes.entry_node_id` and nothing else: the entry profile,
portal encryption pair, bridge identities, port, address and IPv6 addresses are
derived.

A terminal must reference an enabled, non-retired, normal entry node other than
itself. Only one terminal may reference an entry profile at a time; a terminal
cannot reference another terminal. These rules are enforced on save and again at
compile time.

Dedicated IPv6 uses the fixed `fd00:e730::/64` private ULA prefix and the
positive decimal Telegram ID encoded as BCD host bits, exactly matching
`ipv6-local-slaac` (`fd00:e730::12:3456:7890`). No administrator field exists for
the prefix. The host must run the matching SLAAC/NFQUEUE egress daemon; the panel
only renders Xray egress bindings.

## Automatic reverse pair

A scheduled/ordinary compile of a normal entry node asks whether a reverse
terminal references it. If one does, the panel injects a single VLESS portal
inbound tagged `xnode-rp-portal` on the fixed `20443` port and adds it to the
entry's compiled firewall allowlist. The portal's ML-KEM-768 decryption seed is
derived from the process vault and the entry node ID; the matching client
encryption is derived from the same seed. Neither value is stored as a setting.

For every active entry member with a positive Telegram ID, the panel derives a
stable bridge UUID, reverse tag and reserved synthetic user ID from the vault,
adds a bridge managed user on the portal inbound, and appends a `user`-matched
route to that member's reverse handler. Bridge users carry no accounting period
and are not member or service identities, so their tunnel traffic stays outside
member settlement. Existing administrator/member rules stay ahead of these
generated routes when appending at the bottom, so a whitelisted direct inbound
can still opt out explicitly. Alternatively, an entry rule whose
`outboundTag` is the reserved `"xnode-rp"` target expands in place at that exact
precedence (filtered by any declared `inboundTag`), keeping earlier media opt-outs
and later inbound fallbacks or snippets (`direct`, `WARP`) intact; if no active
terminal is attached, `"xnode-rp"` template rules are omitted cleanly during
compilation.

A terminal compile derives the same bridge identities and the client encryption,
collects the entry node's public address from its enabled endpoints (IPv4
preferred), and renders one VLESS reverse outbound and one freedom outbound per
entry member. When the terminal's optional `dedicatedIpv6` toggle is enabled,
IPv6 destinations use the member's `/128` ULA `sendThrough` and `::/0` routes
(with `routing.domainStrategy` defaulting to `IPIfNonMatch` if unset/`AsIs`);
IPv4 destinations (`0.0.0.0/0`, defaulting to the terminal's first
`UseIPv4` freedom outbound `direct-v4`) fall back cleanly without shadowing
`IPIfNonMatch` resolution ahead of `::/0`. No member data is persisted for
this transformation.

## Optional dedicated IPv6 in normal mode

Each node owns an independent optional `dedicatedIpv6` switch. Squad products
carry a manually marked `dedicatedIp` merchandising flag strictly for display in
member catalogs and controls; it never changes network compilation. For a
normal node with `dedicatedIpv6` enabled (and no active reverse portal),
compilation derives each active member's `/128` ULA and appends a freedom
outbound with `sendThrough` plus a `user`/`::/0` rule (defaulting
`routing.domainStrategy` to `IPIfNonMatch` if unset/`AsIs`). Rules are appended
after explicit routing, so custom routes keep precedence; IPv4 falls through to
the node's normal default. Nodes with `dedicatedIpv6` disabled remain unchanged.

## Failure behavior

An invalid mode/link, a missing or disabled entry profile, a second active
terminal for the same entry, or a terminal referencing a terminal fails the save
(or compile) before publication. Disabling, removing, or retiring an entry
node with an active non-retired terminal is rejected. A disabled terminal or one
with no active members produces no reverse outbounds rather than opening a
portal without routes. A missing entry address fails compilation instead of
falling back to a direct local exit. The generated portal and terminal
documents are validated by the pinned Xray binary on hosts; hosted CI owns
regression coverage because local automated suites are intentionally not run.

## Extension points

Additional portal transports belong in `compile_reverse.go` with explicit
client/server setting mapping. New derivation labels belong in `reverse_auto.go`
and must stay domain-separated. Any new persisted field must be justified against
the rule that the entry profile and Telegram ID are already authoritative.

## Verification

`egress_test.go` covers BCD derivation, deterministic bridge and portal pairs,
per-node `dedicatedIpv6` gating, and `UseIPv4` fallback placement.
`subscription_proof_test.go` covers skipping synthetic bridge users in first-sync
proofs. `api/openapi.yaml` describes node mode, optional `dedicatedIpv6`, and the
entry link. Frontend changes require a browser check of the admin node editor and
member dedicated-IP tag hero reveal in English and Simplified Chinese at desktop
and mobile widths; no administrator credential or raw IPv6 prefix input exists.
