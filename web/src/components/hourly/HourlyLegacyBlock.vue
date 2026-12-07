<script setup lang="ts">
import { useI18n } from '@/i18n'

const { t } = useI18n()
</script>

<template>
  <section class="hourly-legacy" data-hourly-legacy aria-labelledby="hourly-legacy-title">
    <div class="hourly-legacy__content">
      <span class="hourly-legacy__lock" aria-hidden="true"><UIcon name="i-ph-lock-key" /></span>
      <span class="hourly-legacy__eyebrow">{{ t('hourly.legacyLabel') }}</span>
      <h3 id="hourly-legacy-title">{{ t('hourly.legacyTitle') }}</h3>
      <p>{{ t('hourly.legacyBlocked') }}</p>
      <small>{{ t('hourly.legacyDetail') }}</small>
    </div>
  </section>
</template>

<style scoped>
.hourly-legacy {
  position: relative;
  display: grid;
  place-items: center;
  width: 100%;
  min-height: 13rem;
  overflow: hidden;
  padding: clamp(1.5rem, 4vw, 2.2rem);
  border: 1px solid var(--line);
  border-radius: var(--radius-panel);
  background: radial-gradient(75% 80% at 50% 0%, color-mix(in srgb, var(--accent) 12%, transparent), transparent 68%), var(--surface);
}
.hourly-legacy__content { display: grid; justify-items: center; gap: 0.5rem; max-width: 34rem; text-align: center; }
.hourly-legacy__lock {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 3rem;
  height: 3rem;
  border-radius: 50%;
  color: var(--accent-strong);
  background: var(--accent-soft);
  border: 1px solid var(--accent-line);
  font-size: 1.35rem;
}
.hourly-legacy__eyebrow {
  padding: 0.14rem 0.55rem;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--accent) 26%, var(--line));
  background: color-mix(in srgb, var(--accent-soft) 50%, var(--canvas-soft));
  color: var(--accent-strong);
  font: 600 0.75rem var(--font-mono);
}
.hourly-legacy h3 { margin: 0.1rem 0 0; font-size: 1.08rem; font-weight: 650; color: var(--text-strong); text-wrap: balance; }
.hourly-legacy p { margin: 0; color: var(--text); font-size: 0.875rem; line-height: 1.5; text-wrap: pretty; }
.hourly-legacy small { color: var(--text-muted); font-size: 0.78rem; line-height: 1.45; text-wrap: pretty; }
</style>
