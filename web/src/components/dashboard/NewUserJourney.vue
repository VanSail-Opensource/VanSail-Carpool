<script setup lang="ts">
import { useI18n } from '@/i18n'
import { useRouter } from 'vue-router'

const { t } = useI18n()
const router = useRouter()
const steps = [
  { key: 'addBalance', icon: 'i-ph-wallet-duotone' },
  { key: 'choose', icon: 'i-ph-compass-duotone' },
  { key: 'connect', icon: 'i-ph-plugs-connected-duotone' },
] as const
</script>

<template>
  <section class="new-user-journey section-block" :aria-label="t('dashboard.starterTitle')">
    <div class="new-user-journey__heading">
      <div>
        <p class="new-user-journey__eyebrow">{{ t('dashboard.starterCurrent') }}</p>
        <h2>{{ t('dashboard.starterTitle') }}</h2>
      </div>
      <UIcon name="i-ph-rocket-launch-duotone" class="new-user-journey__rocket" aria-hidden="true" />
    </div>
    <ol class="new-user-journey__steps">
      <li v-for="(step, index) in steps" :key="step.key" class="new-user-journey__step" :data-state="index === 0 ? 'current' : 'next'">
        <span class="new-user-journey__marker" aria-hidden="true">
          <span class="new-user-journey__pulse" v-if="index === 0" />
          <UIcon :name="step.icon" />
        </span>
        <span class="new-user-journey__copy">
          <strong>{{ t(`dashboard.starterSteps.${step.key}.title`) }}</strong>
          <small>{{ t(`dashboard.starterSteps.${step.key}.hint`) }}</small>
        </span>
        <UButton
          v-if="step.key === 'choose'"
          class="new-user-journey__action"
          color="neutral"
          variant="soft"
          trailing-icon="i-ph-arrow-right"
          :label="t('dashboard.starterExplore')"
          data-haptic="navigate"
          @click="router.push('/catalog')"
        />
      </li>
    </ol>
  </section>
</template>

<style scoped>
.new-user-journey { display: grid; gap: .85rem; overflow: hidden; }
.new-user-journey__heading { display: flex; align-items: flex-start; justify-content: space-between; gap: 1rem; }
.new-user-journey__eyebrow { margin: 0 0 .22rem; color: var(--accent); font: 700 .62rem var(--font-mono); letter-spacing: .11em; text-transform: uppercase; }
.new-user-journey__heading h2 { margin: 0; font-size: 1.02rem; letter-spacing: 0; }
.new-user-journey__rocket { color: var(--accent); font-size: 1.5rem; animation: new-user-float 4.4s ease-in-out infinite; }
.new-user-journey__steps { display: grid; gap: .1rem; margin: 0; padding: 0; list-style: none; }
.new-user-journey__step { position: relative; display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: center; gap: .65rem; min-width: 0; padding: .48rem 0; }
.new-user-journey__step + .new-user-journey__step::before { content: ''; position: absolute; top: -.55rem; left: .95rem; width: 1px; height: .7rem; background: var(--line); }
.new-user-journey__marker { position: relative; display: grid; place-items: center; width: 1.9rem; height: 1.9rem; border: 1px solid var(--line); border-radius: 50%; color: var(--text-faint); background: var(--surface-raised); font-size: .95rem; }
.new-user-journey__step[data-state='current'] .new-user-journey__marker { border-color: var(--accent-line); color: var(--accent); background: var(--accent-soft); }
.new-user-journey__pulse { position: absolute; inset: -.28rem; border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent); border-radius: 50%; animation: new-user-ping 2.6s var(--ease-out) infinite; }
.new-user-journey__copy { display: grid; gap: .12rem; min-width: 0; }
.new-user-journey__copy strong { font-size: .79rem; font-weight: 600; }
.new-user-journey__copy small { color: var(--text-muted); font-size: .71rem; line-height: 1.4; }
.new-user-journey__step[data-state='current'] .new-user-journey__copy strong { color: var(--accent-strong); }
.new-user-journey__action { flex: 0 0 auto; min-height: 36px; }
.new-user-journey__steps > * { animation: new-user-step-in 420ms var(--ease-out) both; }
.new-user-journey__steps > *:nth-child(2) { animation-delay: 70ms; }
.new-user-journey__steps > *:nth-child(3) { animation-delay: 140ms; }
@keyframes new-user-step-in { from { opacity: 0; transform: translateY(5px); } to { opacity: 1; transform: none; } }
@keyframes new-user-ping { 0% { opacity: 0; transform: scale(.72); } 35% { opacity: .65; } 100% { opacity: 0; transform: scale(1.22); } }
@keyframes new-user-float { 0%, 100% { transform: translateY(0); } 50% { transform: translateY(-3px); } }
@media (max-width: 480px) {
  .new-user-journey__step { grid-template-columns: auto minmax(0, 1fr); }
  .new-user-journey__action { grid-column: 1 / -1; margin-inline-start: 2.55rem; width: fit-content; }
}
@media (prefers-reduced-motion: reduce) {
  .new-user-journey__rocket, .new-user-journey__pulse, .new-user-journey__steps > * { animation: none; }
}
</style>
