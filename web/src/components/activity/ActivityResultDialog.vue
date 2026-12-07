<script setup lang="ts">
import { computed, onScopeDispose, shallowRef, watch } from 'vue'

import type { ActivityResult } from '@/api/features'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useI18n } from '@/i18n'
import { haptic, notifyHaptic } from '@/utils/telegramHaptics'
import ActivityResultContent from './ActivityResultContent.vue'
import CheckInDice, { type DicePhase } from './CheckInDice.vue'
import { rewardToDiceFace, type DiceFace } from './checkInDice'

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

const dicePhase = shallowRef<DicePhase>(props.result?.kind === 'check_in' ? 'revealed' : 'idle')
const diceFace = shallowRef<DiceFace>(resolveFace(props.result))
let rollStartedAt = 0
let rollTimer: ReturnType<typeof globalThis.setTimeout> | undefined
let landTimer: ReturnType<typeof globalThis.setTimeout> | undefined

function clearTimers(): void {
  if (rollTimer !== undefined) { globalThis.clearTimeout(rollTimer); rollTimer = undefined }
  if (landTimer !== undefined) { globalThis.clearTimeout(landTimer); landTimer = undefined }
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
    dicePhase.value = 'landing'
    haptic('action')
    const landDuration = reducedMotion.value ? 120 : 620
    landTimer = globalThis.setTimeout(() => {
      landTimer = undefined
      dicePhase.value = 'revealed'
      notifyHaptic('success')
    }, landDuration)
  }, remainingRoll)
}

watch(() => props.checkingIn, (active, previous) => {
  if (active) {
    clearTimers()
    rollStartedAt = Date.now()
    dicePhase.value = 'rolling'
    return
  }
  if (previous && !props.result) {
    clearTimers()
    dicePhase.value = 'idle'
  }
})

watch(() => props.result, (next) => {
  if (!next) {
    if (!props.checkingIn) {
      clearTimers()
      dicePhase.value = 'idle'
    }
    return
  }
  if (next.kind === 'check_in') {
    diceFace.value = resolveFace(next)
    if (dicePhase.value === 'rolling') beginLanding(next)
    else dicePhase.value = 'revealed'
  } else {
    clearTimers()
    dicePhase.value = 'idle'
  }
})

onScopeDispose(clearTimers)

const isCheckInAnimating = computed(() => dicePhase.value === 'rolling' || dicePhase.value === 'landing')
const isOpen = computed(() => Boolean(props.result) || props.checkingIn || isCheckInAnimating.value)
const canDismiss = computed(() => !props.checkingIn && !isCheckInAnimating.value)

function requestClose(): void {
  if (!canDismiss.value) return
  emit('close')
}

useTelegramBackButton(computed(() => isOpen.value && canDismiss.value), requestClose)

const title = computed(() => {
  if (isCheckInAnimating.value || (props.checkingIn && !props.result)) return t('activity.dice.rollingTitle')
  return props.result ? t('activity.result.' + props.result.outcome + '.title') : ''
})

const description = computed(() => {
  if (isCheckInAnimating.value || (props.checkingIn && !props.result)) {
    return t(dicePhase.value === 'landing' ? 'activity.dice.landingHint' : 'activity.dice.rollingHint')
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
      <div v-if="isCheckInAnimating || (checkingIn && !result)" class="dice-stage" role="status" aria-live="polite">
        <CheckInDice
          :phase="dicePhase === 'idle' ? 'rolling' : dicePhase"
          :face="diceFace"
          :reduced-motion="reducedMotion"
          :label="t('activity.dice.ariaRolling')"
        />
        <p class="dice-stage__label">
          {{ t(dicePhase === 'landing' ? 'activity.dice.landingHint' : 'activity.dice.rollingHint') }}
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
