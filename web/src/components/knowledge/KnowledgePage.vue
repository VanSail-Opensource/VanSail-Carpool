<script setup lang="ts">
import { useI18n } from '@/i18n'
import KnowledgePrompt from './KnowledgePrompt.vue'
import AssistantPairing from './AssistantPairing.vue'
import AssistantTokens from './AssistantTokens.vue'

const { t } = useI18n()
</script>

<template>
  <div class="page control-page">
    <header class="page-header">
      <h1>{{ t('knowledge.title') }}</h1>
      <p>{{ t('knowledge.subtitle') }}</p>
    </header>
    <KnowledgePrompt />
    <AssistantPairing />
    <AssistantTokens />
  </div>
</template>

<style scoped>
.control-page { display: grid; gap: 1.5rem; max-width: 48rem; }
.control-page > .page-header { display: block; margin: 0; }
.control-page > .page-header h1 { margin: 0; }
.control-page > .page-header p { margin: .45rem 0 0; }
.control-page > section { display: grid; grid-template-columns: minmax(0, 1fr); align-items: start; gap: .75rem; border-top: 1px solid var(--line); padding-top: 1.25rem; }
.control-page :deep(h2) { margin: 0; color: var(--text); font-size: 1.05rem; font-weight: 650; }
.control-page :deep(p) { margin: 0; color: var(--text-muted); font-size: .9rem; line-height: 1.55; }
.control-page :deep(button), .control-page :deep(summary) { min-height: 44px; }
.control-page :deep(.control-actions) { display: flex; gap: .75rem; flex-wrap: wrap; align-items: center; }
.control-page :deep(.control-message) { color: var(--accent); }
.control-page :deep(.control-error) { color: var(--danger, var(--text)); }
</style>
