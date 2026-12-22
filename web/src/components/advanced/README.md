# Advanced Feature Hero Components

Reusable, reduced-motion-safe visual hero shells and vector animations shared across member advanced-feature routes (`/advanced`, `/advanced/diy`, `/advanced/fingerprint`, `/advanced/eim-nat`, `/advanced/abuse-score`, `/abuse-logs`).

- `AdvancedFeatureHero.vue`: Theme-aligned hero card container with GPU-composited radial glow, subtle grid backdrop, staggered entrance transitions, and tone tokens (`accent`, `success`, `warning`, `amber`, `orange`, `red`, `darkred`).
- `NetworkHeroScene.vue`: Animated SVG scenes for `diy` (multi-lane exit routing), `fingerprint` (scanline + OS/cellular-reactive TTL/MSS/WIN header bars and signal arcs), and `eim-nat` (toggle-reactive full-cone vs restricted UDP mapping).
- `ShieldHeroScene.vue`: Animated SVG scenes for `hub` (orbiting control-plane shield) and `abuse` (live radial risk arc gauge + radar ping + heartbeat trace).
- `FingerprintOsSelector.vue`: Accessible OS/mode radio group (`off`, featured `adaptive`, and balanced 3-column `win11`/`apple`/`linux` cards) with a shared `motion-v` `layout-id` selection ring.
- `FingerprintNetworkSwitch.vue`: Accessible segmented switch with arrow-key navigation and a spring `motion-v` `layout-id` indicator. Offers `normal` (Wi-Fi/Ethernet, MSS `1460`/`1440`) and `cellular` (4G/5G, MSS `1360`/`1220`) for static OS profiles, plus `passthrough` (follow client MSS with cross-family ±20 and MTU clamp) when `adaptive` is selected.
- `FingerprintPreview.vue`: Dual-mode SYN preview card: shows a static wire parameter grid, computed IPv4 `JA4T`, ordered TCP option chips, and XNU/sanitization notes for `win11`/`apple`/`linux`, or live client mirroring fields, active MSS policy, and reverse-proxy/UDP fallback notes for `adaptive`.
- `fingerprintProfiles.ts`: Unified 10-profile metadata (`off`, `win11`, `apple`, `linux`, `adaptive` + link variants), `ADAPTIVE_MIRROR_FIELDS`, and `splitFingerprintProfile` (with legacy `macos`/`ios`/`android` normalization), `composeFingerprintProfile`, `profileMSS`, and `profileJA4T` helpers.

## Invariants

- Animations use only GPU-composited properties (`transform`, `opacity`, `stroke-dashoffset`, `offset-distance`) with no WebGL/Three.js dependencies or independent JS timers.
- Motion is gated behind `@media (prefers-reduced-motion: no-preference)`; reduced-motion mode renders complete static poses with opacity-only fade-in.
