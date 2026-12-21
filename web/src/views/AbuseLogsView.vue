<script setup lang="ts">
import { computed, onMounted, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { advancedApi, type MemberAbuseLogsView } from '@/api/advanced'
import AdvancedFeatureHero from '@/components/advanced/AdvancedFeatureHero.vue'
import ShieldHeroScene from '@/components/advanced/ShieldHeroScene.vue'
import { abuseTierMeta } from '@/components/dashboard/liveMetricItems'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const goToBreakdown = (): void => { void router.push('/advanced/abuse-score').catch(() => undefined) }
const view = shallowRef<MemberAbuseLogsView | null>(null)
const loading = shallowRef(true)
const error = shallowRef<string | null>(null)

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    view.value = await advancedApi.abuseLogs()
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

const hero = computed(() => abuseTierMeta(
  view.value?.available ? view.value.maxScore : null,
  view.value?.maxTier,
  view.value?.nodeName,
))
const count = computed(() => view.value?.logs.length ?? 0)
onMounted(() => void load())
</script>

<template>
  <div class="page abuse-logs-page">
    <AdvancedFeatureHero :tone="hero.tone === 'amber' ? 'amber' : hero.tone === 'orange' ? 'orange' : hero.tone === 'red' ? 'red' : hero.tone === 'darkred' ? 'darkred' : 'success'">
      <template #badge>
        <div class="flex items-center gap-2 flex-wrap">
          <UBadge variant="subtle" color="neutral">{{ t('advanced.abuseLogs.rollingBadge') }}</UBadge>
          <UBadge variant="subtle">{{ t(hero.labelKey) }}</UBadge>
        </div>
      </template>
      <template #title><h1>{{ t('advanced.abuseLogs.title') }}</h1></template>
      <template #subtitle><p class="text-sm">{{ t('advanced.abuseLogs.capacity', { count }) }}</p></template>
      <template #actions>
        <div class="flex items-center gap-3 flex-wrap">
          <UButton variant="soft" color="neutral" size="xs" icon="i-ph-arrow-clockwise" :loading="loading" :label="t('common.refresh')" @click="load" />
          <UButton type="button" color="neutral" variant="link" size="xs" class="abuse-hero__link" :ui="{ base: 'p-0 h-auto text-xs font-semibold hover:underline' }" data-haptic="navigate" @click="goToBreakdown">{{ t('advanced.abuseScore.howCalculated') }} →</UButton>
        </div>
      </template>
      <template #visual><ShieldHeroScene scene="abuse" :score="view?.available ? view.maxScore : null" /></template>
    </AdvancedFeatureHero>

    <LoadingPlaceholder v-if="loading && !view" variant="form" :rows="4" />
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />

    <template v-if="view">
      <div class="abuse-hero__bar" aria-hidden="true">
        <span :style="{ transform: `scaleX(${Math.min(1, count / 10)})` }" />
      </div>

      <div v-if="!view.logs.length" class="abuse-empty">
        <UIcon name="i-ph-shield-check" class="size-8 text-emerald-400" aria-hidden="true" />
        <p>{{ t('advanced.abuseLogs.empty') }}</p>
      </div>

      <ol v-else class="abuse-timeline">
        <li v-for="entry in view.logs" :key="entry.id" class="abuse-item" :data-direction="entry.direction">
          <div class="abuse-item__head">
            <UBadge :color="entry.direction === 'escalate' ? 'error' : 'success'" variant="subtle" size="sm">
              {{ t(`advanced.abuseLogs.${entry.direction}`) }}
            </UBadge>
            <strong>{{ entry.nodeName }}</strong>
            <span class="abuse-item__score">{{ t('advanced.abuseLogs.score', { value: entry.score.toFixed(2) }) }}</span>
            <time :datetime="entry.occurredAt">{{ formatDateTime(entry.occurredAt) }}</time>
          </div>
          <p class="abuse-item__detail">
            {{ t('advanced.abuseLogs.tierTransition', { from: entry.fromTier, to: entry.toTier }) }} · {{ entry.actionSummary }}
          </p>
        </li>
      </ol>
    </template>
  </div>
</template>

<style scoped>
.abuse-logs-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: max(6.5rem, var(--mobile-nav-clearance, 5.5rem)); }
.abuse-hero { --tier-color: var(--success, #10b981); display: grid; gap: .6rem; padding: 1rem; border-radius: var(--radius-card, 12px); border: 1px solid color-mix(in srgb, var(--tier-color) 30%, var(--line)); background: color-mix(in srgb, var(--tier-color) 7%, var(--surface-raised)); }
.abuse-hero[data-tone='amber'] { --tier-color: #f59e0b; }
.abuse-hero[data-tone='orange'] { --tier-color: #f97316; }
.abuse-hero[data-tone='red'] { --tier-color: #ef4444; }
.abuse-hero[data-tone='darkred'] { --tier-color: #dc2626; }
.abuse-hero__score { font: 700 2rem/1 var(--font-mono); color: var(--tier-color); font-variant-numeric: tabular-nums; }
.abuse-hero__bar { height: .36rem; border-radius: 999px; background: var(--line); overflow: hidden; }
.abuse-hero__bar > span { display: block; width: 100%; height: 100%; transform-origin: left; background: linear-gradient(90deg, var(--accent), var(--success)); border-radius: inherit; transition: transform 420ms cubic-bezier(0.2, 0, 0, 1); }
.abuse-hero__link { color: var(--accent); text-decoration: none; font-weight: 600; }
.abuse-hero__link:hover { color: var(--accent); text-decoration: underline; }
.abuse-hero__link:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; border-radius: 4px; }
.abuse-empty { display: grid; place-items: center; gap: .5rem; padding: 2.5rem 1rem; text-align: center; color: var(--text-muted); border: 1px dashed var(--line); border-radius: 12px; }
.abuse-timeline { display: grid; gap: .65rem; list-style: none; padding: 0; margin: 0; }
.abuse-item { display: grid; gap: .35rem; padding: .85rem; border: 1px solid var(--line); border-radius: 12px; background: var(--surface-raised); }
.abuse-item__head { display: flex; align-items: center; flex-wrap: wrap; gap: .5rem; font-size: .82rem; }
.abuse-item__score { font-family: var(--font-mono); color: var(--text-muted); }
.abuse-item__head time { margin-inline-start: auto; color: var(--text-faint); font-size: .75rem; }
.abuse-item__detail { margin: 0; font-size: .82rem; color: var(--text-muted); overflow-wrap: anywhere; }
</style>
