import type { RoutingChoice, RoutingPath, RoutingView } from '@/api/xnodeMember'
import { endpointAddress } from './routingPresentation'

export interface RoutingTreeNode {
  id: string
  asn: number
  name: string
  subtitle: string
  layer: number
  nodeId?: string
  exitKind?: 'block' | 'warp'
  templateIds?: string[]
  excludedRules?: string[]
  highlighted?: boolean
}

/** Prefix sharing preserves endpoint identity and renders built-in block/warp exits. */
export function routingTree(
  nodes: RoutingView['nodes'],
  paths: RoutingPath[],
  choices: RoutingChoice[],
  endpoints: NonNullable<RoutingView['endpoints']>,
  templates: RoutingView['templates'],
  you: string,
  exitLabels?: { block: string; warp: string },
) {
  const names = new Map(nodes.map(node => [node.id, node.name]))
  const rules = new Map(choices.map(choice => [choice.id, choice]))
  const hosts = new Map(endpoints.map(endpoint => [endpoint.id, endpoint]))
  const catalog = new Map(templates.map(template => [template.id, template]))
  const result: RoutingTreeNode[] = [{ id: 'root', asn: 1, name: you, subtitle: '', layer: 0 }]
  const byKey = new Map<string, RoutingTreeNode>([['root', result[0]!]])
  const edges = new Map<string, { id: string; from: number; to: number; relationship: 'path'; highlighted: boolean }>()

  const append = (parent: RoutingTreeNode, key: string, value: Omit<RoutingTreeNode, 'id' | 'asn' | 'layer'>) => {
    let node = byKey.get(key)
    if (!node) {
      node = { ...value, id: key, asn: result.length + 1, layer: parent.layer + 1 }
      byKey.set(key, node)
      result.push(node)
    }
    const id = `${parent.asn}-${node.asn}`
    if (!edges.has(id)) edges.set(id, { id, from: parent.asn, to: node.asn, relationship: 'path', highlighted: false })
    return node
  }

  const displayed = paths.length ? paths : choices.map(choice => ({ nodes: [choice.inboundNodeId, choice.outboundNodeId], rules: [choice.id], excludedRules: [] }))
  for (const path of displayed) {
    let parent = result[0]!
    for (const [index, id] of path.nodes.entries()) {
      const rule = rules.get(path.rules[Math.max(0, index - 1)] ?? '')
      if (id === '__block__') {
        parent = append(parent, JSON.stringify([parent.asn, id, rule?.id]), { name: exitLabels?.block ?? 'Block', subtitle: '', exitKind: 'block' })
        continue
      }
      if (id === '__warp__') {
        parent = append(parent, JSON.stringify([parent.asn, id, rule?.id]), { name: exitLabels?.warp ?? 'WARP', subtitle: '', exitKind: 'warp' })
        continue
      }
      const endpointId = index === 0 ? rule?.inboundEndpointId : rule?.outboundEndpointId
      parent = append(parent, JSON.stringify([parent.asn, id, endpointId, index === 0 ? undefined : rule?.id]), { name: names.get(id) ?? id, subtitle: endpointAddress(hosts.get(endpointId ?? '')), nodeId: id })
    }
    const templateIds = [...new Set(path.rules.map(id => rules.get(id)?.templateId).filter((id): id is string => !!id))]
    if (templateIds.length) append(parent, JSON.stringify([parent.asn, path.rules, path.excludedRules]), { name: templateIds.map(id => catalog.get(id)?.name ?? id).join(' ∩ '), subtitle: '', templateIds, excludedRules: path.excludedRules })
  }
  return { nodes: result, edges: [...edges.values()] }
}
