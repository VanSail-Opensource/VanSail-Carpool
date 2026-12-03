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
      <h2 id="control-tokens">{{ t('knowledge.tokens') }}</h2>
      <UButton
        type="button" color="neutral" variant="ghost" icon="i-ph-arrow-clockwise" :label="t('common.refresh')"
        :aria-label="t('knowledge.refreshTokens')" :loading="loading" :disabled="loading || !!revoking" @click="load"
      />
    </div>
    <p>{{ t('knowledge.tokensHint') }}</p>
    <p v-if="error" class="control-error" role="alert">{{ error }}</p>
    <p v-if="loading && !items" role="status">{{ t('common.loading') }}</p>
    <p v-else-if="items && !items.length && !error" class="token-empty">{{ t('knowledge.empty') }}</p>
    <ul v-if="items?.length" class="token-list" :aria-busy="loading">
      <li v-for="token in items" :key="token.id">
        <div class="token-heading">
          <strong>{{ token.name }}</strong>
          <UButton
            type="button" color="error" variant="ghost" :label="t('common.revoke')" :aria-label="t('knowledge.revokeNamed', { name: token.name })"
            :loading="revoking === token.id" :disabled="!!revoking" @click="revoke(token)"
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
.token-heading { display: flex; align-items: center; justify-content: space-between; gap: .75rem; }
.token-heading strong { min-width: 0; overflow-wrap: anywhere; }
.token-list { list-style: none; display: grid; gap: .65rem; padding: 0; margin: 0; }
.token-list li, .token-empty { padding: .75rem .9rem; border-radius: var(--radius-control); background: var(--surface-raised); }
.token-meta { display: flex; flex-wrap: wrap; gap: .6rem 1.25rem; margin: .4rem 0; }
.token-meta > div { min-width: 0; }
.token-meta dt { color: var(--text-muted); font-size: .75rem; }
.token-meta dd { margin: .15rem 0 0; color: var(--text); font-size: .85rem; overflow-wrap: anywhere; }
</style>
