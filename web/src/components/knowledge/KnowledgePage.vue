<script setup lang="ts">
import { useI18n } from '@/i18n'
import KnowledgeCapabilities from './KnowledgeCapabilities.vue'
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
    <KnowledgeCapabilities />
    <div class="control-flow">
      <KnowledgePrompt />
      <AssistantPairing />
      <AssistantTokens />
    </div>
  </div>
</template>

<style scoped>
.control-page { display: grid; gap: 1.35rem; max-width: 52rem; }
.control-page > .page-header { display: block; margin: 0; }
.control-page > .page-header h1 { margin: 0; }
.control-page > .page-header p { max-width: 52ch; margin: .45rem 0 0; }
.control-flow { display: grid; grid-template-columns: minmax(0, 1fr); }
.control-flow :deep(section) { display: grid; grid-template-columns: minmax(0, 1fr); align-items: start; gap: .75rem; border-top: 1px solid var(--line); padding-top: 1.25rem; }
.control-flow :deep(section) + :deep(section) { margin-top: 1.25rem; }
.control-flow :deep(h2) { display: flex; align-items: center; gap: .55rem; margin: 0; color: var(--text); font-size: 1.05rem; font-weight: 650; }
.control-flow :deep(.control-step) { display: inline-grid; flex: none; place-items: center; width: 1.5rem; height: 1.5rem; border: 1px solid var(--accent-line); border-radius: 50%; color: var(--accent); background: var(--accent-soft); font-family: var(--font-mono); font-size: .7rem; font-weight: 700; }
.control-flow :deep(p) { margin: 0; color: var(--text-muted); font-size: .9rem; line-height: 1.55; }
.control-flow :deep(button), .control-flow :deep(summary) { min-height: 44px; }
.control-flow :deep(.control-actions) { display: flex; gap: .75rem; flex-wrap: wrap; align-items: center; }
.control-flow :deep(.control-message) { color: var(--accent); }
.control-flow :deep(.control-error) { color: var(--danger, var(--text)); }
</style>
