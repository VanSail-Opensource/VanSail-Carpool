<script setup lang="ts">
import { reactive, shallowRef, watch } from 'vue'
import { motion } from 'motion-v'

import type { SquadProduct, SquadProductWrite, SquadProfileWrite } from '@/api/types'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SwitchField from '@/components/common/SwitchField.vue'
import TxbAmountField from '@/components/common/TxbAmountField.vue'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'
import { moneyFromTxbInput, txbInputFromMinor } from '@/utils/format'
import AdminSquadProfileEditor from './squad-profile/AdminSquadProfileEditor.vue'
import AdminSquadFeaturesEditor from './squad-profile/AdminSquadFeaturesEditor.vue'
import { squadFeaturesPatch, validSquadFeatures, type SquadFeature } from './squad-profile/featureForm'
import { editableProfile } from './squad-profile/profileForm'
import ProductPricingSettings from './pricing/ProductPricingSettings.vue'

const props = defineProps<{
  squad: SquadProduct
  busy: boolean
  error?: string | null
}>()

const emit = defineEmits<{
  cancel: []
  save: [payload: SquadProductWrite]
}>()

const draft = reactive({
  billingMode: 'combo' as 'combo' | 'payg',
  paygPrice: '',
  paygState: 'normal' as 'normal' | 'hidden' | 'unavailable',
  priceTxb: '',
  visible: false,
  stockLimit: '',
  activationRequired: false,
  activationCode: '',
  dedicatedIp: false,
  profile: null as SquadProfileWrite | null,
  features: [] as SquadFeature[],
})
const profileAttempted = shallowRef(false)
const featuresTouched = shallowRef(false)
const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()

watch(() => props.squad, (squad) => {
  Object.assign(draft, {
    billingMode: squad.billingMode ?? 'combo',
    paygState: squad.paygState ?? 'normal',
    paygPrice: txbInputFromMinor(squad.paygPrice?.minor ?? '0'),
    priceTxb: txbInputFromMinor(squad.price.minor),
    visible: squad.visible,
    stockLimit: squad.stockLimit === null ? '' : String(squad.stockLimit ?? ''),
    activationRequired: squad.activationRequired,
    activationCode: '',
    dedicatedIp: squad.dedicatedIp ?? false,
    profile: editableProfile(squad.profile),
    features: squad.features?.map((feature) => ({ ...feature })) ?? [],
  })
  profileAttempted.value = false
  featuresTouched.value = false
}, { immediate: true })

function submit(): void {
  if (props.busy) return
  const priceTxbMinor = moneyFromTxbInput(draft.priceTxb)
  const paygPriceTxbMinor = moneyFromTxbInput(draft.paygPrice)
  if (draft.billingMode === 'payg' && (!paygPriceTxbMinor || BigInt(paygPriceTxbMinor) <= 0n)) return
  const stockLimitStr = String(draft.stockLimit ?? '').trim()
  const stockLimit = stockLimitStr === '' ? null : Number(stockLimitStr)
  if (!priceTxbMinor || (stockLimit !== null && (!Number.isInteger(stockLimit) || stockLimit < 0)) || !draft.profile || !validSquadFeatures(draft.features)) {
    profileAttempted.value = true
    return
  }
  emit('save', {
    billingMode: draft.billingMode,
    paygState: draft.paygState,
    paygPriceTxbMinor: paygPriceTxbMinor ?? '0',
    groupId: props.squad.groupId,
    name: props.squad.name,
    description: props.squad.description,
    priceTxbMinor,
    visible: draft.visible,
    stockLimit,
    activationRequired: draft.activationRequired,
    dedicatedIp: draft.dedicatedIp,
    ...(draft.activationCode.trim() ? { activationCode: draft.activationCode.trim() } : {}),
    profile: draft.profile,
    ...squadFeaturesPatch(draft.features, featuresTouched.value),
  })
}
</script>

<template>
  <USlideover :open="true" :title="t('adminSquad.edit', { name: squad.name })" :description="t('adminSquad.identityHint')" :ui="{ content: 'sm:max-w-3xl' }" :dismissible="!busy" @update:open="!$event && emit('cancel')">
    <template #body>
      <InlineNotice v-if="error" tone="warning">{{ error }}</InlineNotice>
      <UForm :state="draft" @submit="submit">
        <fieldset class="admin-editor-form squad-editor__fields" :disabled="busy">
          <div class="squad-editor__section">
            <h3>{{ t('adminSquad.profileSection') }}</h3>
            <AdminSquadProfileEditor v-model:profile="draft.profile" :show-validation="profileAttempted" />
          </div>
          <AdminSquadFeaturesEditor v-model="draft.features" :busy="busy" :show-validation="profileAttempted" @update:model-value="featuresTouched = true" />
          <div class="squad-editor__section squad-editor__billing">
            <h3>{{ t('adminSquad.billingSection') }}</h3>
            <UFormField name="billingMode" :label="t('payg.billingMode')" :hint="draft.billingMode === 'combo' ? t('adminSquad.hourlySeparateHint') : undefined">
              <USelect v-model="draft.billingMode" :items="[{ label: t('adminSquad.billingModeFixedTerm'), value: 'combo' }, { label: t('payg.title'), value: 'payg' }]" />
            </UFormField>
            <UFormField v-if="draft.billingMode === 'payg'" :label="t('payg.adminState')"><USelect v-model="draft.paygState" :items="(['normal', 'hidden', 'unavailable'] as const).map(value => ({ value, label: t(`payg.adminStates.${value}`) }))" class="w-full" /></UFormField>
            <InlineNotice v-if="draft.billingMode === 'payg'">{{ t('payg.adminHint') }}</InlineNotice>
            <TxbAmountField v-if="draft.billingMode === 'payg'" id="squad-payg-price" v-model="draft.paygPrice" :label="t('payg.price')" min-minor="1" required />
            <TxbAmountField v-else id="squad-price" v-model="draft.priceTxb" :label="t('adminSquad.price')" min-minor="0" required />
            <UFormField v-if="draft.billingMode === 'combo'" name="squad-stock-limit" :label="t('adminSquad.stockLimit')" :hint="t('adminSquad.stockLimitHint')"><UInput v-model="draft.stockLimit" type="number" min="0" step="1" inputmode="numeric" :placeholder="t('adminSquad.stockUnlimited')" /></UFormField>
            <SwitchField v-if="draft.billingMode === 'combo'" id="squad-visible" v-model="draft.visible" :label="t('adminSquad.visible')" :help="t('adminSquad.visibleHint')" />
            <SwitchField v-if="draft.billingMode === 'combo'" id="squad-activation-required" v-model="draft.activationRequired" :label="t('adminSquad.activationRequired')" :help="t('adminSquad.activationRequiredHint')" />
            <SwitchField id="squad-dedicated-ip" v-model="draft.dedicatedIp" :label="t('adminSquad.dedicatedIp')" :help="t('adminSquad.dedicatedIpHint')" />
            <motion.div v-if="draft.billingMode === 'combo' && draft.activationRequired" layout :initial="reducedMotion ? { opacity: 0 } : { opacity: 0, y: 4 }" :animate="{ opacity: 1, y: 0 }" :transition="{ duration: reducedMotion ? 0.08 : 0.18, ease: 'easeOut' }"><UFormField name="squad-activation-code" :label="t('adminSquad.activationCode')" :hint="t('adminSquad.activationCodeHint')" required><UInput v-model="draft.activationCode" type="password" autocomplete="new-password" inputmode="text" /></UFormField></motion.div>
          </div>
          <UButton class="catalog-editor__wide" type="submit" icon="i-ph-floppy-disk" :loading="busy" :disabled="busy" :label="busy ? t('common.saving') : t('adminSquad.saveSquad')" />
          <ProductPricingSettings class="catalog-editor__wide" :kind="squad.billingMode === 'payg' ? 'payg' : 'addon'" :product-id="squad.groupId" />
        </fieldset>
      </UForm>
    </template>
  </USlideover>
</template>

<style scoped>
.squad-editor__fields { margin: 0; padding: 0; border: 0; min-width: 0; }
.squad-editor__section { display: grid; gap: 1rem; min-width: 0; }
.squad-editor__section h3 { margin: 0; color: var(--text); font-size: .95rem; font-weight: 650; }
.squad-editor__billing { padding-top: 1rem; border-top: 1px solid var(--line); }
</style>
