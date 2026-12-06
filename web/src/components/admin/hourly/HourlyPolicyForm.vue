<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import * as z from 'zod'
import type { HourlyPolicy, HourlyPolicySnapshot } from '@/api/hourly'
import { useI18n } from '@/i18n'

const props = defineProps<{ snapshot: HourlyPolicySnapshot; busy: boolean; disabled?: boolean }>()
const emit = defineEmits<{ save: [policy: HourlyPolicy] }>()
const { t } = useI18n()
const blocked = computed(() => props.busy || props.disabled)
const state = reactive({ salesEnabled: false, activationHours: '' })
watch(() => props.snapshot, value => Object.assign(state, {
  salesEnabled: value.policy.salesEnabled,
  activationHours: String(value.policy.activationHours),
}), { immediate: true })
const schema = computed(() => {
  const integer = (max: bigint, minimum = 0n) => z.string().refine(value => /^\d+$/.test(value) && BigInt(value) >= minimum && BigInt(value) <= max, t('hourly.admin.invalidInteger'))
  return z.object({
    salesEnabled: z.boolean(),
    activationHours: integer(2562047n, 1n),
  })
})
function save(): void {
  if (blocked.value) return
  emit('save', {
    salesEnabled: state.salesEnabled,
    activationHours: Number(state.activationHours),
  })
}
</script>

<template>
  <UForm :schema="schema" :state="state" class="hourly-policy-form" @submit="save">
    <div class="hourly-policy-form__wide"><USwitch v-model="state.salesEnabled" :disabled="blocked" :label="t('hourly.admin.salesEnabled')" :description="t('hourly.admin.salesHint')" /></div>
    <UFormField name="activationHours" :label="t('hourly.admin.activationHours')" :description="t('hourly.admin.activationHint')" required><UInput v-model="state.activationHours" inputmode="numeric" :disabled="blocked" class="w-full" /></UFormField>
    <div class="hourly-policy-form__wide"><UButton type="submit" :loading="busy" :disabled="blocked" :label="t('hourly.admin.savePolicy')" /></div>
  </UForm>
</template>

<style scoped>
.hourly-policy-form { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1.25rem; max-width: 38rem; }
.hourly-policy-form__wide { grid-column: 1 / -1; }
</style>
