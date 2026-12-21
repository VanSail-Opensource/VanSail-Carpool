<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from 'vue'
import { z } from 'zod'
import { adminAdvancedApi } from '@/api/advanced'
import type { XNode, XNodeMetrics } from '@/api/xnode'
import { localizedError, useI18n } from '@/i18n'

const props = defineProps<{ nodes: XNode[]; metrics: XNodeMetrics | null }>()
const { t } = useI18n()

const policySchema = z.object({
  mode: z.enum(['off', 'on']),
  intercept: z.number().finite(),
  p2p_mode: z.enum(['allow', 'isolate', 'block']),
}).passthrough()

const policy = ref<Record<string, unknown> | null>(null)
const loading = shallowRef(true)
const saving = shallowRef(false)
const error = shallowRef<string | null>(null)
const message = shallowRef<string | null>(null)

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    policy.value = await adminAdvancedApi.abusePolicy()
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

async function save(): Promise<void> {
  if (!policy.value || saving.value) return
  const parsed = policySchema.safeParse(policy.value)
  if (!parsed.success) {
    error.value = t('xnode.saveFailed')
    return
  }
  saving.value = true
  error.value = null
  message.value = null
  try {
    policy.value = await adminAdvancedApi.saveAbusePolicy(parsed.data)
    message.value = t('advanced.admin.pushSuccess')
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.saveFailed')
  } finally {
    saving.value = false
  }
}

const isOn = computed({
  get: () => policy.value?.mode === 'on',
  set: (v: boolean) => { if (policy.value) policy.value.mode = v ? 'on' : 'off' },
})
const p2pOptions = computed(() => ['allow', 'isolate', 'block'].map(value => ({ value, label: t(`advanced.admin.p2pModes.${value}`) })))
const exitSummary = computed(() => {
  const reports = new Map(props.metrics?.nodes.map(n => [n.nodeId, n.capabilities ?? []]) ?? [])
  return props.nodes.map(node => {
    const caps = reports.get(node.id) ?? []
    return {
      id: node.id,
      name: node.name,
      block: caps.includes('builtin_block_outbound_v1'),
      warp: caps.includes('warp_outbound_v1'),
    }
  })
})

onMounted(() => void load())
</script>

<template>
  <section class="abuse-policy-card">
    <header class="flex items-center justify-between gap-3 flex-wrap">
      <h3>{{ t('advanced.admin.policyTitle') }}</h3>
      <UButton variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :loading="loading" :aria-label="t('common.refresh')" @click="load" />
    </header>
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <UAlert v-if="message" color="success" variant="soft" :title="message" />
    <template v-if="policy">
      <div class="policy-grid">
        <UFormField :label="t('advanced.admin.policyMode')">
          <div class="flex items-center gap-3">
            <USwitch v-model="isOn" :label="isOn ? t('advanced.admin.modeOn') : t('advanced.admin.modeOff')" />
          </div>
        </UFormField>
        <UFormField :label="t('advanced.admin.p2pMode')">
          <USelect v-model="(policy.p2p_mode as string)" :items="p2pOptions" class="w-full" />
        </UFormField>
        <UFormField :label="t('advanced.admin.intercept')">
          <UInput v-model.number="(policy.intercept as number)" type="number" step="0.05" class="w-full font-mono" />
        </UFormField>
      </div>
      <div class="flex justify-end">
        <UButton color="primary" :loading="saving" :label="t('advanced.admin.pushButton')" @click="save" />
      </div>
    </template>

    <div class="exit-matrix">
      <h4>{{ t('advanced.admin.builtinExitsTitle') }}</h4>
      <div class="exit-grid">
        <div v-for="item in exitSummary" :key="item.id" class="exit-chip">
          <strong class="truncate">{{ item.name }}</strong>
          <div class="flex gap-1.5 flex-wrap">
            <UBadge :color="item.block ? 'success' : 'neutral'" variant="subtle" size="xs">_xnode_block</UBadge>
            <UBadge :color="item.warp ? 'warning' : 'neutral'" variant="subtle" size="xs">_xnode_warp</UBadge>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.abuse-policy-card { display: grid; gap: 1rem; padding: 1rem; border: 1px solid var(--line); border-radius: 12px; background: var(--surface-raised); }
.abuse-policy-card h3, .abuse-policy-card h4 { margin: 0; font-weight: 650; }
.policy-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 1rem; }
.exit-matrix { display: grid; gap: .6rem; padding-top: .75rem; border-top: 1px solid var(--line); }
.exit-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: .5rem; }
.exit-chip { display: grid; gap: .3rem; padding: .6rem .75rem; border: 1px solid var(--line); border-radius: 8px; }
</style>
