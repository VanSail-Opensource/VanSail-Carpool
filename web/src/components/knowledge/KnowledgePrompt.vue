<script setup lang="ts">
import { selectFieldText } from '@/utils/browserClipboard'
import { computed, watch } from 'vue'
import { useClipboard } from '@/composables/useClipboard'
import { useI18n } from '@/i18n'
import type { KnowledgeTopicId } from './knowledgeTopics'

const props = defineProps<{ topic: KnowledgeTopicId }>()
const { t } = useI18n()
const prompt = computed(() => t(`knowledgePrompts.prompts.${props.topic}`) + '\n\n' + t('knowledgePrompts.promptInstructions'))
const { copied, failed, copy, reset } = useClipboard()
watch(prompt, reset, { flush: 'sync' })
</script>

<template>
  <div class="knowledge-prompt">
    <UTextarea
      v-if="failed" class="w-full min-w-0" :rows="5" readonly autofocus
      :aria-label="t('knowledgePrompts.copyPrompt')" :model-value="prompt" @focus="selectFieldText"
    />
    <p v-else class="knowledge-prompt__text">{{ prompt }}</p>
    <UButton
      color="primary" variant="soft" :icon="copied ? 'i-ph-check-bold' : 'i-ph-copy-bold'"
      :label="t('knowledgePrompts.copyPrompt')" @click="copy(prompt)"
    />
    <p class="knowledge-prompt__status" role="status">{{ failed ? t('knowledgePrompts.copyManually') : copied ? t('knowledgePrompts.promptCopied') : '' }}</p>
  </div>
</template>

<style scoped>
.knowledge-prompt { display: flex; flex-wrap: wrap; align-items: center; gap: .65rem; padding: 1rem; border-radius: var(--radius-control); background: var(--surface-raised); }
.knowledge-prompt__text { width: 100%; margin: 0 0 .25rem; color: var(--text); font-size: .9rem; line-height: 1.6; white-space: pre-line; overflow-wrap: anywhere; user-select: text; -webkit-user-select: text; }
.knowledge-prompt :deep(button) { min-height: 44px; }
.knowledge-prompt__status { margin: 0; color: var(--text-muted); font-size: .8rem; }
</style>
