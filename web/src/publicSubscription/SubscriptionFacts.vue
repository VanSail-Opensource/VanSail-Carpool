<script setup lang="ts">
import type { XNodeSubscription } from '@/api/xnodeMember'
import { useI18n } from '@/i18n'
import { formatBytes, formatDate } from '@/utils/format'

defineProps<{ metadata: XNodeSubscription }>()
const { t } = useI18n()
</script>

<template>
  <dl class="subscription-facts">
    <div><dt>{{ t('publicSubscription.account') }}</dt><dd>{{ metadata.username || t('common.notAvailable') }}</dd></div>
    <div>
      <dt>{{ t('publicSubscription.usage') }}</dt>
      <dd>{{ formatBytes(metadata.usedBytes) }} / {{ metadata.limitBytes === '0' ? t('publicSubscription.unlimited') : formatBytes(metadata.limitBytes) }}</dd>
    </div>
    <div><dt>{{ t('publicSubscription.expiry') }}</dt><dd>{{ formatDate(metadata.expiresAt ?? undefined) }}</dd></div>
  </dl>
</template>

<style scoped>
.subscription-facts { display: grid; margin: 0; border-block: 1px solid var(--line); }
.subscription-facts div { display: grid; grid-template-columns: minmax(6rem, 1fr) minmax(0, 1.5fr); align-items: baseline; gap: 1rem; padding-block: .75rem; }
.subscription-facts div + div { border-top: 1px solid var(--line); }
dt { color: var(--text-muted); font-size: .85rem; }
dd { margin: 0; text-align: end; color: var(--text); font-size: 1rem; font-weight: 600; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
@media (min-width: 640px) {
  .subscription-facts { grid-template-columns: repeat(3, minmax(0, 1fr)); }
  .subscription-facts div { display: block; padding-block: 1.2rem; }
  .subscription-facts div + div { border: 0; padding-inline-start: 1rem; }
  dd { text-align: start; margin-top: .3rem; }
}
</style>
