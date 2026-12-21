<script setup lang="ts">
defineProps<{
  tone?: 'accent' | 'success' | 'warning' | 'amber' | 'orange' | 'red' | 'darkred'
  compact?: boolean
}>()
</script>

<template>
  <section class="adv-hero" :class="{ 'adv-hero--compact': compact }" :data-tone="tone ?? 'accent'">
    <div class="adv-hero__ambient" aria-hidden="true" />
    <div class="adv-hero__grid" aria-hidden="true" />
    <div class="adv-hero__body">
      <div class="adv-hero__copy">
        <div v-if="$slots.badge" class="adv-hero__slot adv-hero__slot--1">
          <slot name="badge" />
        </div>
        <div class="adv-hero__slot adv-hero__slot--2">
          <slot name="title" />
        </div>
        <div v-if="$slots.subtitle" class="adv-hero__slot adv-hero__slot--3">
          <slot name="subtitle" />
        </div>
        <div v-if="$slots.meta" class="adv-hero__slot adv-hero__slot--4">
          <slot name="meta" />
        </div>
        <div v-if="$slots.actions" class="adv-hero__slot adv-hero__slot--4">
          <slot name="actions" />
        </div>
      </div>
      <div v-if="$slots.visual" class="adv-hero__visual adv-hero__slot adv-hero__slot--2">
        <slot name="visual" />
      </div>
    </div>
  </section>
</template>

<style scoped>
.adv-hero {
  --hero-color: var(--accent, #8bd9e6);
  --hero-color-2: var(--success, #90d4b2);
  position: relative;
  overflow: hidden;
  border-radius: var(--radius-panel, 20px);
  border: 1px solid color-mix(in srgb, var(--hero-color) 28%, var(--line));
  background:
    linear-gradient(145deg, color-mix(in srgb, var(--hero-color) 11%, var(--surface-raised)), var(--surface) 62%),
    var(--surface);
  padding: clamp(1rem, 3vw, 1.5rem);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.08), 0 18px 40px -28px rgb(0 0 0 / 0.72);
  transition: border-color 220ms var(--ease-out);
}
.adv-hero--compact { padding: .85rem 1rem; border-radius: var(--radius-inner, 14px); }
.adv-hero[data-tone='success'] { --hero-color: var(--success, #90d4b2); --hero-color-2: var(--accent, #8bd9e6); }
.adv-hero[data-tone='warning'],
.adv-hero[data-tone='amber'] { --hero-color: #f59e0b; --hero-color-2: var(--warning, #e3c18b); }
.adv-hero[data-tone='orange'] { --hero-color: #f97316; --hero-color-2: #f59e0b; }
.adv-hero[data-tone='red'] { --hero-color: #ef4444; --hero-color-2: #f97316; }
.adv-hero[data-tone='darkred'] { --hero-color: #dc2626; --hero-color-2: #ef4444; }

.adv-hero__ambient {
  position: absolute;
  inset: -40% -20% auto auto;
  width: 24rem;
  height: 24rem;
  border-radius: 999px;
  pointer-events: none;
  background: radial-gradient(circle, color-mix(in srgb, var(--hero-color) 32%, transparent), color-mix(in srgb, var(--hero-color-2) 10%, transparent) 45%, transparent 72%);
  opacity: 0.7;
  transform: translate3d(0, 0, 0);
}
.adv-hero__grid {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background-image:
    linear-gradient(to right, rgb(255 255 255 / 0.03) 1px, transparent 1px),
    linear-gradient(to bottom, rgb(255 255 255 / 0.03) 1px, transparent 1px);
  background-size: 28px 28px;
  mask-image: linear-gradient(120deg, transparent 8%, rgb(0 0 0 / 0.6) 60%, rgb(0 0 0 / 0.95));
}
.adv-hero__body {
  position: relative;
  z-index: 1;
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(132px, 196px);
  align-items: center;
  gap: 1rem 1.25rem;
}
.adv-hero--compact .adv-hero__body { grid-template-columns: minmax(0, 1fr) minmax(112px, 156px); gap: .75rem 1rem; }
.adv-hero__copy { display: grid; gap: .45rem; min-width: 0; }
.adv-hero__visual { display: grid; place-items: center; width: 100%; min-width: 0; }
.adv-hero :deep(h1),
.adv-hero :deep(h2) { margin: 0; line-height: 1.15; letter-spacing: var(--page-title-tracking, -0.03em); }
.adv-hero :deep(h1) { font-size: clamp(1.3rem, 2.4vw, 1.75rem); font-weight: 700; color: var(--text-strong, #f6fafd); }
.adv-hero :deep(p) { margin: 0; color: var(--text-muted); }

@media (max-width: 560px) {
  .adv-hero__body { grid-template-columns: minmax(0, 1fr); }
  .adv-hero__visual { order: -1; max-width: 176px; justify-self: center; }
  .adv-hero--compact .adv-hero__visual { display: none; }
}

@media (prefers-reduced-motion: no-preference) {
  .adv-hero__ambient { animation: adv-ambient-drift 11s ease-in-out infinite alternate; }
  .adv-hero__slot { animation: adv-slot-in 320ms cubic-bezier(0.2, 0, 0, 1) both; }
  .adv-hero__slot--1 { animation-delay: 0ms; }
  .adv-hero__slot--2 { animation-delay: 70ms; }
  .adv-hero__slot--3 { animation-delay: 140ms; }
  .adv-hero__slot--4 { animation-delay: 210ms; }
}
@media (prefers-reduced-motion: reduce) {
  .adv-hero__slot { animation: adv-fade-in 200ms ease-out both; }
}
@keyframes adv-slot-in {
  from { opacity: 0; transform: translate3d(0, 12px, 0); }
  to { opacity: 1; transform: translate3d(0, 0, 0); }
}
@keyframes adv-fade-in {
  from { opacity: 0; }
  to { opacity: 1; }
}
@keyframes adv-ambient-drift {
  from { transform: translate3d(-12px, 6px, 0) scale(1); opacity: 0.56; }
  to { transform: translate3d(16px, -10px, 0) scale(1.08); opacity: 0.85; }
}
</style>
