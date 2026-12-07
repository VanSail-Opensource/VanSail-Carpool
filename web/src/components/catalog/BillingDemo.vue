<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '@/i18n'
import DemoPlayer from '@/components/common/DemoPlayer.vue'
import { billingDemoSteps, type BillingDemoMode } from './billingDemo'
import TrafficBillingScene from './TrafficBillingScene.vue'
import HourlyBillingScene from './HourlyBillingScene.vue'

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ mode: BillingDemoMode; returnFocus?: globalThis.HTMLElement | null }>()
const { t } = useI18n()
const steps = computed(() => billingDemoSteps[props.mode])
const pointKeys = ['first', 'second', 'third'] as const
const chapters = computed(() => steps.value.map(item => ({
  icon: item.icon, label: t(`payg.demo.${props.mode}.${item.id}`), detail: t(`payg.demo.${props.mode}.${item.id}Detail`),
  points: pointKeys.map((key, index) => ({ icon: item.points[index]!, label: t(`payg.demo.${props.mode}.${item.id}Points.${key}`) })),
})))
</script>

<template>
  <DemoPlayer v-model:open="open" :title="t(mode === 'traffic' ? 'payg.title' : 'hourly.title')" :description="t('payg.demo.example')" :chapters="chapters" :reset-key="mode" :return-focus="returnFocus" content-class="billing-demo" :billing-mode="mode">
    <template #default="{ step, phase, reducedMotion }">
      <div class="billing-demo__bar">
        <span class="billing-demo__example"><UIcon name="i-ph-flask-bold" aria-hidden="true" />{{ t('payg.demo.example') }}</span>
      </div>
      <TrafficBillingScene v-if="mode === 'traffic'" :step="step" :phase="phase" :reduced-motion="reducedMotion" />
      <HourlyBillingScene v-else :step="step" :phase="phase" :reduced-motion="reducedMotion" />
    </template>
  </DemoPlayer>
</template>

<style scoped>
.billing-demo__bar { display: flex; align-items: center; justify-content: space-between; padding: .75rem .9rem 0; }
.billing-demo__example {
  display: inline-flex;
  align-items: center;
  gap: .36rem;
  padding: .18rem .58rem;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--line) 85%, transparent);
  background: var(--surface);
  color: var(--text-muted);
  font-size: .75rem;
  font-weight: 550;
}
.billing-demo__example :deep(.iconify) { color: var(--accent); font-size: .88rem; }
</style>
