<script setup lang="ts">
import type { OnboardingAgreement } from '@/api/features'
import { selectionHaptic } from '@/utils/telegram'
import { agreementIcon } from './agreementIcons'

const props = defineProps<{ agreements: readonly OnboardingAgreement[]; selectedIds: readonly string[]; allAccepted: boolean; loading: boolean; showAction?: boolean }>()
const emit = defineEmits<{ submit: []; toggle: [id: string] }>()

function toggleAgreement(id: string): void {
  if (!props.agreements.some((agreement) => agreement.id === id)) return
  selectionHaptic()
  emit('toggle', id)
}
</script>

<template>
  <section class="onboarding-panel">
    <header class="onboarding-panel__header">
      <span class="feature-icon feature-icon--warning"><UIcon name="i-ph-shield-warning-fill" /></span>
      <h1>{{ agreements[0]?.pageTitle || $t('onboarding.agreementTitle') }}</h1>
    </header>

    <div class="agreement-list">
      <label v-for="(agreement, index) in agreements" :key="agreement.id" :for="`agreement-${index}`" class="agreement-callout agreement-callout--selectable" :class="`agreement-callout--${agreement.color || 'warning'}`">
        <UIcon :name="agreementIcon(agreement.icon)" aria-hidden="true" />
        <span><strong>{{ agreement.title }}</strong><small :id="`agreement-body-${index}`">{{ agreement.body }}</small></span>
        <UCheckbox
          :id="`agreement-${index}`"
          :aria-describedby="`agreement-body-${index}`"
          :disabled="loading"
          :model-value="selectedIds.includes(agreement.id)"
          :aria-label="agreement.title"
          @update:model-value="toggleAgreement(agreement.id)"
        />
      </label>
    </div>

    <UButton
      v-if="showAction !== false"
      block
      trailing-icon="i-ph-arrow-right"
      :disabled="!allAccepted || loading"
      :loading="loading"
      :label="loading ? $t('onboarding.finishing') : $t('onboarding.finish')"
      data-haptic="confirm"
      @click="$emit('submit')"
    />
  </section>
</template>

<style scoped>
.onboarding-panel__header { display: grid; grid-template-columns: auto minmax(0, 1fr); align-items: center; gap: 0.75rem; }
.onboarding-panel__header h1 { min-width: 0; margin: 0; }
.agreement-list { display: grid; gap: 0.65rem; }
.agreement-callout--selectable { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; align-items: start; cursor: pointer; }
.agreement-callout--selectable strong, .agreement-callout--selectable small { display: block; }
.agreement-callout--selectable small { margin-top: 0.25rem; color: var(--text-muted); font-size: 0.875rem; line-height: 1.55; overflow-wrap: anywhere; }
.agreement-callout--selectable:focus-within { outline: 2px solid var(--accent); outline-offset: 2px; }
</style>
