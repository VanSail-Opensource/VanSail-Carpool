<script setup lang="ts">
import { computed, useTemplateRef, watch } from 'vue'
import { useClipboard } from '@/composables/useClipboard'
import { useI18n } from '@/i18n'
import { selectFieldText } from '@/utils/browserClipboard'

const { t } = useI18n()
const prompt = computed(() => t('knowledge.bootstrap', { origin: globalThis.window.location.origin }))
const preview = useTemplateRef('preview')
const field = useTemplateRef('field')
const { copied, failed, copy, reset } = useClipboard()
watch(prompt, reset, { flush: 'sync' })

async function copyPrompt() {
  if (await copy(prompt.value) || !preview.value || !field.value) return
  preview.value.open = true
  field.value.textareaRef?.focus()
  field.value.textareaRef?.select()
}
</script>

<template>
  <section class="knowledge-prompt" aria-labelledby="control-starter">
    <h2 id="control-starter"><span class="control-step" aria-hidden="true">1</span>{{ t('knowledge.starter') }}</h2>
    <p>{{ t('knowledge.starterHint') }}</p>
    <div class="control-actions">
      <UButton
        type="button" color="primary" variant="soft" :icon="copied ? 'i-ph-check-bold' : 'i-ph-copy-bold'"
        :label="t('knowledge.copyPrompt')" @click="copyPrompt"
      />
      <span class="control-message" role="status">{{ failed ? t('knowledge.manualCopy') : copied ? t('knowledge.promptCopied') : '' }}</span>
    </div>
    <details ref="preview">
      <summary>{{ t('knowledge.preview') }}</summary>
      <UTextarea
        ref="field" class="w-full" :ui="{ base: 'prompt-text' }" :model-value="prompt" :rows="8" readonly :aria-label="t('knowledge.starter')"
        spellcheck="false" @focus="selectFieldText"
      />
    </details>
  </section>
</template>

<style scoped>
.knowledge-prompt summary { display: list-item; width: fit-content; align-content: center; cursor: pointer; color: var(--text-muted); font-size: .8rem; }
.knowledge-prompt :deep(.prompt-text) { display: block; width: 100%; resize: vertical; border: 1px solid var(--line); background: var(--canvas-soft); color: var(--text); border-radius: var(--radius-control); padding: .7rem .8rem; font: inherit; font-size: .82rem; line-height: 1.5; white-space: pre-wrap; user-select: text; }
</style>
