<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from '@/i18n'
import { xnodeDomainForTab, xnodeDomainTabs, type WorkspaceTab, type XNodeDomainTab } from './workspaceTabs'

defineProps<{ disabled: boolean }>()
const active = defineModel<WorkspaceTab>({ required: true })
const route = useRoute()
const { t } = useI18n()

const currentDomain = computed(() => xnodeDomainForTab(active.value))
const domains = computed(() => xnodeDomainTabs.map(domain => ({
  value: domain.value,
  label: t(domain.label),
  subTabs: domain.subTabs.map(sub => ({ value: sub.value, label: t(sub.label) })),
})))
const activeSubTabs = computed(() => domains.value.find(domain => domain.value === currentDomain.value)?.subTabs ?? [])
const selectOptions = computed(() => domains.value.map(domain => ({ value: domain.value, label: domain.label })))
const selectedDomain = computed<XNodeDomainTab>({
  get: () => currentDomain.value,
  set: value => { if (!activeSubTabs.value.some(sub => sub.value === active.value) || currentDomain.value !== value) active.value = value },
})

function tabLocation(value: WorkspaceTab) {
  return { path: route.path, query: { ...route.query, xnodeTab: value }, hash: route.hash }
}
</script>

<template>
  <nav class="xnode-navigation" :aria-label="t('xnode.workspace.sections')">
    <div class="xnode-nav-bar">
      <UFormField class="xnode-compact" :label="t('xnode.workspace.sections')">
        <USelect v-model="selectedDomain" :items="selectOptions" :disabled="disabled" class="w-full" />
      </UFormField>
      <ul class="xnode-tablist">
        <li v-for="domain in domains" :key="domain.value">
          <UButton
            :to="tabLocation(domain.value)"
            replace
            color="neutral"
            variant="ghost"
            :disabled="disabled"
            :aria-current="currentDomain === domain.value ? 'page' : undefined"
            :label="domain.label"
            class="xnode-tab"
          />
        </li>
      </ul>
    </div>
    <div v-if="activeSubTabs.length" class="xnode-subtabs" role="navigation" :aria-label="domains.find(d => d.value === currentDomain)?.label">
      <UButton
        v-for="sub in activeSubTabs"
        :key="sub.value"
        :to="tabLocation(sub.value)"
        replace
        size="sm"
        :color="active === sub.value ? 'primary' : 'neutral'"
        :variant="active === sub.value ? 'soft' : 'ghost'"
        :disabled="disabled"
        :aria-current="active === sub.value ? 'page' : undefined"
        :label="sub.label"
        class="xnode-subtab"
      />
    </div>
  </nav>
</template>

<style scoped>
.xnode-navigation { display: grid; gap: 0.75rem; min-width: 0; }
.xnode-nav-bar { min-width: 0; border-bottom: 1px solid var(--line); }
.xnode-tablist { display: none; padding: 0; margin: 0; list-style: none; }
.xnode-subtabs { display: flex; flex-wrap: wrap; align-items: center; gap: 0.35rem; }
.xnode-subtab { border-radius: 9999px; }
@container xnode (min-width: 44rem) {
  .xnode-compact { display: none; }
  .xnode-tablist { display: flex; align-items: center; flex-wrap: wrap; gap: 0.25rem 0.5rem; }
  .xnode-tablist :deep(a) {
    position: relative;
    min-height: 2.75rem;
    padding-inline: 0.8rem;
    border-radius: 0.45rem 0.45rem 0 0;
    border-bottom: 2px solid transparent;
    color: var(--text-muted);
    font-weight: 540;
  }
  .xnode-tablist :deep(a:hover) { color: var(--text); background: var(--surface-hover); }
  .xnode-tablist :deep(a[aria-current="page"]) { color: var(--accent); border-bottom-color: var(--accent); background: transparent; font-weight: 640; }
}
@container xnode (max-width: 43.99rem) {
  .xnode-nav-bar { border-bottom: 0; }
}
</style>
