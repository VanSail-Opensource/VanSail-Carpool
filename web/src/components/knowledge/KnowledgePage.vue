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
.control-page { display: grid; gap: .85rem; max-width: 68rem; }
.control-page > .page-header { display: block; margin: 0; }
.control-page > .page-header h1 { margin: 0; }
.control-page > .page-header p { max-width: 56ch; margin: .25rem 0 0; }
.control-flow { display: grid; grid-template-columns: minmax(0, 1fr); gap: .85rem; align-items: start; }
.control-flow :deep(section) { display: grid; grid-template-columns: minmax(0, 1fr); align-content: start; gap: .55rem; padding: .9rem 1rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); }
.control-flow :deep(h2) { display: flex; align-items: center; gap: .5rem; margin: 0; color: var(--text); font-size: .98rem; font-weight: 650; }
.control-flow :deep(.control-step) { display: inline-grid; flex: none; place-items: center; width: 1.4rem; height: 1.4rem; border: 1px solid var(--accent-line); border-radius: 50%; color: var(--accent); background: var(--accent-soft); font-family: var(--font-mono); font-size: .68rem; font-weight: 700; }
.control-flow :deep(p) { margin: 0; color: var(--text-muted); font-size: .84rem; line-height: 1.45; }
.control-flow :deep(button), .control-flow :deep(summary) { min-height: 44px; }
.control-flow :deep(.control-actions) { display: flex; gap: .6rem; flex-wrap: wrap; align-items: center; }
.control-flow :deep(.control-message) { color: var(--accent); font-size: .8rem; }
.control-flow :deep(.control-error) { color: var(--danger, var(--text)); font-size: .8rem; }
@media (min-width: 820px) {
  .control-flow { grid-template-columns: repeat(2, minmax(0, 1fr)); }
  .control-flow > :deep(.assistant-tokens) { grid-column: 1 / -1; }
}
</style>
