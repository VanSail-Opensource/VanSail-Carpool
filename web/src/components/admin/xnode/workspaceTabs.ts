export const workspaceSections = [
  { label: 'xnode.workspace.fleet', items: [
    { value: 'nodes', label: 'xnode.tabs.nodes' },
    { value: 'metrics', label: 'xnode.workspace.metricsLogs' },
    { value: 'global', label: 'xnode.tabs.global' },
    { value: 'abuse', label: 'advanced.admin.abuseTab' },
  ] },
  { label: 'xnode.workspace.configuration', items: [
    { value: 'configurations', label: 'xnode.tabs.configurations' },
    { value: 'templates', label: 'nodeTemplates.title' },
    { value: 'routing', label: 'managedRouting.templatesTitle' },
  ] },
  { label: 'xnode.workspace.access', items: [
    { value: 'groups', label: 'xnode.tabs.groups' },
    { value: 'services', label: 'xnode.tabs.services' },
    { value: 'firewall', label: 'firewall.title' },
    { value: 'leases', label: 'automaticLeases.title' },
    { value: 'abuse', label: 'advanced.admin.abuseTab' },
  ] },
] as const

export const xnodeDomainTabs = [
  { value: 'nodes', label: 'xnode.tabs.nodes', subTabs: [] },
  { value: 'metrics', label: 'xnode.workspace.metricsLogs', subTabs: [] },
  { value: 'groups', label: 'browser.nav.accessServices', subTabs: [
    { value: 'groups', label: 'xnode.tabs.groups' },
    { value: 'services', label: 'xnode.tabs.services' },
  ] },
  { value: 'configurations', label: 'browser.nav.configsTemplates', subTabs: [
    { value: 'configurations', label: 'xnode.tabs.configurations' },
    { value: 'templates', label: 'nodeTemplates.title' },
    { value: 'routing', label: 'managedRouting.templatesTitle' },
  ] },
  { value: 'global', label: 'xnode.tabs.global', subTabs: [
    { value: 'global', label: 'browser.nav.nodeDefaults' },
    { value: 'firewall', label: 'firewall.title' },
    { value: 'leases', label: 'automaticLeases.title' },
    { value: 'abuse', label: 'advanced.admin.abuseTab' },
  ] },
] as const

export type WorkspaceTab = typeof workspaceSections[number]['items'][number]['value']
export type XNodeDomainTab = typeof xnodeDomainTabs[number]['value']
export const workspaceTabs: readonly WorkspaceTab[] = workspaceSections.flatMap(group => group.items.map(item => item.value))
export type WorkspaceResource = 'nodes' | 'configurations' | 'snippets' | 'groups' | 'endpoints'

const resources: Record<WorkspaceTab, readonly WorkspaceResource[]> = {
  nodes: ['nodes', 'configurations', 'endpoints'],
  configurations: ['configurations', 'snippets'],
  groups: ['nodes', 'configurations', 'groups', 'endpoints'],
  services: ['nodes', 'groups'],
  leases: ['nodes'],
  metrics: ['nodes'],
  abuse: ['nodes'],
  global: [], templates: [], routing: [], firewall: [],
}

export function workspaceTab(value: unknown): WorkspaceTab {
  return typeof value === 'string' && workspaceTabs.includes(value as WorkspaceTab) ? value as WorkspaceTab : 'nodes'
}

export function xnodeDomainForTab(tab: WorkspaceTab): XNodeDomainTab {
  for (const domain of xnodeDomainTabs) {
    if (domain.value === tab || domain.subTabs.some(sub => sub.value === tab)) return domain.value
  }
  return 'nodes'
}

export const workspaceResources = (tab: WorkspaceTab) => resources[tab]
export const workspaceNeedsMetrics = (tab: WorkspaceTab) => tab === 'nodes' || tab === 'metrics' || tab === 'abuse'
