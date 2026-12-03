<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from '@/i18n'
import AdminSectionState from '@/components/admin/AdminSectionState.vue'
import XNodeNavigation from './XNodeNavigation.vue'
import XNodeGlobalSettings from './XNodeGlobalSettings.vue'
import XNodeFirewall from './XNodeFirewall.vue'
import XNodeAutomaticLeases from './XNodeAutomaticLeases.vue'
import XNodeServiceUsers from './XNodeServiceUsers.vue'
import XNodeNodes from './XNodeNodes.vue'
import XNodeConfigurations from './XNodeConfigurations.vue'
import XNodeAccessGroups from './XNodeAccessGroups.vue'
import XNodeMetrics from './XNodeMetrics.vue'
import XNodeSubscriptionTemplates from './XNodeSubscriptionTemplates.vue'
import XNodeRoutingTemplates from './XNodeRoutingTemplates.vue'
import { useXNodeWorkspace } from './useXNodeWorkspace'
import { workspaceTab, workspaceNeedsMetrics } from './workspaceTabs'

const { t } = useI18n()
const route = useRoute(), router = useRouter()
const tab = computed({ get: () => workspaceTab(route.query.xnodeTab), set: (value: string | number) => { void router.replace({ query: { ...route.query, xnodeTab: workspaceTab(value) }, hash: route.hash }) } })
const workspace = useXNodeWorkspace(() => tab.value)
</script>

<template>
  <section class="xnode-workspace">
    <header class="admin-section-header"><div><h2>{{ t('xnode.title') }}</h2><p class="text-muted">{{ t('xnode.description') }}</p></div><UButton v-if="workspace.canRefresh.value" variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :aria-label="t('common.refresh')" :disabled="workspace.busy.value" :loading="workspace.loading.value" @click="workspace.load" /></header>
    <div class="xnode-workarea">
      <XNodeNavigation v-model="tab" :disabled="workspace.busy.value" />
      <div class="xnode-current">
        <UAlert v-if="workspace.actionError.value" color="warning" :title="workspace.actionError.value" />
        <UAlert v-if="workspaceNeedsMetrics(tab) && workspace.metricError.value" role="status" aria-live="polite" color="warning" :title="workspace.metricError.value" />
        <AdminSectionState :key="tab" :loading="workspace.loading.value" :error="workspace.error.value" @retry="workspace.load">
          <XNodeNodes @configurations="tab = 'configurations'" @refresh="workspace.load" v-if="tab === 'nodes'" :nodes="workspace.nodes.value" :endpoints="workspace.endpoints.value" :configurations="workspace.configurations.value" :metrics="workspace.metrics.value" :busy="workspace.busy.value" :perform="workspace.perform" :save-error="workspace.actionError.value" />
          <XNodeServiceUsers v-else-if="tab === 'services'" :nodes="workspace.nodes.value" :groups="workspace.groups.value" />
          <XNodeGlobalSettings v-else-if="tab === 'global'" />
          <XNodeFirewall v-else-if="tab === 'firewall'" />
          <XNodeAutomaticLeases v-else-if="tab === 'leases'" :nodes="workspace.nodes.value" />
          <XNodeSubscriptionTemplates v-else-if="tab === 'templates'" />
          <XNodeRoutingTemplates v-else-if="tab === 'routing'" />
          <XNodeConfigurations v-else-if="tab === 'configurations'" :configurations="workspace.configurations.value" :snippets="workspace.snippets.value" :busy="workspace.busy.value" :perform="workspace.perform" :save-error="workspace.actionError.value" />
          <XNodeAccessGroups v-else-if="tab === 'groups'" :configurations="workspace.configurations.value" :save-error="workspace.actionError.value" :groups="workspace.groups.value" :endpoints="workspace.endpoints.value" :nodes="workspace.nodes.value" :busy="workspace.busy.value" :perform="workspace.perform" @refresh="workspace.load" />
          <XNodeMetrics v-else-if="tab === 'metrics'" :metrics="workspace.metrics.value" :pending="workspace.metricPending.value" :nodes="workspace.nodes.value" />
        </AdminSectionState>
      </div>
    </div>
  </section>
</template>

<style scoped>
.xnode-workspace { container: xnode / inline-size; display: grid; grid-template-columns: minmax(0,1fr); gap: 20px; min-width: 0; }
.xnode-workarea, .xnode-current { display: grid; grid-template-columns: minmax(0, 1fr); align-content: start; gap: 1rem; min-width: 0; }
@container xnode (min-width: 54rem) {
  .xnode-workarea { grid-template-columns: 12rem minmax(0, 1fr); gap: 1.5rem; align-items: start; }
}
.admin-section-header { display: flex; align-items: center; justify-content: space-between; gap: 12px; }
.admin-section-header h2 { margin: 0; font-size: 20px; }
.admin-section-header p { margin: 4px 0 0; font-size: 13px; }
</style>
