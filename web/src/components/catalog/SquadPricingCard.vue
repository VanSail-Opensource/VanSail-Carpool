<script setup lang="ts">
import { computed } from 'vue'
import DedicatedIpTag from '@/components/common/DedicatedIpTag.vue'
import type { SquadProduct } from '@/api/types'
import SquadProfileFacts from '@/components/squad-profile/SquadProfileFacts.vue'
import SquadProfileSummary from '@/components/squad-profile/SquadProfileSummary.vue'
import { profileTypeMeta } from '@/components/squad-profile/profile'
import { selectionHaptic } from '@/utils/telegram'
import SquadFeatures from './SquadFeatures.vue'

const props = defineProps<{
  informational?: boolean
  squad: SquadProduct
  selected: boolean
  included: boolean
}>()

const emit = defineEmits<{
  toggle: [id: string]
}>()
const isFull = computed(() => !props.included && props.squad.stockRemaining === 0 && !props.squad.stockHeldByCurrentUser)
const remainingPercentage = computed(() => {
  if (props.squad.stockLimit === null || props.squad.stockLimit === undefined) return null
  if (props.squad.stockLimit <= 0) return 0
  const count = Math.max(0, Math.min(props.squad.stockLimit, props.squad.stockRemaining ?? props.squad.stockLimit))
  return count * 100 / props.squad.stockLimit
})
const remainingBadge = computed(() => {
  const percentage = remainingPercentage.value
  const unlimited = percentage === null
  const scarce = percentage !== null && percentage <= 20
  const abundant = percentage !== null && percentage >= 80
  return {
    color: unlimited || abundant ? 'neutral' : scarce ? 'warning' : 'info',
    icon: unlimited ? 'i-ph-infinity' : abundant ? 'i-ph-user-plus' : scarce ? 'i-ph-users' : 'i-ph-user',
    label: percentage === null ? '∞' : `${Math.round(percentage)}%`,
  } as const
})

function toggle(): void {
  if (props.included || isFull.value) return
  selectionHaptic()
  emit('toggle', props.squad.id)
}
</script>

<template>
  <article
    class="squad-pricing-card"
    :class="[
      `squad-pricing-card--${squad.profile?.type ?? 'unconfigured'}`,
      {
        'squad-pricing-card--selected': selected,
        'squad-pricing-card--included': included,
        'squad-pricing-card--nonselectable': informational || included || isFull,
        'squad-pricing-card--informational': informational,
      },
    ]"
    :aria-label="squad.name"
  >
    <UButton
      v-if="!informational && !included && !isFull"
      type="button"
      color="neutral"
      variant="ghost"
      class="squad-card__select"
      :aria-label="$t('catalog.selectSquadNamed', { name: squad.name })"
      :aria-pressed="selected"
      @click="toggle"
    />
    <div class="squad-card__header" :class="{ 'squad-card__header--informational': informational }">
      <SquadProfileSummary
        :name="squad.name"
        :profile="squad.profile"
        compact
        presentation="member"
        :show-facts="false"
      >
        <template #namePrefix>
          <span class="squad-card__emblem" aria-hidden="true">
            <UIcon class="squad-card__type-icon" :name="squad.profile ? profileTypeMeta(squad.profile.type).icon : 'i-ph-stack'" />
          </span>
        </template>
        <template v-if="!informational || $slots.status || squad.dedicatedIp" #nameTags>
          <slot name="status" />
          <DedicatedIpTag v-if="squad.dedicatedIp" compact />
          <UIcon v-if="!informational && !squad.visible" name="i-ph-lock-key" :aria-label="$t('catalog.hidden')" />
          <UBadge v-if="!informational && squad.activationRequired" size="sm" class="shrink-0 rounded-full" color="warning" variant="soft" icon="i-ph-lock-key" :aria-label="$t('catalog.activationRequired')" />
          <UBadge v-if="!informational && isFull" size="sm" class="shrink-0 rounded-full" color="error" variant="soft" icon="i-ph-user-minus" :aria-label="$t('catalog.full')" />
          <UBadge v-else-if="!informational && !included" size="sm" class="shrink-0 rounded-full" :color="remainingBadge.color" variant="soft" :icon="remainingBadge.icon" :label="remainingBadge.label" :aria-label="`${$t('catalog.remaining')} ${remainingBadge.label}`" />
        </template>
      </SquadProfileSummary>
      <div v-if="!included && $slots.price" class="squad-card__price">
        <slot name="price" />
      </div>
    </div>

    <SquadProfileFacts :profile="squad.profile" presentation="member" />
    <SquadFeatures v-if="informational || squad.visible" :features="squad.features ?? []" />
    <div v-if="$slots.default" class="squad-card__activity"><slot /></div>
    <div v-if="!informational" class="squad-card__footer" aria-hidden="true">
      <span>{{ included ? $t('catalog.includedSquads') : isFull ? $t('catalog.full') : selected ? $t('catalog.selectedBadge') : $t('catalog.selectSquad') }}</span>
      <span class="squad-card__footer-icon">
        <Transition name="squad-select-swap" mode="out-in">
          <UIcon v-if="included || selected" key="selected" name="i-ph-check-circle-fill" />
          <UIcon v-else-if="isFull" key="full" name="i-ph-lock-key" />
          <UIcon v-else key="idle" name="i-ph-plus-circle" />
        </Transition>
      </span>
    </div>
  </article>
</template>

<style scoped>
.squad-pricing-card {
  --squad-profile-tone: var(--tone-broadband, var(--accent));
  --squad-profile-tone-soft: color-mix(in srgb, var(--squad-profile-tone) 12%, var(--surface));
  --squad-profile-tone-line: color-mix(in srgb, var(--squad-profile-tone) 32%, var(--line));
  position: relative;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  padding: 0.9rem;
  border: 1px solid var(--line);
  border-radius: var(--radius-panel);
  background: radial-gradient(85% 65% at 0% 0%, color-mix(in srgb, var(--squad-profile-tone) 7%, transparent), transparent 65%), var(--surface-raised);
  cursor: pointer;
  transition: transform 180ms cubic-bezier(.2, 0, 0, 1), background-color 180ms ease-out, border-color 180ms ease-out;
}
.squad-pricing-card:has(.squad-card__select):active { transform: scale(.985); }
.squad-pricing-card:focus-within { border-color: var(--squad-profile-tone); }
.squad-card__select { position: absolute; z-index: 1; inset: 0; width: 100%; min-height: 44px; padding: 0; border: 0; border-radius: inherit; background: transparent; cursor: pointer; -webkit-tap-highlight-color: transparent; }
.squad-card__select:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.squad-pricing-card--nonselectable { cursor: default; }
.squad-pricing-card--broadband { --squad-profile-tone: var(--tone-broadband, var(--accent)); }
.squad-pricing-card--china_optimized { --squad-profile-tone: var(--tone-china, var(--warning)); }
.squad-pricing-card--international_network { --squad-profile-tone: var(--tone-international, var(--accent-strong)); }
.squad-pricing-card--selected {
  border-color: var(--squad-profile-tone, var(--accent));
  background: radial-gradient(85% 65% at 0% 0%, color-mix(in srgb, var(--squad-profile-tone) 16%, transparent), transparent 68%), color-mix(in srgb, var(--squad-profile-tone) 6%, var(--surface-raised));
}
.squad-pricing-card--included { opacity: 0.78; }
.squad-card__header { min-width: 0; display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: 0.7rem; align-items: start; }
.squad-card__header :deep(.squad-profile-summary--member .squad-profile-summary__name-row--with-tags) { flex-wrap: wrap; }
.squad-card__header :deep(.squad-profile-summary--member .squad-profile-summary__name-row--with-tags .squad-profile-summary__name-copy strong) { overflow: visible; overflow-wrap: anywhere; white-space: normal; }
.squad-card__header :deep(.squad-profile-summary__heading-copy strong) { font-size: .96rem; font-weight: 650; }
.squad-card__emblem {
  display: grid;
  place-items: center;
  width: 2rem;
  height: 2rem;
  flex: none;
  border-radius: var(--radius-chip, 8px);
  border: 1px solid var(--squad-profile-tone-line);
  background: var(--squad-profile-tone-soft);
}
.squad-card__type-icon { flex: none; color: var(--squad-profile-tone); font-size: 1.05rem; }
.squad-card__price { min-width: 0; padding-top: 0.05rem; text-align: end; }
.squad-card__header--informational { align-items: start; }
.squad-card__header--informational :deep(.squad-profile-summary__name-row) { flex-wrap: wrap; align-items: center; gap: .3rem .4rem; }
.squad-card__header--informational :deep(.squad-profile-summary__name-copy) { flex: 0 1 auto; }
.squad-card__header--informational :deep(.squad-profile-summary__name-row .squad-profile-summary__name-copy strong) { overflow-wrap: anywhere; white-space: normal; }
.squad-card__header--informational .squad-card__price { max-width: 12.5rem; padding-top: .05rem; color: var(--text-strong); }
.squad-card__activity { margin-top: auto; padding-top: .6rem; border-top: 1px solid color-mix(in srgb, var(--line) 80%, transparent); }
.squad-pricing-card--informational { align-self: stretch; gap: .7rem; padding: .95rem; }
.squad-card__price > strong { display: block; white-space: nowrap; font-family: var(--font-mono); font-size: 1.18rem; font-variant-numeric: tabular-nums; }
.squad-card__footer { display: flex; align-items: center; justify-content: space-between; gap: .5rem; margin-top: auto; padding-top: .55rem; border-top: 1px solid color-mix(in srgb, var(--line) 80%, transparent); color: var(--squad-profile-tone, var(--text-muted)); font-size: .78rem; font-weight: 600; }
.squad-card__footer-icon { display: inline-grid; place-items: center; width: 1.1rem; height: 1.1rem; font-size: 1.05rem; }
.squad-select-swap-enter-active, .squad-select-swap-leave-active { transition: transform 260ms cubic-bezier(.2, 0, 0, 1), opacity 200ms ease-out, filter 240ms ease-out; }
.squad-select-swap-enter-from, .squad-select-swap-leave-to { opacity: 0; transform: scale(.25); filter: blur(4px); }
@media (min-width: 900px) {
  .squad-pricing-card--informational { padding: 1.05rem; }
  .squad-card__header :deep(.squad-profile-summary__heading-copy strong) { font-size: 1rem; }
  .squad-card__header { gap: .8rem; }
}
@media (hover: hover) and (pointer: fine) {
  .squad-pricing-card:hover { border-color: var(--squad-profile-tone-line); }
}
@media (prefers-reduced-motion: reduce) {
  .squad-pricing-card, .squad-select-swap-enter-active, .squad-select-swap-leave-active { transition: none; }
  .squad-pricing-card:has(.squad-card__select):active { transform: none; }
  .squad-select-swap-enter-from, .squad-select-swap-leave-to { transform: none; filter: none; }
}
</style>
