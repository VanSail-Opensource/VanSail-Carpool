# Member-owned routing templates

Create, inspect, update and delete custom routing templates stored encrypted per member, with strict server validation and active-plan safety checks.

Members can define up to 32 personal routing templates alongside administrator-published global templates. Every template appears in `GET /routing` and `GET /routing/templates` with `scope: "global"` or `scope: "member"`. Global templates are read-only; member templates can be created, edited and deleted through `/api/v1/ai-assisted-control/routing/templates`.

## Read templates

Call `GET /routing/templates` to receive:

- `revision`: optimistic concurrency revision shared with the member's encrypted DIY document (`settingsRevision`).
- `templates`: member-owned templates (`scope: "member"`).
- `globalTemplates`: read-only platform templates (`scope: "global"`).

## Create a template

Send `POST /routing/templates` with:

```json
{
  "revision": 3,
  "id": "work-saas",
  "name": "Work SaaS",
  "match": {
    "domain": ["domain:example.com", "geosite:google"],
    "ip": ["1.1.1.1/32"],
    "port": "443,8443",
    "network": ["tcp"],
    "protocol": ["tls"]
  }
}
```

- `id` is optional; when omitted the server generates a `utpl-...` identifier. When provided it must match `^[A-Za-z0-9_-]{1,48}$` and must not collide with any global or existing member template ID.
- `name` must be 1–64 Unicode characters (at most 128 UTF-8 bytes) with no control characters.
- `match` must contain at least one matcher across `domain`, `ip`, `port`, `network` or `protocol`.

## Strict validation limits

The backend enforces strict validation before persisting any template:

- **Quotas:** at most 32 member templates, 64 KiB per template, 256 KiB total across all member templates.
- **Domains (`domain`):** up to 256 entries, no whitespace or control characters. Allowed prefixes: plain domain/keyword, `domain:`, `full:`, `geosite:<category>` (max 128 chars), and up to 16 `regexp:` entries (max 256 chars). `geoip:` and `ext:` selectors are rejected.
- **IPs (`ip`):** up to 256 canonical IPv4/IPv6 addresses or CIDR prefixes. Exact catch-all `0.0.0.0/0` and `::/0` are allowed, but IPv4-mapped IPv6 (`::ffff:0:0/96`) and any private, loopback, link-local, unspecified, multicast, CGNAT or ULA prefix (including `10.0.0.0/8`, `100.64.0.0/10`, `127.0.0.0/8`, `169.254.0.0/16`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`, `fe80::/10`, `ff00::/8`) are rejected.
- **Ports (`port`):** comma-separated ports or `start-end` ranges within `1..65535`, up to 32 segments, max 128 bytes.
- **Networks (`network`):** `tcp` and/or `udp`.
- **Protocols (`protocol`):** allowlisted values `http`, `tls`, `quic`, `bittorrent`.

## Update and delete safely

- **Update:** send `PUT /routing/templates/{id}` with `{"revision": <current>, "name": "...", "match": {...}}`. If the template is referenced by the member's saved routing plan, the backend validates the full active routing graph before committing and wakes fleet reconciliation on success.
- **Delete:** send `DELETE /routing/templates/{id}?revision=<current>`. If any saved routing choice still references `{id}`, the server returns HTTP 409 with code `ROUTING_TEMPLATE_IN_USE` and leaves the template intact. Update and save the routing plan first, wait for the operation receipt to settle, then delete the template.
- **Revision conflicts (`409`):** re-read `GET /routing/templates` (or `GET /diy`) to obtain the latest `revision` before retrying.
