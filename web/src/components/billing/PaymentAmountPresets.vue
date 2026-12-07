<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from '@/i18n'
import { displayInputFromTXBMinor, formatMemberMoney } from '@/utils/displayCurrency'
import { selectionHaptic } from '@/utils/telegram'

const props = defineProps<{
  amountMinor: string
  minimumMinor: string
  maximumMinor: string
  disabled?: boolean
}>()

const emit = defineEmits<{ select: [value: string] }>()
const { t } = useI18n()

const baseCandidates: readonly bigint[] = [500n, 1000n, 2000n, 5000n, 10000n, 20000n, 50000n]

function parseMinor(raw: string, fallback: bigint): bigint {
  return /^\d+$/.test(raw) ? BigInt(raw) : fallback
}

const presets = computed(() => {
  const min = parseMinor(props.minimumMinor, 100n)
  const max = parseMinor(props.maximumMinor, 10000000000n)
  const chosen = baseCandidates.filter((value) => value >= min && value <= max)
  if (!chosen.length && min <= max) chosen.push(min)
  return chosen.slice(0, 4).map((minor) => {
    const minorText = minor.toString()
    return {
      minor: minorText,
      label: formatMemberMoney({ currency: 'TXB', minor: minorText, display: '' }),
      inputValue: displayInputFromTXBMinor(minorText),
    }
  })
})

function pick(inputValue: string, minor: string): void {
  if (props.disabled || props.amountMinor === minor) return
  selectionHaptic()
  emit('select', inputValue)
}
</script>

<template>
  <div v-if="presets.length" class="amount-presets" role="group" :aria-label="t('cryptoPayment.presetsLabel')">
    <UButton
      v-for="item in presets"
      :key="item.minor"
      type="button"
      class="amount-preset"
      :class="{ 'amount-preset--active': amountMinor === item.minor }"
      color="neutral"
      variant="soft"
      size="sm"
      :disabled="disabled"
      :aria-pressed="amountMinor === item.minor"
      :label="item.label"
      @click="pick(item.inputValue, item.minor)"
    />
  </div>
</template>

<style scoped>
.amount-presets { display: grid; grid-template-columns: repeat(auto-fit, minmax(4.6rem, 1fr)); gap: 0.45rem; }
.amount-preset {
  min-height: 44px;
  justify-content: center;
  border: 1px solid var(--line);
  border-radius: var(--radius-control);
  background: var(--surface);
  color: var(--text-muted);
  font-family: var(--font-mono);
  font-size: 0.8rem;
  font-variant-numeric: tabular-nums;
  transition: border-color 160ms var(--ease-out), background-color 160ms var(--ease-out), color 160ms var(--ease-out), transform var(--press-duration, 150ms) var(--ease-out);
}
.amount-preset:active:not(:disabled) { transform: scale(var(--press-scale, 0.96)); }
.amount-preset--active {
  border-color: var(--accent-line);
  background: var(--accent-soft);
  color: var(--accent-strong);
}
</style>
