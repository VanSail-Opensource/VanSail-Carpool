<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'

import type { ActivityResult } from '@/api/features'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useI18n } from '@/i18n'
import { haptic, notifyHaptic } from '@/utils/telegramHaptics'
import ActivityResultContent from './ActivityResultContent.vue'
import CheckInDice, { type DicePhase } from './CheckInDice.vue'
import CheckInMultiplierStage from './CheckInMultiplierStage.vue'
import { rewardToDiceFace, type DiceFace } from './checkInDice'

type CheckInStage = DicePhase | 'multiplying'

const props = withDefaults(defineProps<{
  result: ActivityResult | null
  checkingIn?: boolean
  rewardMinTxbMinor?: string
  rewardMaxTxbMinor?: string
}>(), {
  checkingIn: false,
  rewardMinTxbMinor: undefined,
  rewardMaxTxbMinor: undefined,
})
const emit = defineEmits<{ close: [] }>()
const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()

const stage = shallowRef<CheckInStage>(
  props.checkingIn ? 'rolling' : (props.result?.kind === 'check_in' ? 'revealed' : 'idle'),
)
const diceFace = shallowRef<DiceFace>(resolveFace(props.result))
let rollStartedAt = props.checkingIn ? Date.now() : 0
let rollTimer: ReturnType<typeof globalThis.setTimeout> | undefined
let landTimer: ReturnType<typeof globalThis.setTimeout> | undefined
let multTimer: ReturnType<typeof globalThis.setTimeout> | undefined
let multPulseTimer: ReturnType<typeof globalThis.setTimeout> | undefined

function clearTimers(): void {
  if (rollTimer !== undefined) { globalThis.clearTimeout(rollTimer); rollTimer = undefined }
  if (landTimer !== undefined) { globalThis.clearTimeout(landTimer); landTimer = undefined }
  if (multTimer !== undefined) { globalThis.clearTimeout(multTimer); multTimer = undefined }
  if (multPulseTimer !== undefined) { globalThis.clearTimeout(multPulseTimer); multPulseTimer = undefined }
}

function hasMultiplierBoost(result: ActivityResult | null): boolean {
  return Boolean(
    result
    && result.kind === 'check_in'
    && result.reward.kind === 'txb_delta'
    && (result.boostCount ?? 0) >= 3
    && result.baseRewardTxbMinor,
  )
}

function resolveFace(result: ActivityResult | null): DiceFace {
  if (!result || result.kind !== 'check_in') return 6
  const minor = result.reward.kind === 'txb_delta'
    ? (result.reward.txbDeltaMinor ?? String(result.reward.resolvedValue ?? 0))
    : undefined
  return rewardToDiceFace(minor, props.rewardMinTxbMinor, props.rewardMaxTxbMinor)
}

function beginLanding(result: ActivityResult): void {
  clearTimers()
  diceFace.value = resolveFace(result)
  const remainingRoll = reducedMotion.value ? 0 : Math.max(0, 620 - (Date.now() - rollStartedAt))
  rollTimer = globalThis.setTimeout(() => {
    rollTimer = undefined
    stage.value = 'landing'
    haptic('action')
    const landDuration = reducedMotion.value ? 120 : 620
    landTimer = globalThis.setTimeout(() => {
      landTimer = undefined
      if (hasMultiplierBoost(result)) {
        stage.value = 'multiplying'
        haptic('action')
        if (!reducedMotion.value) {
          multPulseTimer = globalThis.setTimeout(() => {
            multPulseTimer = undefined
            haptic('confirm')
          }, 340)
        }
        const multDuration = reducedMotion.value ? 280 : 1200
        multTimer = globalThis.setTimeout(() => {
          multTimer = undefined
          stage.value = 'revealed'
          notifyHaptic('success')
        }, multDuration)
        return
      }
      stage.value = 'revealed'
      notifyHaptic('success')
    }, landDuration)
  }, remainingRoll)
}

watch(() => props.checkingIn, (active, previous) => {
  if (active) {
    clearTimers()
    rollStartedAt = Date.now()
    stage.value = 'rolling'
    return
  }
  if (previous && !props.result) {
    clearTimers()
    stage.value = 'idle'
  }
})

watch(() => props.result, (next) => {
  if (!next) {
    if (!props.checkingIn) {
      clearTimers()
      stage.value = 'idle'
    }
    return
  }
  if (next.kind === 'check_in') {
    diceFace.value = resolveFace(next)
    if (stage.value === 'rolling') beginLanding(next)
    else stage.value = 'revealed'
  } else {
    clearTimers()
    stage.value = 'idle'
  }
})

onScopeDispose(clearTimers)

const isCheckInAnimating = computed(() => stage.value === 'rolling' || stage.value === 'landing' || stage.value === 'multiplying')
const isOpen = computed(() => Boolean(props.result) || props.checkingIn || isCheckInAnimating.value)
const canDismiss = computed(() => !props.checkingIn && !isCheckInAnimating.value)
const finalRewardMinor = computed(() => props.result?.reward.kind === 'txb_delta'
  ? (props.result.reward.txbDeltaMinor ?? String(props.result.reward.resolvedValue ?? 0))
  : '0')

function requestClose(): void {
  if (!canDismiss.value) return
  emit('close')
}

useTelegramBackButton(computed(() => isOpen.value && canDismiss.value), requestClose)

const title = computed(() => {
  if (stage.value === 'multiplying') return t('activity.dice.multiplyingTitle')
  if (isCheckInAnimating.value || (props.checkingIn && !props.result)) return t('activity.dice.rollingTitle')
  return props.result ? t('activity.result.' + props.result.outcome + '.title') : ''
})

const description = computed(() => {
  if (stage.value === 'multiplying') {
    const count = props.result?.boostCount ?? 3
    const multiplier = count % 2 === 0 ? String(count / 2) : `${Math.floor(count / 2)}.5`
    return t('activity.dice.multiplyingHint', { multiplier })
  }
  if (isCheckInAnimating.value || (props.checkingIn && !props.result)) {
    return t(stage.value === 'landing' ? 'activity.dice.landingHint' : 'activity.dice.rollingHint')
  }
  const result = props.result
  if (!result) return ''
  if (result.kind === 'check_in') {
    const state = result.reward.kind === 'none' ? 'checkInRecorded' : 'checkInRewarded'
    return t('activity.resultDescription.' + state)
  }
  if (result.kind === 'bet') return t('activity.resultDescription.bet' + (result.outcome === 'win' ? 'Win' : 'Loss'))
  return t('activity.resultDescription.drawComplete')
})

const modalUi = computed(() => {
  const base: Record<string, string> = {
    header: ['tg-overlay-header--centered', 'min-h-0', 'py-3', 'sm:py-3'].join(' '),
    wrapper: 'tg-overlay-copy--centered',
  }
  if (props.result?.kind === 'check_in' || props.checkingIn || isCheckInAnimating.value) {
    base.body = ['p-3', 'sm:p-4'].join(' ')
    base.footer = ['p-3', 'sm:p-4'].join(' ')
  }
  return base
})
</script>

<template>
  <UModal
    :open="isOpen"
    :title="title"
    :description="description"
    :dismissible="canDismiss"
    :close="false"
    :ui="modalUi"
    @update:open="!$event && requestClose()"
  >
    <template #body>
      <CheckInMultiplierStage
        v-if="stage === 'multiplying' && result?.baseRewardTxbMinor && result.boostCount"
        :face="diceFace"
        :base-minor="result.baseRewardTxbMinor"
        :final-minor="finalRewardMinor"
        :boost-count="result.boostCount"
        :reduced-motion="reducedMotion"
      />
      <div v-else-if="isCheckInAnimating || (checkingIn && !result)" class="dice-stage" role="status" aria-live="polite">
        <CheckInDice
          :phase="stage === 'landing' ? 'landing' : 'rolling'"
          :face="diceFace"
          :reduced-motion="reducedMotion"
          :label="t('activity.dice.ariaRolling')"
        />
        <p class="dice-stage__label">
          {{ t(stage === 'landing' ? 'activity.dice.landingHint' : 'activity.dice.rollingHint') }}
        </p>
      </div>
      <ActivityResultContent
        v-else-if="result"
        :result="result"
        :dice-face="result.kind === 'check_in' ? diceFace : undefined"
      />
    </template>
    <template v-if="canDismiss" #footer="{ close }">
      <UButton block :label="$t('common.close')" data-haptic="dismiss" @click="close" />
    </template>
  </UModal>
</template>

<style scoped>
.dice-stage { display: grid; justify-items: center; gap: 0.75rem; padding: 0.9rem 0.5rem 0.6rem; text-align: center; }
.dice-stage__label { margin: 0; color: var(--text-muted); font-size: 0.85rem; }
</style>
