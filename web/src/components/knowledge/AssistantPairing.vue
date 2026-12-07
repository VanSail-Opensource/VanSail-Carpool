<script setup lang="ts">
import { onMounted, onScopeDispose, shallowRef, useTemplateRef } from 'vue'
import { aiAssistedControlApi, type AssistantOTP } from '@/api/aiAssistedControl'
import { useClipboard } from '@/composables/useClipboard'
import { localizedError, useI18n } from '@/i18n'
import { selectFieldText } from '@/utils/browserClipboard'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const { copied, failed, copy, reset } = useClipboard()
const name = shallowRef('')
const code = shallowRef<AssistantOTP | null>(null)
const codeField = useTemplateRef('codeField')
const busy = shallowRef(false)
const error = shallowRef('')
const expired = shallowRef(false)
let request: InstanceType<typeof globalThis.AbortController> | undefined
let deadline: number | undefined

function clearCode() {
  globalThis.window.clearTimeout(deadline)
  code.value = null
  reset()
}

function expireCode() {
  if (!code.value || Date.parse(code.value.expiresAt) > Date.now()) return
  clearCode()
  expired.value = true
}

function discard() {
  request?.abort()
  request = undefined
  clearCode()
  name.value = ''
  error.value = ''
  busy.value = false
  expired.value = false
}

async function generate() {
  if (busy.value) return
  clearCode()
  expired.value = false
  error.value = ''
  busy.value = true
  const current = new globalThis.AbortController()
  request = current
  try {
    const issued = await aiAssistedControlApi.issueCode(name.value.trim(), current.signal)
    if (current.signal.aborted) return
    const remaining = Date.parse(issued.expiresAt) - Date.now()
    if (!issued.otp || !Number.isFinite(remaining) || remaining <= 0) {
      error.value = t('knowledge.codeFailed')
      return
    }
    code.value = issued
    deadline = globalThis.window.setTimeout(expireCode, remaining)
  } catch (caught) {
    if (!current.signal.aborted) error.value = localizedError(caught, 'knowledge.codeFailed')
  } finally {
    if (request === current) {
      busy.value = false
      request = undefined
    }
  }
}

async function copyCode() {
  expireCode()
  if (code.value && !await copy(code.value.otp)) {
    codeField.value?.inputRef?.focus()
    codeField.value?.inputRef?.select()
  }
}

onMounted(() => {
  globalThis.window.addEventListener('pagehide', discard)
  globalThis.window.addEventListener('txc:session-cleared', discard)
  globalThis.document.addEventListener('visibilitychange', expireCode)
})
onScopeDispose(() => {
  discard()
  globalThis.window.removeEventListener('pagehide', discard)
  globalThis.window.removeEventListener('txc:session-cleared', discard)
  globalThis.document.removeEventListener('visibilitychange', expireCode)
})
</script>

<template>
  <section class="assistant-pairing" aria-labelledby="control-authorize">
    <h2 id="control-authorize"><span class="control-step" aria-hidden="true">2</span>{{ t('knowledge.authorize') }}</h2>
    <p>{{ t('knowledge.codeHint') }}</p>
    <form class="pairing-form" @submit.prevent="generate">
      <UFormField :label="t('knowledge.name')" name="assistant">
        <UInput v-model="name" class="w-full" :maxlength="80" :disabled="busy" :placeholder="t('knowledge.namePlaceholder')" autocomplete="off" />
      </UFormField>
      <UButton type="submit" color="primary" variant="solid" icon="i-ph-key-bold" :loading="busy" :disabled="busy" :label="t(code ? 'knowledge.replace' : 'knowledge.generate')" data-haptic="confirm" />
    </form>
    <p v-if="code" class="pairing-note">{{ t('knowledge.replaceHint') }}</p>
    <p v-if="error" class="control-error" role="alert">{{ error }}</p>
    <p v-if="expired" role="status">{{ t('knowledge.codeExpired') }}</p>
    <div v-if="code" class="issued-code">
      <label for="control-code">{{ t('knowledge.code') }}</label>
      <div class="control-actions">
        <UInput
          id="control-code" ref="codeField" class="code-field" type="text" readonly autocomplete="off" spellcheck="false"
          :model-value="code.otp" @focus="selectFieldText"
        />
        <UButton color="neutral" variant="outline" :icon="copied ? 'i-ph-check-bold' : 'i-ph-copy-bold'" :label="t('knowledge.copyCode')" data-haptic="copy" @click="copyCode" />
      </div>
      <p role="status">{{ failed ? t('knowledge.manualCopy') : copied ? t('knowledge.copiedCode') : t('knowledge.codeExpiry', { time: formatDateTime(code.expiresAt) }) }}</p>
    </div>
  </section>
</template>

<style scoped>
.pairing-form { display: flex; flex-wrap: wrap; align-items: end; gap: .55rem; }
.pairing-form > :first-child { flex: 1 1 13rem; min-width: 0; }
.pairing-form :deep(input), .code-field :deep(input) { min-height: 44px; font-size: .95rem; }
.pairing-note { font-size: .76rem; color: var(--text-faint); }
.issued-code { display: grid; gap: .4rem; padding: .7rem .8rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: var(--surface-raised); }
.issued-code label { font-size: .76rem; font-weight: 600; color: var(--text-muted); }
.code-field { flex: 1 1 14rem; min-width: 0; }
.code-field :deep(input) { font-family: var(--font-mono); user-select: text; }
</style>
