<script setup lang="ts">
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from '@/i18n'
import { abuseTierMeta } from './liveMetricItems'

const props = defineProps<{
  score: number | null | undefined
  tier: number | undefined
  nodeName?: string
  available?: boolean
}>()

const { t } = useI18n()
const router = useRouter()
const meta = computed(() => abuseTierMeta(props.available ? props.score : null, props.tier, props.nodeName))
const goTo = (to: string): void => { void router.push(to).catch(() => undefined) }
</script>

<template>
  <section class="abuse-tile" :data-tone="meta.tone" :aria-label="t('advanced.abuseScore.title')">
    <div class="abuse-tile__header">
      <div class="abuse-tile__identity">
        <span class="abuse-tile__label">
          <UIcon name="i-ph-shield-check" aria-hidden="true" />
          {{ t('advanced.abuseScore.title') }}
        </span>
        <div class="abuse-tile__reading">
          <strong class="abuse-tile__score">{{ meta.scoreText }}</strong>
          <UBadge variant="subtle" size="sm" class="abuse-tile__badge">{{ t(meta.labelKey) }}</UBadge>
        </div>
      </div>
      <div class="abuse-tile__actions">
        <UButton
          type="button"
          size="xs"
          color="neutral"
          variant="soft"
          icon="i-ph-list-bullets"
          data-haptic="navigate"
          :label="t('advanced.abuseScore.viewLogs')"
          @click="goTo('/abuse-logs')"
        />
      </div>
    </div>

    <div
      class="abuse-tile__meter"
      role="progressbar"
      :aria-label="t('advanced.abuseScore.title')"
      :aria-valuenow="meta.score ?? undefined"
      aria-valuemin="0"
      aria-valuemax="1"
    >
      <span :style="{ transform: `scaleX(${meta.ratio})` }" />
    </div>

    <div class="abuse-tile__footer">
      <span v-if="meta.nodeName" class="abuse-tile__source">
        {{ t('advanced.abuseScore.sourceNode', { node: meta.nodeName }) }}
      </span>
      <span v-else class="abuse-tile__source">
        {{ t('advanced.abuseScore.unavailable') }}
      </span>
      <UButton
        type="button"
        color="neutral"
        variant="link"
        size="xs"
        class="abuse-tile__link"
        :ui="{ base: 'p-0 h-auto font-semibold text-xs hover:underline' }"
        data-haptic="navigate"
        @click="goTo('/advanced/abuse-score')"
      >
        {{ t('advanced.abuseScore.howCalculated') }} →
      </UButton>
    </div>
  </section>
</template>

<style scoped>
.abuse-tile {
  --tier-color: var(--success, #10b981);
  display: grid;
  gap: .55rem;
  min-width: 0;
  padding: .85rem .95rem;
  border-radius: var(--radius-card, 12px);
  border: 1px solid color-mix(in srgb, var(--tier-color) 28%, var(--line));
  background: color-mix(in srgb, var(--tier-color) 8%, var(--surface-raised));
}
.abuse-tile[data-tone='amber'] { --tier-color: #f59e0b; }
.abuse-tile[data-tone='orange'] { --tier-color: #f97316; }
.abuse-tile[data-tone='red'] { --tier-color: #ef4444; }
.abuse-tile[data-tone='darkred'] { --tier-color: #dc2626; }
.abuse-tile__header { display: flex; align-items: start; justify-content: space-between; gap: .75rem; min-width: 0; }
.abuse-tile__identity { display: grid; gap: .25rem; min-width: 0; }
.abuse-tile__label { display: inline-flex; align-items: center; gap: .32rem; color: var(--text-muted); font-size: .72rem; font-weight: 600; }
.abuse-tile__label :deep(.iconify) { color: var(--tier-color); font-size: .92rem; }
.abuse-tile__reading { display: flex; align-items: center; flex-wrap: wrap; gap: .5rem; }
.abuse-tile__score { font: 700 1.45rem/1 var(--font-mono); color: var(--tier-color); font-variant-numeric: tabular-nums; }
.abuse-tile__badge { color: var(--tier-color); }
.abuse-tile__meter { height: .36rem; border-radius: 999px; background: color-mix(in srgb, var(--tier-color) 16%, var(--line)); overflow: hidden; }
.abuse-tile__meter > span { display: block; width: 100%; height: 100%; transform-origin: left; border-radius: inherit; background: var(--tier-color); transition: transform 320ms var(--ease-out); }
.abuse-tile__footer { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: .45rem; font-size: .72rem; }
.abuse-tile__source { color: var(--text-faint); overflow-wrap: anywhere; }
.abuse-tile__link { color: var(--tier-color); font-weight: 600; text-decoration: none; white-space: nowrap; }
.abuse-tile__link:hover { color: var(--tier-color); text-decoration: underline; }
.abuse-tile__link:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 4px; }
@media (prefers-reduced-motion: reduce) { .abuse-tile__meter > span { transition: none; } }
</style>
