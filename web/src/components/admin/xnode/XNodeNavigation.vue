<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from '@/i18n'
import { workspaceSections, type WorkspaceTab } from './workspaceTabs'

defineProps<{ disabled: boolean }>()
const active = defineModel<WorkspaceTab>({ required: true })
const route = useRoute()
const { t } = useI18n()
const sections = computed(() => workspaceSections.map(group => ({
  label: t(group.label),
  items: group.items.map(item => ({ value: item.value, label: t(item.label) })),
})))
const options = computed(() => sections.value.map(group => [{ type: 'label' as const, label: group.label }, ...group.items]))
</script>

<template>
  <nav class="xnode-navigation" :aria-label="t('xnode.workspace.sections')">
    <UFormField class="xnode-compact" :label="t('xnode.workspace.sections')">
      <USelect v-model="active" :items="options" :disabled="disabled" class="w-full min-h-11" />
    </UFormField>
    <div v-for="group in sections" :key="group.label" class="xnode-directory">
      <h3>{{ group.label }}</h3>
      <ul>
        <li v-for="item in group.items" :key="item.value">
          <UButton
            :to="{ path: route.path, query: { ...route.query, xnodeTab: item.value }, hash: route.hash }" replace
            color="neutral" variant="ghost" :active="active === item.value" :disabled="disabled"
            :aria-current="active === item.value ? 'page' : undefined" :label="item.label"
          />
        </li>
      </ul>
    </div>
  </nav>
</template>

<style scoped>
.xnode-navigation { min-width: 0; }
.xnode-directory { display: none; }
@container xnode (min-width: 54rem) {
  .xnode-compact { display: none; }
  .xnode-navigation { border-inline-end: 1px solid var(--line); padding-inline-end: 1rem; }
  .xnode-directory { display: grid; gap: .35rem; }
  .xnode-directory + .xnode-directory { margin-top: 1.1rem; }
  .xnode-directory h3 { margin: 0; padding-inline: .55rem; color: var(--text-muted); font-size: .77rem; font-weight: 600; }
  .xnode-directory ul { display: grid; gap: .1rem; padding: 0; margin: 0; list-style: none; }
  .xnode-directory :deep(a) { justify-content: start; width: 100%; min-height: 2.75rem; padding: .4rem .55rem; border-inline-start: 3px solid transparent; white-space: normal; text-align: start; }
  .xnode-directory :deep([aria-current="page"]) { border-inline-start-color: var(--accent); background: var(--accent-soft); color: var(--accent); }
}
</style>
