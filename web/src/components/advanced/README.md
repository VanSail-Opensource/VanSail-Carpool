# Advanced Feature Hero Components

Reusable, reduced-motion-safe visual hero shells and vector animations shared across member advanced-feature routes (`/advanced`, `/advanced/diy`, `/advanced/fingerprint`, `/advanced/eim-nat`, `/advanced/abuse-score`, `/abuse-logs`).

- `AdvancedFeatureHero.vue`: Theme-aligned hero card container with GPU-composited radial glow, subtle grid backdrop, staggered entrance transitions, and tone tokens (`accent`, `success`, `warning`, `amber`, `orange`, `red`, `darkred`).
- `NetworkHeroScene.vue`: Animated SVG scenes for `diy` (multi-lane exit routing), `fingerprint` (scanline + OS/cellular-reactive TTL/MSS/WIN header bars and signal arcs), and `eim-nat` (toggle-reactive full-cone vs restricted UDP mapping).
- `ShieldHeroScene.vue`: Animated SVG scenes for `hub` (orbiting control-plane shield) and `abuse` (live radial risk arc gauge + radar ping + heartbeat trace).
- `FingerprintNetworkSwitch.vue`: Accessible segmented switch between `normal` (Wi-Fi/Ethernet, MSS `1460`/`1440`) and `cellular` (4G/5G, MSS `1360`/`1220`) using a spring `motion-v` `layout-id` indicator.
- `FingerprintPreview.vue`: Live wire SYN preview card showing computed IPv4 `JA4T` signature, ordered TCP option chips, and the Apple XNU / kernel `tcp_rmem` accuracy note.
- `fingerprintProfiles.ts`: Shared OS/network profile metadata plus `splitFingerprintProfile`, `composeFingerprintProfile`, `profileMSS`, and `profileJA4T` helpers.

## Invariants

- Animations use only GPU-composited properties (`transform`, `opacity`, `stroke-dashoffset`, `offset-distance`) with no WebGL/Three.js dependencies or independent JS timers.
- Motion is gated behind `@media (prefers-reduced-motion: no-preference)`; reduced-motion mode renders complete static poses with opacity-only fade-in.
