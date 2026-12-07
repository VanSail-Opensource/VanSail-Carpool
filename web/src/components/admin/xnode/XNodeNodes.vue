<script setup lang="ts">
import { computed, onScopeDispose, reactive, ref, shallowRef, toRaw, useId, watch } from 'vue'
import { xnodeApi, type XNode, type XNodeWrite, type XNodeConfiguration, type XNodeSettings, type XNodeMetrics, type XNodeEnrollment, type XNodeEndpoint } from '@/api/xnode'
import { localizedError, useI18n } from '@/i18n'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import XNodeOperationalSettings from './XNodeOperationalSettings.vue'
import XNodePricingCostSettings from './XNodePricingCostSettings.vue'
import XNodeRemovalDialog from './XNodeRemovalDialog.vue'
import XNodeCommands from './XNodeCommands.vue'
import XNodeReverseProxySettings from './XNodeReverseProxySettings.vue'
import { createLatestRequest } from '@/utils/latestRequest'
import { cloneForEditing, createUuid } from '@/utils/browserCompatibility'
import XNodeInventory from './XNodeInventory.vue'

const props = defineProps<{ nodes: XNode[]; endpoints: XNodeEndpoint[]; configurations: XNodeConfiguration[]; metrics: XNodeMetrics | null; busy: boolean; saveError?: string | null; perform: (action: () => Promise<unknown>) => Promise<boolean> }>()
const emit = defineEmits<{ refresh: []; configurations: [] }>()
const removing = shallowRef<XNode | null>(null)
const { t } = useI18n()
const nodeFormId = useId()
const editing = shallowRef(false)
const submitting = shallowRef(false)
const blocked = computed(() => props.busy || submitting.value)
let active = true
const loading = shallowRef(false)
const loaded = shallowRef(false)
const latest = createLatestRequest()
const enrollmentLatest = createLatestRequest()
const enrollingId = shallowRef('')
const enrollmentNode = shallowRef('')
let controller: InstanceType<typeof globalThis.AbortController> | undefined
watch(editing, open => { if (!open) { controller?.abort(); latest.invalidate() } })
onScopeDispose(() => { active = false; controller?.abort(); latest.dispose(); enrollmentLatest.dispose(); enrollment.value = null })
const settingsValid = shallowRef(true)
const reverseProxyValid = shallowRef(true)
const error = shallowRef<string | null>(null)
const enrollment = shallowRef<XNodeEnrollment | null>(null)
const commanding = shallowRef<XNode | null>(null)
const draft = reactive<Partial<XNodeWrite>>({})
let creationId = ''
const settings = ref<XNodeSettings>({ ddns: [], certificates: {}, inboundCertificates: {}, dns: {}, firewall: { enabled: false, protect: false } })
const certificateBaseline = shallowRef(''), loadedConfiguration = shallowRef(''), nodeRevision = shallowRef(0)
const savedCertificateIds = shallowRef<string[]>([])
const mode = computed<'normal' | 'reverse_proxy'>({
  get: () => (draft.mode ?? 'normal') as 'normal' | 'reverse_proxy',
  set: value => { draft.mode = value },
})
const entryNodeId = computed({
  get: () => draft.entryNodeId ?? '',
  set: (value: string) => { draft.entryNodeId = value },
})
const dedicatedIpv6 = computed({
  get: () => draft.dedicatedIpv6 ?? false,
  set: (value: boolean) => { draft.dedicatedIpv6 = value },
})
const hasActiveTerminal = computed(() => Boolean(draft.id) && props.nodes.some(node => node.id !== draft.id && node.mode === 'reverse_proxy' && node.entryNodeId === draft.id && !node.retiredAt && !node.removingAt))
const certificatesSaved = computed(() => certificateBaseline.value === JSON.stringify([settings.value.certificates ?? {}, settings.value.inboundCertificates ?? {}]) && draft.configId === loadedConfiguration.value)
const configurations = computed(() => props.configurations.map(value => ({ label: value.name, value: value.id })))
const ddnsHosts = computed(() => props.endpoints.filter(host => host.nodeId === draft.id))
const metricsByNode = computed(() => new Map(props.metrics?.nodes.map(value => [value.nodeId, value])))
const status = (id: string) => metricsByNode.value.get(id)
const inbounds = computed(() => {
  const document = props.configurations.find(item => item.id === draft.configId)?.document
  if (!Array.isArray(document?.inbounds)) return []
  return document.inbounds.flatMap(item => item && typeof item === 'object' && typeof item.tag === 'string' && !['tunnel', 'dokodemo-door'].includes(item.protocol) ? [item.tag] : [])
})
function closeEnrollment(value: boolean): void { if (!value) enrollment.value = null }
async function edit(node?: XNode): Promise<void> {
  if (!active || blocked.value) return
  try { creationId = node ? '' : createUuid() }
  catch (caught) { error.value = localizedError(caught, 'xnode.saveFailed'); return }
  enrollmentLatest.invalidate(); enrollingId.value = ''
  controller?.abort()
  controller = new globalThis.AbortController()
  const ticket = latest.begin()
  loading.value = false; loaded.value = !node
  for (const key of Object.keys(draft)) delete draft[key as keyof XNodeWrite]
  settingsValid.value = true
  Object.assign(draft, { id: node?.id ?? '', name: node?.name ?? '', enabled: node?.enabled ?? true, mode: node?.mode ?? 'normal', entryNodeId: node?.entryNodeId ?? '', dedicatedIpv6: node?.dedicatedIpv6 ?? false, countryCode: node?.countryCode ?? '', providerName: node?.providerName ?? '', configId: node?.configId ?? props.configurations[0]?.id ?? '' })
  settings.value = { ddns: [], certificates: {}, inboundCertificates: {}, dns: {}, firewall: { enabled: false, protect: false } }
  certificateBaseline.value = ''; loadedConfiguration.value = ''; nodeRevision.value = 0; savedCertificateIds.value = []
  enrollment.value = null; error.value = null; editing.value = true
  if (!node) return
  loading.value = true
  try { const value = await xnodeApi.node(node.id, controller.signal); if (latest.isCurrent(ticket)) { settings.value = value.settings; certificateBaseline.value = JSON.stringify([value.settings.certificates ?? {}, value.settings.inboundCertificates ?? {}]); loadedConfiguration.value = value.node.configId; nodeRevision.value = value.node.desiredRevision ?? 0; savedCertificateIds.value = Object.keys(value.settings.certificates ?? {}); loaded.value = true } }
  catch (caught) { if (latest.isCurrent(ticket)) error.value = localizedError(caught, 'xnode.loadFailed') }
  finally { if (latest.isCurrent(ticket)) loading.value = false }
}
async function save(): Promise<void> {
  if (!active || loading.value || !loaded.value || blocked.value || !settingsValid.value || !reverseProxyValid.value) return
  const node = cloneForEditing(toRaw(draft))
  // A lost creation response must retry the same upsert. Keep draft.id empty
  // until editing a saved node so creation never enables existing-node actions.
  node.id ||= creationId
  const configuration = cloneForEditing(toRaw(settings.value))
  submitting.value = true
  try { if (await props.perform(() => xnodeApi.saveNode(node, configuration)) && active) editing.value = false }
  finally { if (active) submitting.value = false }
}
function retryLoad(): void { const node = props.nodes.find(item => item.id === draft.id); if (node) void edit(node) }
async function enroll(node: XNode): Promise<void> {
  if (!active || blocked.value || enrollingId.value || node.removingAt) return
  const ticket = enrollmentLatest.begin()
  enrollingId.value = node.id
  error.value = null
  try {
    const value = await xnodeApi.enroll(node.id)
    if (enrollmentLatest.isCurrent(ticket)) { enrollment.value = value; enrollmentNode.value = node.name }
  }
  catch (caught) { if (enrollmentLatest.isCurrent(ticket)) error.value = localizedError(caught, 'xnode.saveFailed') }
  finally { if (enrollmentLatest.isCurrent(ticket)) enrollingId.value = '' }
}
</script>

<template>
  <div class="xnode-list">
    <XNodeInventory
      :nodes="nodes" :configurations="props.configurations" :metrics="metrics" :busy="blocked" :enrolling-id="enrollingId"
      @add="edit()" @edit="edit" @command="commanding = $event" @enroll="enroll" @remove="removing = $event"
      @configurations="emit('configurations')"
    />
    <UAlert v-if="error && !editing" role="alert" color="warning" variant="soft" :title="error" />
    <XNodeRemovalDialog :node="removing" @close="removing = null" @removed="emit('refresh')" />
    <UModal :open="editing" :dismissible="!blocked" :close="!blocked" :title="t(draft.id ? 'xnode.editNode' : 'xnode.addNode')" :ui="{ content: 'max-w-4xl' }" @update:open="!blocked && (editing = $event)">
      <template #body>
        <LoadingPlaceholder v-if="loading" variant="form" :rows="6" />
        <div v-else-if="!loaded" class="grid gap-3"><UAlert color="warning" :title="error ?? t('xnode.loadFailed')" /><UButton class="justify-self-start" variant="outline" color="neutral" :label="t('common.tryAgain')" @click="retryLoad" /></div>
        <template v-else>
          <form :id="nodeFormId" class="xnode-form" @submit.prevent="save">
            <fieldset class="xnode-form border-0 p-0 m-0 min-w-0" :disabled="blocked">
              <UAlert v-if="saveError" role="alert" color="warning" :title="saveError" />
              <div class="xnode-fields">
                <UFormField :label="t('common.name')"><UInput v-model="draft.name" required class="w-full" /></UFormField>
                <UFormField :label="t('xnode.configuration')"><USelect v-model="draft.configId" :items="configurations" class="w-full" /></UFormField>
                <UFormField :label="t('xnode.country')"><UInput v-model="draft.countryCode" maxlength="2" class="w-full" /></UFormField>
                <UFormField :label="t('xnode.provider')"><UInput v-model="draft.providerName" class="w-full" /></UFormField>
                <UFormField><USwitch v-model="draft.enabled" :disabled="hasActiveTerminal" :label="t('common.enabled')" /></UFormField>
              </div>
              <XNodeReverseProxySettings v-model:mode="mode" v-model:entry-node-id="entryNodeId" v-model:dedicated-ipv6="dedicatedIpv6" :nodes="nodes" :node-id="draft.id" :disabled="blocked" @valid="reverseProxyValid = $event" />
              <XNodeOperationalSettings v-model="settings" :inbounds="inbounds" :hosts="ddnsHosts" :node-id="draft.id" :revision="nodeRevision" :metric="draft.id ? status(draft.id) : undefined" :certificates-saved="certificatesSaved" :saved-certificate-ids="savedCertificateIds" @valid="settingsValid = $event" />
            </fieldset>
          </form>
          <XNodePricingCostSettings v-if="draft.id" :key="draft.id" :node-id="draft.id" />
        </template>
      </template>
      <template #footer>
        <UButton color="neutral" variant="outline" :label="t('common.cancel')" :disabled="blocked" @click="editing = false" />
        <UButton type="submit" :form="nodeFormId" icon="i-ph-floppy-disk" :loading="blocked" :disabled="!loaded || loading || !settingsValid || !reverseProxyValid || blocked" :label="t('common.save')" />
      </template>
    </UModal>
    <UModal :open="!!commanding" :title="t('nodeAdmin.command')" @update:open="!$event && (commanding = null)"><template #body><XNodeCommands v-if="commanding" :key="commanding.id" :node-id="commanding.id" :endpoints="endpoints" /></template></UModal>
    <UModal :open="!!enrollment" :title="t('xnode.enroll')" :description="t('xnode.enrollmentHint')" @update:open="closeEnrollment">
      <template #body><div v-if="enrollment" class="grid gap-4"><p>{{ enrollmentNode }}</p><UFormField :label="t('xnode.masterUrl')"><UInput :model-value="enrollment.masterUrl" readonly class="w-full" /></UFormField><UFormField :label="t('xnode.enrollmentToken')"><UInput :model-value="enrollment.token" readonly class="w-full font-mono" /></UFormField></div></template>
    </UModal>
  </div>
</template>

<style scoped>
.xnode-list, .xnode-form { display: grid; gap: 16px; }
.xnode-fields { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 16px; }
@media (max-width: 600px) { .xnode-fields { grid-template-columns: minmax(0,1fr); } }
</style>
