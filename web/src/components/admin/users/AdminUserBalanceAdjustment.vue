<script setup lang="ts">
import { computed, onScopeDispose, reactive, shallowRef, watch } from 'vue'
import { api } from '@/api/client'
import TxbAmountField from '@/components/common/TxbAmountField.vue'
import InlineNotice from '@/components/common/InlineNotice.vue'
import { useI18n, localizedError } from '@/i18n'
import { moneyFromTxbInput } from '@/utils/format'
import { createUuid } from '@/utils/browserCompatibility'
const props = defineProps<{ userId: string; memberName?: string; balance?: string }>()
const emit = defineEmits<{ changed: [] }>()
const { t } = useI18n()
const open = shallowRef(false)
const busy = shallowRef(false)
const error = shallowRef<string | null>(null)
const form = reactive({ amountTxb: '', reason: '' })
const valid = computed(() => { const amount = moneyFromTxbInput(form.amountTxb); return amount !== '' && BigInt(amount) > 0n && form.reason.trim().length >= 4 })
const attempts = new Map<string, string>()
let generation = 0
onScopeDispose(() => { generation++; attempts.clear() })
watch(() => props.userId, () => { generation++; open.value = false; error.value = null; form.amountTxb = ''; form.reason = '' })
async function adjust(sign: 1 | -1): Promise<void> {
  const amount = moneyFromTxbInput(form.amountTxb)
  if (!amount || !valid.value || busy.value) return
  const userId = props.userId
  const delta = sign === -1 ? `-${amount}` : amount
  const reason = form.reason.trim()
  const fingerprint = JSON.stringify([userId, delta, reason])
  const ticket = generation
  busy.value = true; error.value = null
  try {
    const key = attempts.get(fingerprint) ?? createUuid()
    attempts.set(fingerprint, key)
    await api.adjustBalance(userId, delta, reason, key)
    attempts.delete(fingerprint)
    if (ticket === generation) { open.value = false; form.amountTxb = ''; form.reason = ''; emit('changed') }
  } catch (caught) { if (ticket === generation) error.value = localizedError(caught, 'errors.adminAction') }
  finally { busy.value = false }
}
</script>
<template>
  <div><UButton :label="t('memberDirectory.adjustBalance')" :disabled="busy" icon="i-ph-coins" color="neutral" variant="outline" @click="open = true" /></div>
  <USlideover v-model:open="open" :title="t('memberDirectory.reviewBalance', { name: memberName || userId })" :description="t('adminUsers.adjustHint')" :dismissible="!busy" :close="!busy">
    <template #body>
      <div class="grid gap-4">
        <dl class="adjustment-context">
          <div><dt>{{ t('memberDirectory.accountId') }}</dt><dd><code>{{ userId }}</code></dd></div>
          <div v-if="balance"><dt>{{ t('adminUserProfile.balance') }}</dt><dd>{{ balance }}</dd></div>
        </dl>
        <InlineNotice v-if="error" tone="warning">{{ error }}</InlineNotice><TxbAmountField id="profile-balance-adjustment" v-model="form.amountTxb" :label="t('adminUsers.amount')" min-minor="1" :disabled="busy" required /><UFormField :label="t('adminReason.reason')" required><UInput v-model.trim="form.reason" :maxlength="300" :disabled="busy" /></UFormField><div class="row-actions"><UButton :label="t('adminUsers.add')" icon="i-ph-plus" :disabled="!valid || busy" :loading="busy" @click="adjust(1)" /><UButton :label="t('adminUsers.deduct')" icon="i-ph-minus" color="error" variant="outline" :disabled="!valid || busy" @click="adjust(-1)" /></div>
      </div>
    </template>
  </USlideover>
</template>
<style scoped>
.adjustment-context { display: grid; gap: .55rem; padding: .9rem; margin: 0; background: var(--canvas-soft); border-radius: .45rem; }
.adjustment-context div { display: flex; justify-content: space-between; gap: 1rem; }
.adjustment-context dt { color: var(--text-muted); }
.adjustment-context dd { margin: 0; overflow-wrap: anywhere; text-align: end; }
</style>
