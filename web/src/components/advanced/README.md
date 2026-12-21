# Advanced Feature Hero Components

Reusable, reduced-motion-safe visual hero shells and vector animations shared across member advanced-feature routes (`/advanced`, `/advanced/diy`, `/advanced/fingerprint`, `/advanced/eim-nat`, `/advanced/abuse-score`, `/abuse-logs`).

- `AdvancedFeatureHero.vue`: Theme-aligned hero card container with GPU-composited radial glow, subtle grid backdrop, staggered entrance transitions, and tone tokens (`accent`, `success`, `warning`, `amber`, `orange`, `red`, `darkred`).
- `NetworkHeroScene.vue`: Animated SVG scenes for `diy` (multi-lane exit routing), `fingerprint` (scanline + state-reactive TTL/MSS/WIN header bars), and `eim-nat` (toggle-reactive full-cone vs restricted UDP mapping).
- `ShieldHeroScene.vue`: Animated SVG scenes for `hub` (orbiting control-plane shield) and `abuse` (live radial risk arc gauge + radar ping + heartbeat trace).

## Invariants

- Animations use only GPU-composited properties (`transform`, `opacity`, `stroke-dashoffset`, `offset-distance`) with no WebGL/Three.js dependencies or independent JS timers.
- Motion is gated behind `@media (prefers-reduced-motion: no-preference)`; reduced-motion mode renders complete static poses with opacity-only fade-in.
