<script setup lang="ts">
import { computed, reactive, shallowRef, watch } from 'vue'
import { ApiError } from '@/api/http'
import { xnodeMemberApi, type MemberRoutingTemplateResult, type RoutingTemplate } from '@/api/xnodeMember'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { localizedError, useI18n } from '@/i18n'
import { hideTelegramKeyboard } from '@/utils/telegramCapabilities'
import { notifyHaptic } from '@/utils/telegramHaptics'
import {
  memberRoutingNetworks,
  memberRoutingProtocols,
  validateRoutingTemplateDraft,
  type MemberRoutingNetwork,
  type MemberRoutingProtocol,
  type RoutingTemplateDraft,
} from './routingTemplateValidation'

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ revision: number; editing?: RoutingTemplate | null }>()
const emit = defineEmits<{ saved: [result: MemberRoutingTemplateResult] }>()

const { t } = useI18n()
const isEdit = computed(() => Boolean(props.editing))
const saving = shallowRef(false)
const submitError = shallowRef<string | null>(null)
const serverIssues = shallowRef<Array<{ field: string; line?: number; value?: string; code: string; message: string }>>([])
const fieldErrors = shallowRef<Partial<Record<'id' | 'name' | 'domains' | 'ips' | 'port' | 'match', string>>>({})

const draft = reactive<RoutingTemplateDraft>({
  id: '',
  name: '',
  domainsText: '',
  ipsText: '',
  port: '',
  networks: [],
  protocols: [],
})

function resetDraft() {
  const src = props.editing
  draft.id = src?.id ?? ''
  draft.name = src?.name ?? ''
  draft.domainsText = (src?.match.domain ?? []).join('\n')
  draft.ipsText = (src?.match.ip ?? []).join('\n')
  draft.port = src?.match.port ?? ''
  draft.networks = (src?.match.network ?? []).filter((v): v is MemberRoutingNetwork => v === 'tcp' || v === 'udp')
  draft.protocols = (src?.match.protocol ?? []).filter((v): v is MemberRoutingProtocol => memberRoutingProtocols.includes(v as MemberRoutingProtocol))
  fieldErrors.value = {}
  serverIssues.value = []
  submitError.value = null
}

watch([open, () => props.editing], ([visible]) => {
  if (visible) resetDraft()
})

function toggleNetwork(value: MemberRoutingNetwork, enabled: boolean) {
  draft.networks = enabled ? [...new Set([...draft.networks, value])] : draft.networks.filter(n => n !== value)
}

function toggleProtocol(value: MemberRoutingProtocol, enabled: boolean) {
  draft.protocols = enabled ? [...new Set([...draft.protocols, value])] : draft.protocols.filter(p => p !== value)
}

function closeModal() {
  hideTelegramKeyboard()
  if (!saving.value) open.value = false
}

const canCloseBack = computed(() => open.value && !saving.value)
useTelegramBackButton(canCloseBack, closeModal)

async function submit() {
  if (saving.value) return
  hideTelegramKeyboard()
  submitError.value = null
  serverIssues.value = []
  const checked = validateRoutingTemplateDraft(draft)
  fieldErrors.value = checked.errors
  if (!checked.match || !checked.name) {
    notifyHaptic('error')
    return
  }
  saving.value = true
  try {
    const result = isEdit.value && props.editing
      ? await xnodeMemberApi.updateRoutingTemplate(props.editing.id, { revision: props.revision, name: checked.name, match: checked.match })
      : await xnodeMemberApi.createRoutingTemplate({ revision: props.revision, ...(checked.id ? { id: checked.id } : {}), name: checked.name, match: checked.match })
    notifyHaptic('success')
    emit('saved', result)
    open.value = false
  } catch (caught) {
    notifyHaptic('error')
    if (caught instanceof ApiError && caught.code === 'ROUTING_TEMPLATE_VALIDATION_FAILED' && caught.issues?.length) {
      serverIssues.value = caught.issues
      submitError.value = t('advanced.templateErrors.summary', { count: caught.issues.length })
    } else if (caught instanceof ApiError && caught.code === 'XNODE_CONFLICT') {
      submitError.value = t('managedRouting.myTemplates.conflict')
    } else if (caught instanceof ApiError && ['routing_loop', 'routing_overlap_unproven', 'routing_analysis_limit'].includes(caught.code)) {
      submitError.value = t(`managedRouting.errors.${caught.code}`)
    } else {
      submitError.value = localizedError(caught, 'managedRouting.myTemplates.saveFailed')
    }
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <UModal
    v-model:open="open"
    :title="t(isEdit ? 'managedRouting.myTemplates.editTitle' : 'managedRouting.myTemplates.createTitle')"
    :description="t('managedRouting.myTemplates.modalHint')"
    :dismissible="!saving"
    :close="saving ? false : { 'data-haptic': 'dismiss', 'aria-label': t('common.close') }"
    scrollable
  >
    <template #body>
      <form id="member-routing-template-form" class="grid gap-4 min-w-0" novalidate @submit.prevent="submit">
        <UAlert v-if="submitError" color="error" variant="soft" :title="submitError">
          <template v-if="serverIssues.length" #description>
            <ul class="mt-2 grid gap-1 text-xs">
              <li v-for="(issue, idx) in serverIssues" :key="idx" class="font-mono break-words">
                <strong class="uppercase">{{ issue.field }}</strong>
                <span v-if="issue.line"> ({{ t('advanced.templateErrors.line', { line: issue.line }) }})</span>:
                {{ issue.message }}
                <span v-if="issue.value" class="opacity-80">[{{ issue.value }}]</span>
              </li>
            </ul>
          </template>
        </UAlert>
        <UAlert v-if="fieldErrors.match" color="warning" variant="soft" :description="t('managedRouting.myTemplates.validation.emptyMatch')" />
        <div class="grid gap-3 sm:grid-cols-2">
          <UFormField :label="t('common.name')" required :error="fieldErrors.name ? t('managedRouting.myTemplates.validation.name') : undefined">
            <UInput v-model="draft.name" :maxlength="64" :placeholder="t('managedRouting.myTemplates.namePlaceholder')" :disabled="saving" class="w-full" />
          </UFormField>
          <UFormField v-if="!isEdit" :label="t('managedRouting.myTemplates.idLabel')" :hint="t('managedRouting.myTemplates.optional')" :error="fieldErrors.id ? t('managedRouting.myTemplates.validation.id') : undefined">
            <UInput v-model="draft.id" :maxlength="48" :placeholder="t('managedRouting.myTemplates.idPlaceholder')" :disabled="saving" class="w-full font-mono" />
          </UFormField>
          <UFormField v-else :label="t('managedRouting.ports')" :error="fieldErrors.port ? t('managedRouting.myTemplates.validation.port') : undefined">
            <UInput v-model="draft.port" :maxlength="128" :placeholder="t('managedRouting.portsHint')" :disabled="saving" class="w-full font-mono" />
          </UFormField>
        </div>
        <UFormField v-if="!isEdit" :label="t('managedRouting.ports')" :error="fieldErrors.port ? t('managedRouting.myTemplates.validation.port') : undefined">
          <UInput v-model="draft.port" :maxlength="128" :placeholder="t('managedRouting.portsHint')" :disabled="saving" class="w-full font-mono" />
        </UFormField>
        <UFormField :label="t('managedRouting.domains')" :help="t('managedRouting.myTemplates.domainsHelp')" :error="fieldErrors.domains ? t('managedRouting.myTemplates.validation.domains') : undefined">
          <UTextarea v-model="draft.domainsText" :rows="4" :placeholder="t('managedRouting.myTemplates.domainsPlaceholder')" :disabled="saving" class="w-full font-mono" />
        </UFormField>
        <UFormField :label="t('managedRouting.ips')" :help="t('managedRouting.myTemplates.ipsHelp')" :error="fieldErrors.ips ? t('managedRouting.myTemplates.validation.ips') : undefined">
          <UTextarea v-model="draft.ipsText" :rows="3" :placeholder="t('managedRouting.myTemplates.ipsPlaceholder')" :disabled="saving" class="w-full font-mono" />
        </UFormField>
        <div class="grid gap-4 sm:grid-cols-2">
          <fieldset :disabled="saving" class="tpl-group">
            <legend>{{ t('managedRouting.networks') }}</legend>
            <div class="tpl-checks">
              <UCheckbox v-for="net in memberRoutingNetworks" :key="net" :model-value="draft.networks.includes(net)" :label="net.toUpperCase()" @update:model-value="toggleNetwork(net, $event === true)" />
            </div>
          </fieldset>
          <fieldset :disabled="saving" class="tpl-group">
            <legend>{{ t('managedRouting.myTemplates.protocolsLabel') }}</legend>
            <div class="tpl-checks">
              <UCheckbox v-for="proto in memberRoutingProtocols" :key="proto" :model-value="draft.protocols.includes(proto)" :label="proto.toUpperCase()" @update:model-value="toggleProtocol(proto, $event === true)" />
            </div>
          </fieldset>
        </div>
      </form>
    </template>
    <template #footer>
      <div class="button-row">
        <UButton type="button" color="neutral" variant="soft" :label="t('common.cancel')" :disabled="saving" data-haptic="dismiss" @click="closeModal" />
        <UButton type="submit" form="member-routing-template-form" color="primary" variant="solid" :loading="saving" :label="t('common.save')" data-haptic="confirm" />
      </div>
    </template>
  </UModal>
</template>

<style scoped>
.tpl-group { margin: 0; padding: 0; border: 0; display: grid; gap: .5rem; }
.tpl-group legend { font-size: .82rem; font-weight: 600; color: var(--text); }
.tpl-checks { display: flex; flex-wrap: wrap; gap: .75rem 1rem; }
</style>
