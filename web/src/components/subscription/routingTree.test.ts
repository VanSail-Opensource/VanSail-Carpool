import { describe, expect, it } from 'vitest'
import type { RoutingPath } from '@/api/xnodeMember'
import { routingTree } from './routingTree'

const path = (nodes: string[], rules: string[]): RoutingPath => ({ nodes, rules, conditions: [], exclusions: [], excludedRules: [] })
const nodes = [{ id: 'a', name: 'Amsterdam' }, { id: 'b', name: 'Singapore' }]
const templates = [{ id: 'site', name: 'Work services', match: { domain: ['geosite:google'] } }]
const choices = [{ id: 'ab', inboundNodeId: 'a', outboundNodeId: 'b', templateId: 'site', inboundEndpointId: 'a-primary', outboundEndpointId: 'b-primary' }]

describe('routing tree', () => {
  it('keeps identifiers bounded across a long route chain', () => {
    const chain = Array.from({ length: 65 }, (_, index) => ({ id: String(index), name: String(index) }))
    const links = chain.slice(1).map((node, index) => ({ id: `rule-${index}`, inboundNodeId: chain[index]!.id, outboundNodeId: node.id, templateId: 'site' }))
    const tree = routingTree(chain, [path(chain.map(node => node.id), links.map(link => link.id))], links, [], templates, 'You')
    expect(Math.max(...tree.nodes.map(node => node.id.length))).toBeLessThan(2048)
  })
  it('keeps configured template leaves inspectable when preview is unavailable', () => {
    const tree = routingTree(nodes, [], choices, [], templates, 'You')
    expect(tree.nodes.at(-1)?.name).toBe('Work services')
  })
  it('combines the user, shared node hops and built-in exit nodes', () => {
    const tree = routingTree(
      nodes,
      [path(['a', '__block__'], ['ab']), path(['a', '__warp__'], ['ab'])],
      choices,
      [],
      templates,
      'You',
      { block: 'Block', warp: 'WARP' },
    )
    expect(tree.nodes.some(node => node.exitKind === 'block')).toBe(true)
    expect(tree.nodes.some(node => node.exitKind === 'warp')).toBe(true)
  })
  it('retains separate entry hosts without inventing a joined path', () => {
    const alternate = { ...choices[0]!, id: 'alternate', inboundEndpointId: 'a-alternate' }
    const tree = routingTree(nodes, [path(['a', 'b'], ['ab']), path(['a', 'b'], ['alternate'])], [...choices, alternate], [], templates, 'You')
    expect(tree.nodes.filter(node => node.nodeId === 'a')).toHaveLength(2)
    expect(tree.nodes.filter(node => node.templateIds)).toHaveLength(2)
    expect(tree.nodes.filter(node => node.id === 'root')).toHaveLength(1)
  })
})
