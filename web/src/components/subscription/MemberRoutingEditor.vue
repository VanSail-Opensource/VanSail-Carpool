<script setup lang="ts">
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { computed } from 'vue'
import { useI18n } from '@/i18n'
import OperationStatusNotice from '@/components/common/OperationStatusNotice.vue'
import { operationIsActive } from '@/composables/useOperationReceipt'
import MemberRoutingGraph from './MemberRoutingGraph.vue'
import RouteSpeedtestPanel from './RouteSpeedtestPanel.vue'
import RoutingSaveStatus from './RoutingSaveStatus.vue'
import { useMemberRouting } from './useMemberRouting'
import type { RoutingChoice, RoutingView } from '@/api/xnodeMember'

const props = defineProps<{ external?: boolean; initial?: RoutingView; disabled?: boolean; previewPaused?: boolean; saving?: boolean; pending?: boolean }>()
const emit = defineEmits<{ draft: [value: RoutingChoice[]]; refresh: []; save: [] }>()

const { t } = useI18n()
const state = useMemberRouting(props.external ? { initial: () => props.initial, onDraft: value => emit('draft', value), onRefresh: () => emit('refresh'), paused: () => !!props.previewPaused } : undefined)
const filtered = computed(() => state.choices.value.map((rule, index) => ({ rule, index })).filter(({ rule }) => !state.filterNode.value || rule.inboundNodeId === state.filterNode.value || rule.outboundNodeId === state.filterNode.value))
const graphNodes = computed(() => { const participating = new Set(state.choices.value.flatMap(choice => [choice.inboundNodeId, choice.outboundNodeId])); return state.current.value?.nodes.filter(node => participating.has(node.id)) ?? [] })
const rules = computed(() => filtered.value.map(({ rule, index }) => ({
  rule,
  index,
  inbound: state.current.value?.nodes.find(node => node.id === rule.inboundNodeId)?.name ?? '—',
  outbound: state.current.value?.nodes.find(node => node.id === rule.outboundNodeId)?.name ?? '—',
  template: state.templates.value.find(item => item.value === rule.templateId)?.label ?? '—',
})))
const statusLabel = computed(() => t(`managedRouting.routeState.${state.routeStatus.value}`))
const saveState = computed<'saving' | 'deploying' | 'pending' | null>(() => {
  if (props.saving || state.command.submitting.value) return 'saving'
  if (props.pending) return 'pending'
  const receipt = state.command.receipt.value
  if (receipt && operationIsActive(receipt.status)) return 'deploying'
  if (state.locked.value && state.current.value && !state.command.error.value) return 'deploying'
  return null
})
const canAdd = computed(() => !props.disabled && !state.locked.value && state.nodes.value.length >= 2 && state.templates.value.length > 0 && state.choices.value.length < 64)
</script>

<template>
  <section class="member-routing-editor grid gap-4 min-w-0" :class="{ 'section-block': !external }">
    <div v-if="!external" class="flex items-center justify-between gap-3"><h2>{{ t('memberNodes.routing') }}</h2><UButton :data-haptic="external ? 'action' : undefined" variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :aria-label="t('common.refresh')" :loading="state.loading.value" @click="state.load()" /></div>
    <p v-if="!external" class="text-sm text-muted">{{ t('managedRouting.description') }}</p>
    <UAlert v-if="state.error.value" color="warning" :title="state.error.value" />
    <OperationStatusNotice v-if="state.command.error.value || state.command.receipt.value && !operationIsActive(state.command.receipt.value.status)" :receipt="state.command.receipt.value" :error="state.command.error.value" :checking="state.command.checking.value" @refresh="state.command.refresh" />
    <LoadingPlaceholder v-if="state.loading.value" :variant="state.current.value ? 'compact' : 'form'" />
    <UButton :data-haptic="external ? 'action' : undefined" v-if="state.error.value" variant="outline" :label="t('common.tryAgain')" @click="state.load" />
    <template v-else-if="state.current.value">
      <UAlert v-if="state.current.value.plan.reason" color="warning" :title="t('managedRouting.disabled')" />
      <p v-if="!state.nodes.value.length" class="text-muted">{{ t('memberNodes.noNodes') }}</p>
      <template v-else>
        <div v-if="state.traceNodes.value.length" class="route-trace-controls grid grid-cols-1 gap-3 sm:grid-cols-3"><UFormField class="min-w-0" :label="t('managedRouting.previewFrom')"><USelect v-model="state.start.value" :items="state.traceNodes.value" icon="i-ph-computer-tower" class="w-full min-w-0" /></UFormField><UFormField class="min-w-0" :label="t('managedRouting.traceHost')"><USelect v-model="state.startEndpoint.value" :items="state.traceEndpoints.value" icon="i-ph-sign-in" :ui="{ value: 'whitespace-normal break-words', itemLabel: 'whitespace-normal break-words' }" class="w-full min-w-0" /></UFormField><UFormField class="min-w-0" :label="t('managedRouting.destination')"><UInput v-model="state.destination.value" icon="i-ph-globe" :placeholder="t('managedRouting.destinationHint')" class="w-full" /></UFormField></div>
        <div class="route-toolbar">
          <span class="route-toolbar__state" :data-status="state.routeStatus.value"><i aria-hidden="true" />{{ statusLabel }}</span>
          <span class="route-toolbar__count">{{ t('managedRouting.ruleCount', { count: state.choices.value.length }) }}</span>
        </div>
        <MemberRoutingGraph v-if="graphNodes.length" :nodes="graphNodes" :paths="state.paths.value" :trace="state.trace.value" :selected="state.filterNode.value" :choices="state.choices.value" :endpoints="state.endpoints.value" :templates="state.current.value.templates" :status="state.routeStatus.value" :busy="saveState === 'saving' || saveState === 'deploying'" @select="state.selectNode" />
        <RouteSpeedtestPanel v-if="state.traceNodes.value.length" :eligible="state.canSpeedtest.value" :nodes="state.current.value.nodes" :endpoints="state.endpoints.value" :request="{ revision: state.current.value.plan.revision, start: state.start.value, startEndpointId: state.startEndpoint.value, destination: { domain: state.destination.value, ip: state.destination.value, port: 443, network: 'tcp' } }" />
        <UButton :data-haptic="external ? 'action' : undefined" v-if="state.filterNode.value" class="justify-self-start" color="neutral" variant="ghost" :label="t('managedRouting.showAll')" @click="state.filterNode.value = ''" />
        <form class="grid gap-3" @submit.prevent="external ? emit('save') : state.save()">
          <fieldset v-for="row in rules" :key="row.rule.id" :disabled="state.locked.value || disabled" class="route-rule">
            <legend class="sr-only">{{ t('managedRouting.ruleNumber', { number: row.index + 1 }) }}</legend>
            <div class="route-rule__header">
              <span class="route-rule__index" aria-hidden="true">{{ row.index + 1 }}</span>
              <span class="route-rule__summary" :aria-label="t('managedRouting.ruleNumber', { number: row.index + 1 })">
                <span>{{ row.inbound }}</span>
                <UIcon name="i-ph-arrow-right" aria-hidden="true" />
                <span class="route-rule__template">{{ row.template }}</span>
                <UIcon name="i-ph-arrow-right" aria-hidden="true" />
                <span>{{ row.outbound }}</span>
              </span>
              <span class="route-rule__actions">
                <UButton :data-haptic="external ? 'action' : undefined" type="button" variant="ghost" color="neutral" icon="i-ph-arrow-up" :aria-label="t('managedRouting.moveUp')" :disabled="row.index === 0" @click="state.move(row.index, -1)" />
                <UButton :data-haptic="external ? 'action' : undefined" type="button" variant="ghost" color="neutral" icon="i-ph-arrow-down" :aria-label="t('managedRouting.moveDown')" :disabled="row.index === state.choices.value.length - 1" @click="state.move(row.index, 1)" />
                <UButton :data-haptic="external ? 'action' : undefined" type="button" variant="ghost" color="neutral" icon="i-ph-trash-bold" :aria-label="t('common.delete')" @click="state.choices.value.splice(row.index, 1)" />
              </span>
            </div>
            <div class="grid grid-cols-1 gap-2 md:grid-cols-3">
              <UFormField :label="t('managedRouting.inboundHost')"><USelect :model-value="row.rule.inboundEndpointId" :items="state.endpointItems.value.filter(endpoint => endpoint.nodeId !== row.rule.outboundNodeId)" icon="i-ph-sign-in" :ui="{ value: 'whitespace-normal break-words', itemLabel: 'whitespace-normal break-words' }" class="w-full" @update:model-value="state.setEndpoint(row.rule, 'inbound', $event)" /></UFormField>
              <UFormField :label="t('memberNodes.template')"><USelect v-model="row.rule.templateId" :items="state.templates.value" icon="i-ph-funnel" class="w-full" /></UFormField>
              <UFormField :label="t('managedRouting.outboundHost')"><USelect :model-value="row.rule.outboundEndpointId" :items="state.endpointItems.value.filter(endpoint => endpoint.nodeId !== row.rule.inboundNodeId)" icon="i-ph-sign-out" :ui="{ value: 'whitespace-normal break-words', itemLabel: 'whitespace-normal break-words' }" class="w-full" @update:model-value="state.setEndpoint(row.rule, 'outbound', $event)" /></UFormField>
            </div>
          </fieldset>
          <p v-if="!state.choices.value.length" class="text-sm text-muted">{{ t('managedRouting.empty') }}</p>
          <p v-if="!state.templates.value.length" class="text-sm text-muted">{{ t('managedRouting.noTemplates') }}</p>
          <UAlert v-if="state.previewError.value" color="warning" :title="state.previewError.value" />
          <RoutingSaveStatus v-if="saveState" :state="saveState" />
          <div v-if="!external" class="route-savebar">
            <span class="route-savebar__status" :data-status="state.routeStatus.value"><i aria-hidden="true" />{{ statusLabel }}</span>
            <div class="route-savebar__actions">
              <UButton :data-haptic="external ? 'action' : undefined" type="button" variant="outline" color="neutral" icon="i-ph-plus-bold" :label="t('managedRouting.add')" :disabled="!canAdd" @click="state.add" />
              <UButton :data-haptic="external ? 'action' : undefined" type="submit" :loading="state.command.submitting.value || state.previewing.value" :disabled="!state.canSave.value" :label="t('common.save')" />
            </div>
          </div>
          <UButton v-else :data-haptic="external ? 'action' : undefined" type="button" block variant="outline" color="neutral" icon="i-ph-plus-bold" :label="t('managedRouting.add')" :disabled="!canAdd" @click="state.add" />
        </form>
      </template>
    </template>
  </section>
</template>

<style scoped>
.route-trace-controls { padding-bottom: .9rem; border-bottom: 1px solid var(--line); }
.route-toolbar { display: flex; align-items: center; justify-content: space-between; gap: .6rem; min-width: 0; }
.route-toolbar__state, .route-savebar__status { display: inline-flex; align-items: center; gap: .38rem; min-width: 0; color: var(--text-muted); font-size: .69rem; font-weight: 650; letter-spacing: .045em; text-transform: uppercase; }
.route-toolbar__state i, .route-savebar__status i { width: .4rem; height: .4rem; flex: 0 0 auto; border-radius: 50%; background: var(--ui-text-dimmed); }
.route-toolbar__state[data-status='active'] i, .route-savebar__status[data-status='active'] i { background: var(--ui-success); }
.route-toolbar__state[data-status='draft'] i, .route-savebar__status[data-status='draft'] i { background: var(--ui-warning); }
.route-toolbar__state[data-status='deploying'] i, .route-savebar__status[data-status='deploying'] i { background: var(--ui-warning); animation: route-checking 1.1s ease-in-out infinite; }
.route-toolbar__state[data-status='checking'] i, .route-savebar__status[data-status='checking'] i { background: var(--ui-warning); animation: route-checking 1.1s ease-in-out infinite; }
.route-toolbar__state[data-status='error'] i, .route-savebar__status[data-status='error'] i { background: var(--ui-error); }
.route-toolbar__count { color: var(--text-faint); font: .66rem var(--font-mono); white-space: nowrap; }
.route-rule { min-width: 0; display: grid; gap: .7rem; padding: .75rem .8rem .85rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: color-mix(in srgb, var(--surface-raised) 62%, transparent); transition: border-color .18s var(--ease-out), background-color .18s var(--ease-out); }
.route-rule:focus-within { border-color: var(--accent-line); background: var(--surface-raised); }
.route-rule__header { display: flex; align-items: center; gap: .5rem; min-width: 0; }
.route-rule__index { display: grid; place-items: center; width: 1.35rem; height: 1.35rem; flex: 0 0 auto; border: 1px solid var(--accent-line); border-radius: 50%; color: var(--accent); background: var(--accent-soft); font: 600 .68rem var(--font-mono); }
.route-rule__summary { display: flex; align-items: center; gap: .25rem; flex: 1 1 auto; min-width: 0; color: var(--text-muted); font-size: .71rem; }
.route-rule__summary > span { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.route-rule__summary :deep(.iconify) { flex: 0 0 auto; color: var(--text-faint); font-size: .72rem; }
.route-rule__summary .route-rule__template { color: var(--accent); }
.route-rule__actions { display: flex; flex: 0 0 auto; gap: .05rem; margin-inline-start: auto; }
.route-rule__actions :deep(button) { min-width: 32px; min-height: 32px; }
.route-savebar { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: .6rem; padding-top: .8rem; border-top: 1px solid var(--line); }
.route-savebar__actions { display: flex; gap: .4rem; margin-inline-start: auto; }
@keyframes route-checking { 0%, 100% { opacity: .4; } 50% { opacity: 1; } }
@media (max-width: 599px) {
  .route-rule__header { flex-wrap: wrap; align-items: flex-start; }
  .route-rule__summary { order: 3; flex-basis: 100%; }
  .route-savebar__actions { display: grid; width: 100%; grid-template-columns: 1fr 1fr; }
  .route-savebar__actions :deep(button) { min-width: 0; }
}
@media (prefers-reduced-motion: reduce) {
  .route-rule { transition: none; }
  .route-toolbar__state i, .route-savebar__status i { animation: none; }
}
</style>
