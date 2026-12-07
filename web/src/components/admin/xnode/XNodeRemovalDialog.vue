<script setup lang="ts">
import { computed } from 'vue'
import { xnodeApi, type XNode } from '@/api/xnode'
import { useDurableCommand } from '@/composables/useDurableCommand'
import OperationStatusNotice from '@/components/common/OperationStatusNotice.vue'
import { useI18n } from '@/i18n'

const props = defineProps<{ node: XNode | null }>()
const emit = defineEmits<{ close: []; removed: [] }>()
const { t } = useI18n()
const command = useDurableCommand({ errorKey: 'xnode.saveFailed', onTerminal: receipt => { if (receipt.status === 'succeeded') emit('removed') } })
const { receipt, error, checking, busy, blocksMutations, refresh } = command
const message = computed(() => receipt.value?.errorCode ? t(`nodeRemoval.blockers.${receipt.value.errorCode}`) : receipt.value?.status === 'succeeded' ? t('nodeRemoval.done') : null)
const hasBody = computed(() => Boolean(receipt.value || error.value || checking.value || message.value))

async function remove() {
  if (!props.node) return
  await command.execute(props.node.id, props.node.id, key => xnodeApi.removeNode(props.node!.id, key))
}

function close() { if (!busy.value) { command.reset(); emit('close') } }
</script>

<template>
  <UModal :open="!!node" :description="t('nodeRemoval.description')" :dismissible="!busy" @update:open="!$event && close()">
    <template #title>
      <span class="dialog-title">
        <span class="dialog-badge" aria-hidden="true"><UIcon name="i-ph-warning-fill" class="dialog-icon" /></span>
        <span>{{ t('nodeRemoval.title', { name: node?.name ?? '' }) }}</span>
      </span>
    </template>
    <template v-if="hasBody" #body>
      <OperationStatusNotice :receipt="receipt" :error="error" :checking="checking" :message="message" @refresh="refresh" />
    </template>
    <template #footer>
      <UButton color="neutral" variant="outline" :disabled="busy" :label="t('common.close')" @click="close" />
      <UButton v-if="receipt?.status !== 'succeeded'" color="error" :loading="busy" :disabled="blocksMutations" :label="t('nodeRemoval.remove')" @click="remove" />
    </template>
  </UModal>
</template>

<style scoped>
.dialog-title { display: inline-flex; align-items: center; gap: 0.65rem; }
.dialog-badge { display: inline-grid; place-items: center; width: 2.1rem; height: 2.1rem; flex: none; border-radius: 9999px; background: var(--danger-soft); color: var(--danger); }
.dialog-icon { width: 1.15rem; height: 1.15rem; font-size: 1.15rem; }
</style>
