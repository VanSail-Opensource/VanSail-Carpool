<script setup lang="ts">
import { useI18n } from '@/i18n'
import KnowledgePrompt from './KnowledgePrompt.vue'
import type { KnowledgeTopic } from './knowledgeTopics'

defineProps<{ topic: KnowledgeTopic; expanded: boolean; loading?: boolean; error?: boolean }>()
const emit = defineEmits<{ toggle: []; play: [event: globalThis.MouseEvent]; intent: [] }>()
const { t } = useI18n()
function reload(): void { globalThis.location.reload() }
</script>

<template>
  <article class="knowledge-card" :data-knowledge-topic="topic.id">
    <h2>
      <UButton
        class="knowledge-card__toggle" color="neutral" variant="ghost" :icon="topic.icon"
        :id="`topic-${topic.id}`" :aria-controls="`guide-${topic.id}`" :aria-expanded="expanded"
        :trailing-icon="expanded ? 'i-ph-caret-up-bold' : 'i-ph-caret-down-bold'" @click="emit('toggle')"
      >
        <span>{{ t(`knowledge.topics.${topic.id}.title`) }}<small>{{ t(`knowledge.topics.${topic.id}.subtitle`) }}</small></span>
      </UButton>
    </h2>
    <div :id="`guide-${topic.id}`" :aria-labelledby="`topic-${topic.id}`" role="region" :hidden="!expanded">
      <div v-if="expanded" class="knowledge-card__body">
        <KnowledgePrompt :topic="topic.id" />
        <footer>
          <UButton
            class="knowledge-card__watch" color="neutral" variant="ghost" icon="i-ph-play-circle-bold"
            :loading="loading" :aria-busy="loading || undefined" @pointerenter="emit('intent')" @focus="emit('intent')" @click="emit('play', $event)"
          >
            {{ t(error ? 'common.tryAgain' : 'knowledge.watch') }}
          </UButton>
          <span class="sr-only" role="status">{{ loading ? t('knowledge.loadingGuide', { title: t(`knowledge.topics.${topic.id}.title`) }) : '' }}</span>
        </footer>
        <div v-if="error" class="knowledge-card__error">
          <p role="alert">{{ t('knowledge.loadFailed') }}</p>
          <UButton color="neutral" variant="ghost" :label="t('recovery.reload')" @click="reload" />
        </div>
      </div>
    </div>
  </article>
</template>

<style scoped>
.knowledge-card { min-width: 0; border-bottom: 1px solid var(--line); }
.knowledge-card h2 { margin: 0; }
.knowledge-card:has([aria-expanded="true"]) { border-bottom-color: var(--accent-line); }
.knowledge-card__toggle { width: 100%; gap: .75rem; min-height: 64px; padding: .7rem .5rem; text-align: start; white-space: normal; }
.knowledge-card__toggle > span:not(.iconify) { flex: 1; color: var(--text); font-size: 1rem; font-weight: 650; line-height: 1.4; }
.knowledge-card__toggle small { display: block; margin-top: .2rem; color: var(--text-muted); font-size: .78rem; font-weight: 400; }
.knowledge-card__toggle[aria-expanded="true"] :deep(.iconify:first-child) { color: var(--accent); }
.knowledge-card__body { display: grid; gap: .25rem; padding: .25rem .5rem .85rem; }
.knowledge-card__body footer { display: flex; }
@media (min-width: 640px) { .knowledge-card__body { padding-inline-start: 2.4rem; } }
.knowledge-card__watch { min-height: 44px; }
.knowledge-card__error { color: var(--text-muted); font-size: .8rem; }
</style>
