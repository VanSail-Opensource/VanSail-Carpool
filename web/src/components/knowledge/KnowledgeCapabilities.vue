<script setup lang="ts">
import { useI18n } from '@/i18n'

const { t } = useI18n()
const items = [
  { icon: 'i-ph-eye-bold', title: 'knowledge.capabilityReadTitle', detail: 'knowledge.capabilityReadDetail' },
  { icon: 'i-ph-sliders-horizontal-bold', title: 'knowledge.capabilityManageTitle', detail: 'knowledge.capabilityManageDetail' },
  { icon: 'i-ph-shield-check-bold', title: 'knowledge.capabilitySpendTitle', detail: 'knowledge.capabilitySpendDetail' },
] as const
</script>

<template>
  <section class="knowledge-capabilities" aria-labelledby="control-capabilities">
    <h2 id="control-capabilities">{{ t('knowledge.capabilitiesTitle') }}</h2>
    <ul>
      <li v-for="item in items" :key="item.title">
        <span class="capability-icon" aria-hidden="true"><UIcon :name="item.icon" /></span>
        <div>
          <strong>{{ t(item.title) }}</strong>
          <p>{{ t(item.detail) }}</p>
        </div>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.knowledge-capabilities { display: grid; gap: .55rem; padding: .78rem .95rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); }
.knowledge-capabilities h2 { margin: 0; color: var(--text-faint); font-family: var(--font-mono); font-size: .66rem; font-weight: 700; letter-spacing: .1em; text-transform: uppercase; }
.knowledge-capabilities ul { display: grid; grid-template-columns: repeat(auto-fit, minmax(12rem, 1fr)); gap: .6rem 1.1rem; margin: 0; padding: 0; list-style: none; }
.knowledge-capabilities li { display: flex; align-items: flex-start; gap: .55rem; min-width: 0; }
.capability-icon { display: grid; flex: none; place-items: center; width: 1.75rem; height: 1.75rem; border-radius: .5rem; color: var(--accent); background: var(--accent-soft); }
.capability-icon :deep(.iconify) { font-size: .92rem; }
.knowledge-capabilities strong { display: block; color: var(--text); font-size: .82rem; font-weight: 650; line-height: 1.3; }
.knowledge-capabilities p { margin: .12rem 0 0; color: var(--text-muted); font-size: .75rem; line-height: 1.4; }
</style>
