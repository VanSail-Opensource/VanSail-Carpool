<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef, watch } from 'vue'
import { xnodeMemberApi, type XNodeUserMetrics } from '@/api/xnodeMember'
import { useI18n } from '@/i18n'
import { activityDeadline, memberActivity, type ActivityStatus } from './memberActivity'
import LimitCountdown from './LimitCountdown.vue'
import MemberLiveValues from './MemberLiveValues.vue'

const emit = defineEmits<{ activity: [value: ActivityStatus] }>()

const { t } = useI18n()
const observation = shallowRef<{ metrics: XNodeUserMetrics; deadline: number } | null>(null)
const loading = shallowRef(true)
const refreshing = shallowRef(false)
const error = shallowRef<string | null>(null)
const now = shallowRef(globalThis.performance.now())
let expiryTimer: ReturnType<typeof globalThis.setTimeout> | undefined
let pollTimer: ReturnType<typeof globalThis.setTimeout> | undefined
let controller: InstanceType<typeof globalThis.AbortController> | undefined
let eventSource: InstanceType<typeof globalThis.EventSource> | null = null
let disposed = false
let sseFailed = false

function applyMetrics(metrics: XNodeUserMetrics, startedAt: number): void {
  observation.value = { metrics, deadline: activityDeadline(metrics, startedAt) }
  error.value = null
  loading.value = false
  now.value = globalThis.performance.now()
}

async function fetchOnce(): Promise<void> {
  if (disposed || globalThis.document.hidden) return
  controller?.abort()
  controller = new globalThis.AbortController()
  refreshing.value = true
  const startedAt = globalThis.performance.now()
  try {
    const metrics = await xnodeMemberApi.metrics(controller.signal)
    if (!disposed) applyMetrics(metrics, startedAt)
  } catch (caught) {
    if (!disposed && !(caught instanceof globalThis.DOMException && caught.name === 'AbortError')) {
      error.value = t('xnode.loadFailed')
    }
  } finally {
    if (!disposed) {
      loading.value = false
      refreshing.value = false
    }
  }
}

function schedulePoll(): void {
  if (pollTimer) globalThis.clearTimeout(pollTimer)
  if (disposed || globalThis.document.hidden || eventSource) return
  pollTimer = globalThis.setTimeout(async () => {
    await fetchOnce()
    schedulePoll()
  }, 5000)
}

function closeStream(): void {
  if (eventSource) {
    eventSource.close()
    eventSource = null
  }
}

function connectStream(): void {
  if (disposed || sseFailed || typeof globalThis.EventSource === 'undefined' || globalThis.document.hidden) {
    schedulePoll()
    return
  }
  closeStream()
  try {
    const src = new globalThis.EventSource('/api/v1/xnode/metrics/stream', { withCredentials: true })
    eventSource = src
    src.addEventListener('metrics', (event) => {
      try {
        const parsed = JSON.parse(String((event as InstanceType<typeof globalThis.MessageEvent>).data)) as XNodeUserMetrics
        applyMetrics(parsed, globalThis.performance.now())
      } catch {
        // Ignore malformed SSE chunk and keep existing stale snapshot.
      }
    })
    src.onerror = () => {
      sseFailed = true
      closeStream()
      void fetchOnce().then(schedulePoll)
    }
  } catch {
    sseFailed = true
    void fetchOnce().then(schedulePoll)
  }
}

async function refresh(): Promise<void> {
  await fetchOnce()
}

const value = computed(() => observation.value?.metrics ?? null)
const activity = computed(() => memberActivity(value.value, error.value, now.value, observation.value?.deadline ?? NaN))

watch([observation, error], ([next]) => {
  if (expiryTimer) globalThis.clearTimeout(expiryTimer)
  now.value = globalThis.performance.now()
  const delay = (next?.deadline ?? NaN) - now.value
  if (!error.value && Number.isFinite(delay) && delay > 0) {
    expiryTimer = globalThis.setTimeout(() => { now.value = globalThis.performance.now() }, Math.ceil(delay))
  }
}, { immediate: true })
watch(activity, status => emit('activity', status), { immediate: true })

// Stale-While-Revalidate: never wipe existing metrics on visibility/focus transitions.
function handleVisibilityOrFocus(): void {
  if (globalThis.document.hidden) {
    if (pollTimer) globalThis.clearTimeout(pollTimer)
    closeStream()
    return
  }
  void fetchOnce().then(() => {
    if (!sseFailed && !eventSource) connectStream()
    else schedulePoll()
  })
}

onMounted(() => {
  globalThis.document.addEventListener('visibilitychange', handleVisibilityOrFocus)
  globalThis.window.addEventListener('focus', handleVisibilityOrFocus)
  void fetchOnce().then(() => connectStream())
})

onScopeDispose(() => {
  disposed = true
  controller?.abort()
  closeStream()
  if (pollTimer) globalThis.clearTimeout(pollTimer)
  if (expiryTimer) globalThis.clearTimeout(expiryTimer)
  globalThis.document.removeEventListener('visibilitychange', handleVisibilityOrFocus)
  globalThis.window.removeEventListener('focus', handleVisibilityOrFocus)
  emit('activity', 'unavailable')
})

const countdown = computed(() => value.value?.limitCountdown ?? null)
const reasons = computed(() => countdown.value?.kind === 'release' ? [] : [...new Set(value.value?.reasons.map(item => {
  const key = `memberNodes.reasons.${item.reason}`
  return t(key) === key ? t('memberNodes.reasons.unknown') : t(key)
}) ?? [])])
const statusLabel = computed(() => loading.value && !value.value ? t('common.loading') : t(`dashboard.${activity.value === 'unavailable' ? 'activityUnavailable' : activity.value}`))
</script>

<template>
  <section class="section-block member-live-metrics" :aria-label="t('memberNodes.live')">
    <div class="section-heading member-live-metrics__heading">
      <div><h2>{{ t('memberNodes.live') }}</h2><p class="member-live-metrics__status" :data-activity="activity" role="status">{{ statusLabel }}</p></div>
      <UButton class="member-live-metrics__refresh" variant="ghost" color="neutral" icon="i-ph-arrow-clockwise" :disabled="loading || refreshing" :aria-label="t('common.refresh')" @click="refresh()" />
    </div>
    <MemberLiveValues :metrics="value" />
    <LimitCountdown v-if="countdown" :countdown="countdown" />
    <div class="member-live-metrics__notices" aria-live="polite">
      <p v-if="error" class="text-sm text-muted">{{ error }}</p>
      <template v-if="value">
        <p v-for="reason in reasons" :key="reason" class="text-sm text-warning">{{ reason }}</p>
        <p v-if="value.incomplete" class="text-xs text-muted">{{ t('memberNodes.incomplete') }}</p>
      </template>
    </div>
  </section>
</template>

<style scoped>
.member-live-metrics { min-width: 0; display: grid; gap: .8rem; }
.member-live-metrics__heading { align-items: start; gap: .75rem; }
.member-live-metrics__heading > div { min-width: 0; }
.member-live-metrics__status { margin: .35rem 0 0; display: inline-flex; align-items: center; gap: .35rem; color: var(--text-muted); font-size: .72rem; font-weight: 600; letter-spacing: .04em; overflow-wrap: anywhere; }
.member-live-metrics__status::before { content: ''; width: .45rem; height: .45rem; border-radius: 999px; background: currentColor; flex: 0 0 auto; }
.member-live-metrics__status[data-activity='online'] { color: var(--success); }
.member-live-metrics__status[data-activity='online']::before { animation: member-live-online 2.6s ease-in-out infinite; }
@keyframes member-live-online { 0%, 100% { opacity: .55; } 50% { opacity: 1; } }
.member-live-metrics__refresh { flex: 0 0 auto; min-width: 44px; min-height: 44px; }
.member-live-metrics__notices { display: grid; gap: .45rem; }
.member-live-metrics__notices:empty { display: none; }
.member-live-metrics__notices p { margin: 0; }
@media (prefers-reduced-motion: reduce) {
  .member-live-metrics__status[data-activity='online']::before { animation: none; }
}
</style>
