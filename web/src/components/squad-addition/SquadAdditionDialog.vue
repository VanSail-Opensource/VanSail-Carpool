<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'
import PricingQuoteNotice from '@/components/common/PricingQuoteNotice.vue'
import { useRouter } from 'vue-router'

import type { Purchase, SquadProduct } from '@/api/types'
import CatalogCouponStep from '@/components/catalog/CatalogCouponStep.vue'
import CatalogSquadStep from '@/components/catalog/CatalogSquadStep.vue'
import SquadActivationDialog from '@/components/catalog/SquadActivationDialog.vue'
import { useCatalogSquadPresentation } from '@/components/catalog/useCatalogSquadPresentation'
import { useSquadAddition } from '@/composables/useSquadAddition'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useTelegramVerticalSwipeLock } from '@/composables/useTelegramVerticalSwipeLock'

const open = defineModel<boolean>('open', { required: true })
const props = defineProps<{ active: Purchase }>()
const emit = defineEmits<{ changed: [] }>()
const router = useRouter()
const { reducedMotion } = useMotionPreferences()
const step = shallowRef(1)
const activationOpen = shallowRef(false)
const activationTarget = shallowRef<SquadProduct | null>(null)
const activationPrompting = shallowRef(false)
let activationResolver: ((code: string | null) => void) | null = null
let generation = 0
const emptyIncludedIds = computed<readonly string[]>(() => [])
const activeSquadUuids = computed(() => props.active.squadUuids)
const {
  couponGrants, selectedCouponGrantId, eligibleCoupons,
  selectedSquadIds, quote, purchase, loading, quoting, purchasing, needsBalance, error,
  visibleSquads, selectedSquads, activationSquads, quoteUsable, quoteStatus, reset, toggleSquad, load, refreshQuote, confirmPurchase,
} = useSquadAddition({ comboId: () => props.active.comboId, purchaseId: () => props.active.id, activeSquadUuids: () => activeSquadUuids.value })
const { orderedIds } = useCatalogSquadPresentation(visibleSquads, emptyIncludedIds)

watch([open, () => props.active.id], ([visible]) => {
  generation++
  activationPrompting.value = false
  if (activationResolver) resolveActivation(null)
  if (!visible) {
    reset()
    return
  }
  step.value = 1
  reset()
  void load()
}, { immediate: true })

async function continueToCheckout(): Promise<void> {
  const ticket = generation
  if (!selectedSquadIds.value.length || !(await refreshQuote())) return
  if (ticket !== generation || !open.value) return
  step.value = 2
}

async function requestActivationCode(squad: SquadProduct): Promise<string | null> {
  activationTarget.value = squad
  activationOpen.value = true
  return new Promise((resolve) => { activationResolver = resolve })
}

function resolveActivation(code: string | null): void {
  const resolve = activationResolver
  activationResolver = null
  activationOpen.value = false
  activationTarget.value = null
  resolve?.(code)
}

async function confirm(): Promise<void> {
  if (activationPrompting.value) return
  const ticket = generation
  activationPrompting.value = true
  try {
    const codes: Record<string, string> = {}
    for (const squad of activationSquads.value) {
      const code = await requestActivationCode(squad)
      if (!code || ticket !== generation || !open.value) return
      codes[squad.groupId] = code
    }
    if (await confirmPurchase(codes) && ticket === generation) emit('changed')
  } finally {
    if (ticket === generation) activationPrompting.value = false
  }
}

function close(): void {
  open.value = false
}

function backToSelection(): void {
  if (!purchasing.value && !activationPrompting.value) step.value = 1
}

useTelegramBackButton(computed(() => open.value && !purchasing.value && !activationPrompting.value), () => {
  if (step.value === 2) backToSelection()
  else close()
})
useTelegramVerticalSwipeLock(open)

function goHome(): void {
  close()
  void router.push('/home')
}

onScopeDispose(() => { generation++; if (activationResolver) resolveActivation(null) })
</script>

<template>
  <UModal v-model:open="open" :title="$t('home.squadAddition.title')" :description="$t('home.squadAddition.description')" :close="false" :ui="{ content: 'tg-glass-modal tg-glass-surface squad-addition-dialog__modal' + (reducedMotion ? ' squad-addition-dialog__modal--reduced' : ''), header: 'tg-overlay-header--centered', wrapper: 'tg-overlay-copy--centered', body: 'overscroll-contain', footer: 'justify-end flex-wrap' }" scrollable>
    <template #body>
      <div class="squad-addition-dialog">
        <UStepper :model-value="step - 1" :items="[{ title: $t('home.squadAddition.steps.choose') }, { title: $t('home.squadAddition.steps.checkout') }]" :linear="true" disabled size="sm" aria-hidden="true" />
        <p role="status" class="sr-only">{{ $t('home.squadAddition.progress', { current: step, total: 2, title: $t(step === 1 ? 'home.squadAddition.steps.choose' : 'home.squadAddition.steps.checkout') }) }}</p>
        <Transition name="squad-addition-step" :mode="reducedMotion ? undefined : 'out-in'" :css="!reducedMotion">
          <div :key="loading ? 'loading' : step">
            <USkeleton v-if="loading" class="h-48" />
            <template v-else-if="step === 1">
              <CatalogSquadStep :squads="visibleSquads" :selected-ids="selectedSquadIds" :included-ids="emptyIncludedIds" :ordered-ids="orderedIds" @toggle="toggleSquad" />
              <CatalogCouponStep v-model:coupon-grant-id="selectedCouponGrantId" :coupons="couponGrants" :eligible-ids="eligibleCoupons.map(grant => grant.id)" :quoting="quoting" @redeemed="load()" />
            </template>
            <SquadAdditionCheckout v-else :squads="selectedSquads" :quote="quote" :quote-ready="quoteUsable" :purchase="purchase" :quoting="quoting" :purchasing="purchasing || activationPrompting" :needs-balance="needsBalance" :error="error" @back="backToSelection" @confirm="confirm" @home="goHome" />
          </div>
        </Transition>
        <PricingQuoteNotice :state="quoteStatus" :valid-until="quote?.quoteValidUntil" @retry="refreshQuote()" />
        <UAlert v-if="step === 1 && error" color="warning" variant="soft" icon="i-ph-warning-circle" :description="error" />
      </div>
    </template>
    <template v-if="step === 1" #footer>
      <UButton color="neutral" variant="outline" :label="$t('common.cancel')" data-haptic="dismiss" @click="close" />
      <UButton :disabled="loading || !selectedSquadIds.length" :label="$t('catalog.continue')" data-haptic="confirm" @click="continueToCheckout" />
    </template>
  </UModal>
  <SquadActivationDialog v-model:open="activationOpen" :squad="activationTarget" @submit="resolveActivation" @cancel="resolveActivation(null)" />
</template>

<style scoped>
.squad-addition-dialog { display: grid; gap: 1rem; min-width: 0; padding-bottom: max(0.25rem, env(safe-area-inset-bottom)); }
:global(.squad-addition-dialog__modal) { width: min(52rem, 100%); }
.squad-addition-step-enter-active, .squad-addition-step-leave-active { transition: opacity 180ms cubic-bezier(.2, 0, 0, 1), transform 180ms cubic-bezier(.2, 0, 0, 1); }
.squad-addition-step-enter-from, .squad-addition-step-leave-to { opacity: 0; transform: translateY(6px); }
:global(.squad-addition-dialog__modal[data-state='open']) { animation: squad-addition-open 160ms ease-out; }
:global(.squad-addition-dialog__modal[data-state='closed']) { animation: squad-addition-close 160ms ease-out; }
@keyframes squad-addition-open { from { opacity: 0; } to { opacity: 1; } }
@keyframes squad-addition-close { from { opacity: 1; } to { opacity: 0; } }
@media (prefers-reduced-motion: reduce) { :global(.squad-addition-dialog__modal) { animation: none; } }
:global(.squad-addition-dialog__modal--reduced[data-state]) { animation: none; }

@media (max-width: 639px) {
  :global(.squad-addition-dialog__modal) { width: 100%; }
}
</style>
