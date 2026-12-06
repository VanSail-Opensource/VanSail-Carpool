<script setup lang="ts">
import { computed } from 'vue'

import type { AdminUserDetail } from '@/api/adminOperations'
import StatusBadge from '@/components/common/StatusBadge.vue'
import { useI18n } from '@/i18n'
import { formatDateTime, formatMoney } from '@/utils/format'
import { adminUserName } from './adminUserFormat'

const props = defineProps<{ detail: AdminUserDetail }>()
const { t } = useI18n()

const synchronizationTone = computed(() => props.detail.synchronization.status === 'synchronized'
  ? 'success' : props.detail.synchronization.status === 'failed' ? 'danger' : 'warning')
const synchronizationLabel = computed(() => `adminUserProfile.sync.${props.detail.synchronization.status}`)
</script>

<template>
  <section class="profile-overview">
    <header class="profile-identity">
      <UAvatar :text="adminUserName(detail).slice(0, 2).toUpperCase()" size="lg" />
      <div>
        <h2>{{ adminUserName(detail) }}</h2>
        <p v-if="detail.user.telegramUsername && adminUserName(detail) !== '@' + detail.user.telegramUsername">@{{ detail.user.telegramUsername }}</p>
      </div>
      <StatusBadge :tone="synchronizationTone" :label="t(synchronizationLabel)" />
    </header>
    <dl class="profile-summary">
      <div>
        <dt>{{ t('adminUserProfile.balance') }}</dt>
        <dd><strong>{{ formatMoney(detail.balance) }}</strong><slot name="balance-action" /></dd>
      </div>
      <div>
        <dt>{{ t('memberDirectory.fixedPlan') }}</dt>
        <dd v-if="detail.activeCombo"><strong>{{ detail.activeCombo.comboName }}</strong><p>{{ t('adminUserProfile.validity', { from: formatDateTime(detail.activeCombo.validFrom), to: formatDateTime(detail.activeCombo.validUntil) }) }}</p></dd>
        <dd v-else>{{ t('adminUserProfile.noActiveCombo') }}</dd>
      </div>
    </dl>
    <dl class="profile-identifiers">
      <div><dt>{{ t('memberDirectory.accountId') }}</dt><dd><code>{{ detail.user.id }}</code></dd></div>
      <div><dt>{{ t('adminUserProfile.telegramId') }}</dt><dd><code>{{ detail.user.telegramId }}</code></dd></div>
      <div><dt>{{ t('adminUserProfile.joined') }}</dt><dd><time :datetime="detail.user.createdAt">{{ formatDateTime(detail.user.createdAt) }}</time></dd></div>
      <div><dt>{{ t('adminUserProfile.accountUpdated') }}</dt><dd><time :datetime="detail.user.updatedAt">{{ formatDateTime(detail.user.updatedAt) }}</time></dd></div>
    </dl>
    <UAlert v-if="detail.synchronization.lastError" color="warning" variant="soft" icon="i-ph-warning-circle" :description="detail.synchronization.lastError" />
  </section>
</template>
<style scoped>
.profile-overview { display: grid; gap: 1rem; padding-block: 1rem 1.5rem; }
.profile-identity { display: flex; flex-wrap: wrap; align-items: center; gap: .85rem; }
.profile-identity > div { flex: 1; min-width: 0; }
.profile-identity h2 { margin: 0; font-size: clamp(1.4rem, 2.5vw, 2rem); overflow-wrap: anywhere; }
.profile-overview p { margin: .15rem 0 0; color: var(--text-muted); font-size: .85rem; overflow-wrap: anywhere; }
.profile-overview dl, .profile-overview dd { margin: 0; }
.profile-overview dt { margin-bottom: .3rem; font-size: .8rem; color: var(--text-muted); }
.profile-summary { display: grid; gap: 1rem; padding: 1.15rem; background: var(--canvas-soft); border-radius: .55rem; }
.profile-summary dd { display: flex; flex-wrap: wrap; align-items: center; gap: .35rem 1rem; }
.profile-summary strong { font-size: 1.1rem; overflow-wrap: anywhere; }
.profile-summary dd p { flex-basis: 100%; }
.profile-identifiers { display: grid; gap: .9rem; grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr)); }
.profile-identifiers dd { overflow-wrap: anywhere; }
.profile-identifiers code { user-select: all; }
@media (min-width: 750px) {
  .profile-summary { grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); }
  .profile-summary > div + div { padding-inline-start: 1rem; border-inline-start: 1px solid var(--line); }
}
</style>
