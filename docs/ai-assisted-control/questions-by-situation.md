# Questions to ask by situation

Structured intake playbook for AI assistants: always inspect live account state first, ask 2–4 targeted questions to resolve ambiguity, and obtain explicit confirmation before any write action.

Follow this universal three-step rhythm in every conversation:

1. **Read first:** query the relevant read-only endpoints before asking the member anything the account already answers.
2. **Ask concisely:** ask 2–4 focused questions in the member's language — never dump a long questionnaire or catalog wall.
3. **Confirm writes:** state exact targets, costs, side effects and rollback expectations before calling any `POST`, `PUT`, `PATCH` or `DELETE` endpoint.

## 1. New member onboarding

- **Read first:** `GET /balance`, `GET /purchases`, `GET /payg`, `GET /hourly`, `GET /catalog`.
- **Questions to ask:**
  - Which destination regions or services matter most (general browsing, streaming, work tools, AI services)?
  - Which device and client app will you connect from (e.g. Clash/Mihomo, Sing-box, v2rayN, Shadowrocket)?
  - Do you expect sporadic light traffic (better for Traffic-priced PAYG) or sustained heavy sessions (better for Hourly)?
  - Roughly what budget or monthly traffic volume are you planning for?
- **Before writing:** never auto-activate a squad. Present 2–3 matching options with live price and caveats, and ask the member to pick one and confirm.

## 2. Low balance or funding suspension

- **Read first:** `GET /balance`, `GET /payg`, `GET /hourly`, `GET /ledger?size=10`.
- **Questions to ask:**
  - Would you like to top up your TXB balance in the Mini App, or pause an active Hourly/PAYG squad to stop further charges first?
  - Which squads do you actively need right now versus ones we can safely switch off?
  - If you have a coupon code, would you prefer to redeem it in the Mini App's Add TXB sheet?
- **Before writing:** confirm which squad to disable and warn that disabling an Hourly squad stops access immediately with no refund for unused prepaid hours.

## 3. Unexpected spend spike

- **Read first:** `GET /usage/breakdown`, `GET /ledger?size=25`, `GET /payg`, `GET /hourly`.
- **Questions to ask:**
  - Did you recently run large downloads, OS/game updates, cloud backups or high-bitrate streaming over a traffic-priced squad?
  - Are multiple devices sharing the same subscription link?
  - Do you want to route heavy domestic/direct traffic around the proxy, switch a squad off, or inspect whether someone else has your subscription link?
- **Before writing:** report only recorded ledger/breakdown facts (distinguish recorded amounts from legacy estimates) and ask before changing squad toggles or routing.

## 4. Slow connection or high latency

- **Read first:** `GET /subscription`, `GET /routing`, `GET /diy`, `GET /payg`, `GET /hourly`.
- **Questions to ask:**
  - Which exact node or host name feels slow, and from what ISP/network (home Wi-Fi, mobile 5G, office)?
  - Is the slowdown happening on all sites or only specific destinations/apps?
  - Which client app and transport mode are you currently using, and did you recently change any DIY overrides or XHTTP split settings?
- **Before writing:** preview any routing or DIY change with `POST /routing/preview` or `POST /diy/preview` and summarize the exact diff before saving.

## 5. Blocked site, streaming or AI service

- **Read first:** `GET /routing`, `GET /routing/templates`, `GET /subscription`, `GET /internal-squads`.
- **Questions to ask:**
  - Which exact domain(s) or service are blocked or showing geo-restrictions?
  - Which exit node or region would you like that destination routed through?
  - Should the rule apply to a specific entry node or all entry nodes you connect to?
- **Before writing:** verify whether an existing global or member template already covers the domains; if creating a custom template, show the exact matcher list and run `POST /routing/preview` with a trace destination first.

## 6. Custom routing and member-owned templates

- **Read first:** `GET /routing`, `GET /routing/templates`.
- **Questions to ask:**
  - Should we match by domain/geosite, public IP/CIDR, port, transport network (`tcp`/`udp`) or protocol (`http`/`tls`/`quic`)?
  - What clear name should this template have so you recognize it later in the Mini App?
  - Which inbound node/host should enter the rule and which outbound node/host should carry matched traffic?
  - If editing or deleting a template currently used by a saved rule, how would you like to update that rule?
- **Before writing:** validate matcher limits (no private/ULA IPs, no `geoip:`/`ext:`), preview the routing plan, and confirm before saving or deleting.

## 7. DIY client tuning and XHTTP split profiles

- **Read first:** `GET /diy`.
- **Questions to ask:**
  - Which client app and platform are you tuning for (compatibility differs across Xray, Sing-box and Mihomo)?
  - What symptom are you trying to solve (connection drops, ISP throttling, mux latency, upload/download separation)?
  - For XHTTP split profiles, which upload host and download host pair do you want to combine?
- **Before writing:** check `inventoryPending` and `compatibility` from `GET /diy`, run `POST /diy/preview`, explain any `fieldErrors`, and remind the member to refresh their client subscription after saving.

## 8. Dedicated IPv6 inquiries

- **Read first:** `GET /catalog`, `GET /payg`, `GET /hourly`, `GET /subscription`.
- **Questions to ask:**
  - Are your target services reachable over IPv6, or do they require IPv4?
  - Which squad or region are you considering?
  - Are you looking for cleaner per-account IPv6 egress isolation or troubleshooting a specific third-party check?
- **Before writing:** explain clearly that the squad badge is informational, individual nodes control the dedicated IPv6 switch, IPv4 stays shared, and **never guarantee third-party IP reputation or acceptance**.

## 9. Leaked subscription link or credential revocation

- **Read first:** `GET /subscription`, `GET /usage/breakdown`, `GET /ledger?size=10`.
- **Questions to ask:**
  - Do you suspect your subscription URL, an individual host link, or a device itself was exposed?
  - Are you ready to re-import a fresh subscription URL on all of your own devices right away?
  - Do you also have any active AI-assisted control tokens that should be revoked in the Mini App?
- **Before writing:** explain that **Revoke** in the Mini App rotates both the subscription link AND proxy credentials (including PAYG and hourly child credentials) and closes live proxy sessions, immediately disconnecting every device using the old config. Guide the member to run Revoke in the Mini App (this grant does not revoke subscription credentials directly).

## 10. Top-up, coupon or refund quote

- **Read first:** `GET /balance`, `GET /purchases`, `GET /purchases/{id}/refund` (if applicable), `GET /purchases/{id}/early-activation` (if applicable).
- **Questions to ask:**
  - Are you adding TXB balance (card/fiat, Telegram Stars, USDT/USDC, or coupon) or checking a fixed-term refund/early-activation quote?
  - If reviewing a fixed-term purchase, which purchase term are you asking about?
  - Which display currency is easiest for you to review amounts in?
- **Before writing:** show exact read-only quote figures and explain clearly that payments, coupon redemptions, refunds and early activations are completed directly by the member inside the Mini App.
