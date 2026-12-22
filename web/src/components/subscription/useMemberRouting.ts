import { cloneForEditing, createUuid } from '@/utils/browserCompatibility'
import { computed, onMounted, onScopeDispose, ref, shallowRef, watch } from 'vue'
import { xnodeMemberApi, type MemberRoutingTemplateResult, type RoutingChoice, type RoutingPath, type RoutingView } from '@/api/xnodeMember'
import { memberOperationsApi } from '@/api/memberOperations'
import { ApiError } from '@/api/http'
import { useDurableCommand } from '@/composables/useDurableCommand'
import { localizedError, t } from '@/i18n'

export const OUTBOUND_BLOCK_NODE = '__block__'
export const OUTBOUND_WARP_NODE = '__warp__'

export function routingError(caught: unknown, choices: RoutingChoice[] = []) {
  const codes = ['routing_loop', 'routing_overlap_unproven', 'routing_analysis_limit', 'routing_invalid_rule', 'routing_context_unproven', 'routing_endpoint_unavailable', 'routing_warp_unsupported']
  if (!(caught instanceof ApiError) || !codes.includes(caught.code)) return localizedError(caught, 'managedRouting.saveFailed')
  const indices = (caught.details?.rules?.split(',') ?? []).map(id => choices.findIndex(c => c.id === id) + 1).filter(index => index > 0)
  const message = t(`managedRouting.errors.${caught.code}`)
  return indices.length ? `${message} ${t('managedRouting.involvedRules', { rules: indices.join(' → ') })}` : message
}

export function isBuiltinExit(nodeId: string): boolean {
  return nodeId === OUTBOUND_BLOCK_NODE || nodeId === OUTBOUND_WARP_NODE
}

export function useMemberRouting(options?: { initial: () => RoutingView | undefined; onDraft: (choices: RoutingChoice[]) => void; onRefresh: () => void; paused?: () => boolean }) {
  const current = shallowRef<RoutingView | null>(null)
  let savedChoices = ''
  const choices = ref<RoutingChoice[]>([])
  const paths = shallowRef<RoutingPath[]>([])
  const loading = shallowRef(true)
  const previewing = shallowRef(false)
  const error = shallowRef<string | null>(null)
  const previewError = shallowRef<string | null>(null)
  const filterNode = shallowRef('')
  const entryHosts = new Map<string, string>()
  let generation = 0
  let previewGeneration = 0
  let disposed = false
  let timer: ReturnType<typeof setTimeout> | undefined
  let reader: AbortController | undefined
  let previewReader: AbortController | undefined

  const command = useDurableCommand({ errorKey: 'managedRouting.saveFailed', onTerminal: () => { if (options) options.onRefresh(); return load() } })
  const busy = computed(() => command.blocksMutations.value || command.submitting.value)
  const nodes = computed(() => current.value?.nodes.map(node => ({ value: node.id, label: node.name, warpCapable: Boolean(node.warpCapable) })) ?? [])
  const endpoints = computed(() => current.value?.endpoints ?? [])
  const endpointItems = computed(() => endpoints.value.map(endpoint => ({ value: endpoint.id, nodeId: endpoint.nodeId, disabled: endpoint.available === false, label: endpointLabel(endpoint) })))

  function endpointLabel(endpoint: NonNullable<RoutingView['endpoints']>[number]) {
    const name = endpoint.billingMode ? t('managedRouting.endpointLabel', { name: endpoint.name, mode: t(`managedRouting.billingModes.${endpoint.billingMode}`), address: endpoint.address, port: endpoint.port }) : endpoint.name
    return endpoint.available === false ? `${name} (${t('memberNodes.incomplete')})` : name
  }

  function outboundItemsFor(choice: RoutingChoice) {
    const inboundNode = current.value?.nodes.find(n => n.id === choice.inboundNodeId)
    const warpCapable = Boolean(inboundNode?.warpCapable)
    return [
      { value: OUTBOUND_BLOCK_NODE, nodeId: OUTBOUND_BLOCK_NODE, disabled: false, label: t('advanced.exits.block') },
      { value: OUTBOUND_WARP_NODE, nodeId: OUTBOUND_WARP_NODE, disabled: !warpCapable, label: warpCapable ? t('advanced.exits.warp') : `${t('advanced.exits.warp')} (${t('advanced.exits.warpUnsupported')})` },
      ...endpointItems.value.filter(endpoint => endpoint.nodeId !== choice.inboundNodeId),
    ]
  }

  function outboundValueFor(choice: RoutingChoice): string {
    if (choice.outboundKind === 'block' || choice.outboundNodeId === OUTBOUND_BLOCK_NODE) return OUTBOUND_BLOCK_NODE
    if (choice.outboundKind === 'warp' || choice.outboundNodeId === OUTBOUND_WARP_NODE) return OUTBOUND_WARP_NODE
    return choice.outboundEndpointId ?? ''
  }

  const templates = computed(() => current.value?.templates.map(item => ({
    value: item.id,
    label: item.scope === 'member' ? t('managedRouting.myTemplates.selectLabel', { name: item.name }) : item.name,
  })) ?? [])
  const locked = computed(() => busy.value || !!current.value && !['active', 'disabled'].includes(current.value.plan.phase))
  const routeStatus = computed(() => previewError.value ? 'error' : previewing.value ? 'checking' : locked.value ? 'deploying' : JSON.stringify(choices.value) !== savedChoices ? 'draft' : current.value?.plan.phase === 'disabled' || current.value?.plan.reason ? 'disabled' : 'active')

  const canSave = computed(() => !!current.value && !loading.value && !locked.value && !previewing.value && !previewError.value && !error.value && choices.value.every(c => {
    if (!c.inboundEndpointId || !c.inboundNodeId || !c.templateId) return false
    if (c.outboundKind === 'block' || c.outboundNodeId === OUTBOUND_BLOCK_NODE) return true
    if (c.outboundKind === 'warp' || c.outboundNodeId === OUTBOUND_WARP_NODE) {
      return Boolean(current.value?.nodes.find(n => n.id === c.inboundNodeId)?.warpCapable)
    }
    return Boolean(c.outboundEndpointId && c.outboundNodeId && c.inboundNodeId !== c.outboundNodeId)
  }))

  async function load() {
    const ticket = ++generation
    reader?.abort()
    reader = new AbortController()
    loading.value = true
    error.value = null
    try {
      const value = options ? options.initial() : await xnodeMemberApi.routing(reader.signal)
      if (!value || disposed || ticket !== generation) return
      const keepDraft = !!options && !!current.value && JSON.stringify(choices.value) !== savedChoices
      current.value = value
      if (['active', 'disabled'].includes(value.plan.phase) && value.plan.operationId === command.receipt.value?.id && !command.submitting.value) command.reset()
      const incoming = cloneForEditing(value.plan.choices)
      if (!keepDraft) choices.value = incoming
      savedChoices = JSON.stringify(incoming)
      for (const choice of choices.value) if (choice.inboundEndpointId && !entryHosts.has(choice.inboundNodeId)) entryHosts.set(choice.inboundNodeId, choice.inboundEndpointId)
      paths.value = value.paths
      if (value.plan.operationId && !['active', 'disabled'].includes(value.plan.phase) && command.receipt.value?.id !== value.plan.operationId) {
        const receipt = await memberOperationsApi.getOperation(value.plan.operationId)
        if (!disposed && ticket === generation) command.resume(receipt, 'routing')
      }
    } catch (caught) {
      if (!disposed && ticket === generation) { current.value = null; error.value = localizedError(caught, 'xnode.loadFailed') }
    } finally {
      if (!disposed && ticket === generation) loading.value = false
    }
  }

  async function preview() {
    const ticket = ++previewGeneration
    previewReader?.abort()
    previewReader = new AbortController()
    if (!current.value || options?.paused?.()) { previewing.value = false; return }
    previewing.value = true
    previewError.value = null
    try {
      const value = await xnodeMemberApi.previewRouting({ choices: choices.value }, previewReader.signal)
      if (!disposed && ticket === previewGeneration) paths.value = value.paths
    } catch (caught) {
      if (!disposed && ticket === previewGeneration) { paths.value = []; previewError.value = routingError(caught, choices.value) }
    } finally {
      if (!disposed && ticket === previewGeneration) previewing.value = false
    }
  }

  function schedulePreview() {
    previewGeneration++
    previewReader?.abort()
    if (timer) clearTimeout(timer)
    if (options?.paused?.()) { previewing.value = false; return }
    previewing.value = true
    timer = setTimeout(() => void preview(), 300)
  }

  function add() {
    const a = filterNode.value || nodes.value[0]?.value || ''
    const remembered = entryHosts.get(a)
    const source = endpoints.value.find(endpoint => endpoint.id === remembered && endpoint.nodeId === a) ?? endpoints.value.find(endpoint => endpoint.nodeId === a)
    choices.value = [...choices.value, {
      id: createUuid(),
      inboundNodeId: a,
      outboundKind: 'block',
      outboundNodeId: OUTBOUND_BLOCK_NODE,
      inboundEndpointId: source?.id,
      templateId: templates.value[0]?.value ?? '',
    }]
  }

  function setEndpoint(choice: RoutingChoice, side: 'inbound' | 'outbound', id: string) {
    if (side === 'outbound' && id === OUTBOUND_BLOCK_NODE) {
      choice.outboundKind = 'block'
      choice.outboundNodeId = OUTBOUND_BLOCK_NODE
      choice.outboundEndpointId = undefined
      return
    }
    if (side === 'outbound' && id === OUTBOUND_WARP_NODE) {
      choice.outboundKind = 'warp'
      choice.outboundNodeId = OUTBOUND_WARP_NODE
      choice.outboundEndpointId = undefined
      return
    }
    const endpoint = endpoints.value.find(ep => ep.id === id)
    if (!endpoint || endpoint.available === false) return
    if (side === 'inbound') { choice.inboundNodeId = endpoint.nodeId; choice.inboundEndpointId = id; entryHosts.set(endpoint.nodeId, id) }
    else { choice.outboundKind = 'node'; choice.outboundNodeId = endpoint.nodeId; choice.outboundEndpointId = id }
  }

  function selectNode(id: string) {
    if (isBuiltinExit(id)) return
    filterNode.value = filterNode.value === id ? '' : id
  }

  function move(index: number, delta: number) {
    const next = [...choices.value]
    const target = index + delta
    if (target < 0 || target >= next.length) return
    ;[next[index], next[target]] = [next[target]!, next[index]!]
    choices.value = next
  }

  function applyTemplatesChange(result: MemberRoutingTemplateResult) {
    if (!current.value) return
    const globals = current.value.templates.filter(item => item.scope !== 'member')
    current.value = { ...current.value, templateRevision: result.revision, templates: [...globals, ...result.templates] }
    schedulePreview()
  }

  async function save() {
    if (!canSave.value || !current.value) return
    const body = { revision: current.value.plan.revision, choices: choices.value.map(choice => ({ ...choice })) }
    await command.execute('routing', JSON.stringify(body), key => xnodeMemberApi.saveRouting(body, key))
  }

  watch(choices, schedulePreview, { deep: true })
  if (options) {
    watch(options.initial, () => void load())
    if (options.paused) watch(options.paused, schedulePreview)
    watch(choices, value => options.onDraft(cloneForEditing(value.map(choice => ({ ...choice })))), { deep: true })
  }
  onMounted(load)
  onScopeDispose(() => { disposed = true; generation++; previewGeneration++; reader?.abort(); previewReader?.abort(); if (timer) clearTimeout(timer); paths.value = [] })
  return { current, choices, routeStatus, paths, nodes, endpoints, endpointItems, outboundItemsFor, outboundValueFor, templates, loading, previewing, error, previewError, filterNode, command, locked, canSave, load, add, move, save, setEndpoint, selectNode, applyTemplatesChange }
}
