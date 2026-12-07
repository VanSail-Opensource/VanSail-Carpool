<script setup lang="ts">
import { useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'
import { useAssistantTokens } from './useAssistantTokens'

const { t } = useI18n()
const { items, loading, revoking, revokedName, error, load, revoke } = useAssistantTokens()
</script>

<template>
  <section class="assistant-tokens" aria-labelledby="control-tokens">
    <div class="token-heading">
      <h2 id="control-tokens"><span class="control-step" aria-hidden="true">3</span>{{ t('knowledge.tokens') }}</h2>
      <UButton
        type="button" color="neutral" variant="ghost" icon="i-ph-arrow-clockwise" :label="t('common.refresh')"
        :aria-label="t('knowledge.refreshTokens')" :loading="loading" :disabled="loading || !!revoking" data-haptic="refresh" @click="load"
      />
    </div>
    <p>{{ t('knowledge.tokensHint') }}</p>
    <p v-if="error" class="control-error" role="alert">{{ error }}</p>
    <div v-if="loading && !items" class="grid gap-2">
      <span class="sr-only" role="status">{{ t('common.loading') }}</span>
      <USkeleton class="h-20 w-full rounded-xl" />
    </div>
    <div v-else-if="items && !items.length && !error" class="token-empty">
      <span class="empty-icon" aria-hidden="true"><UIcon name="i-ph-robot-bold" /></span>
      <p>{{ t('knowledge.empty') }}</p>
    </div>
    <ul v-if="items?.length" class="token-list" :aria-busy="loading">
      <li v-for="token in items" :key="token.id">
        <div class="token-heading">
          <div class="token-name">
            <strong>{{ token.name }}</strong>
            <UBadge color="success" variant="soft" size="sm" :label="t('knowledge.active')" />
          </div>
          <UButton
            type="button" color="error" variant="ghost" :label="t('knowledge.revoke')" :aria-label="t('knowledge.revokeNamed', { name: token.name })"
            :loading="revoking === token.id" :disabled="!!revoking" data-haptic="destructive" @click="revoke(token)"
          />
        </div>
        <dl class="token-meta">
          <div><dt>{{ t('knowledge.id') }}</dt><dd><code>{{ token.id }}</code></dd></div>
          <div><dt>{{ t('knowledge.issued') }}</dt><dd><time :datetime="token.createdAt">{{ formatDateTime(token.createdAt) }}</time></dd></div>
          <div v-if="token.renewedAt"><dt>{{ t('knowledge.renewed') }}</dt><dd><time :datetime="token.renewedAt">{{ formatDateTime(token.renewedAt) }}</time></dd></div>
          <div><dt>{{ t('knowledge.expires') }}</dt><dd><time :datetime="token.expiresAt">{{ formatDateTime(token.expiresAt) }}</time></dd></div>
        </dl>
      </li>
    </ul>
    <p v-if="revokedName" class="control-message" role="status">{{ t('knowledge.revoked', { name: revokedName }) }}</p>
  </section>
</template>

<style scoped>
.token-heading { display: flex; align-items: center; justify-content: space-between; gap: .65rem; }
.token-name { display: flex; flex-wrap: wrap; align-items: center; gap: .45rem; min-width: 0; }
.token-name strong { min-width: 0; overflow-wrap: anywhere; }
.token-list { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 20rem), 1fr)); gap: .6rem; margin: 0; padding: 0; list-style: none; }
.token-list li { display: grid; gap: .35rem; padding: .72rem .85rem; border: 1px solid var(--line); border-radius: var(--radius-control); background: var(--surface-raised); }
.token-empty { display: flex; align-items: center; gap: .6rem; padding: .68rem .85rem; border: 1px dashed var(--line-strong); border-radius: var(--radius-control); }
.token-empty p { font-size: .82rem; }
.empty-icon { display: grid; flex: none; place-items: center; width: 1.8rem; height: 1.8rem; border-radius: .5rem; color: var(--text-faint); background: var(--canvas-soft); }
.token-meta { display: flex; flex-wrap: wrap; gap: .45rem 1.05rem; margin: .1rem 0 0; }
.token-meta > div { min-width: 0; }
.token-meta dt { color: var(--text-faint); font-size: .72rem; }
.token-meta dd { margin: .1rem 0 0; color: var(--text); font-size: .8rem; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
</style>
