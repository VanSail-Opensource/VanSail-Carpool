<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef } from 'vue'
import { useRouter } from 'vue-router'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import { xnodeMemberApi } from '@/api/xnodeMember'
import AdvancedFeatureHero from '@/components/advanced/AdvancedFeatureHero.vue'
import ShieldHeroScene from '@/components/advanced/ShieldHeroScene.vue'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'
import { createUuid } from '@/utils/browserCompatibility'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const router = useRouter()
const goTo = (to: string): void => { void router.push(to).catch(() => undefined) }
const state = shallowRef<AdvancedFeatureState | null>(null)
const loading = shallowRef(true)
const error = shallowRef<string | null>(null)
const busy = shallowRef(false)
const warningToken = shallowRef<string | null>(null)
const countdown = shallowRef(0)
const disableOpen = shallowRef(false)
const backupCopied = shallowRef(false)
let timer: ReturnType<typeof globalThis.setInterval> | undefined

function stopCountdown(): void {
  if (timer) { globalThis.clearInterval(timer); timer = undefined }
}

async function startWarningSession(): Promise<void> {
  if (!state.value || state.value.enabled || !state.value.accountEligible || !state.value.globalEnabled) return
  if (state.value.cooldownUntil && Date.parse(state.value.cooldownUntil) > Date.now()) return
  try {
    const res = await advancedApi.warningSession()
    warningToken.value = res.warningToken
    countdown.value = res.minReadSeconds || 5
    stopCountdown()
    timer = globalThis.setInterval(() => {
      if (countdown.value <= 1) { countdown.value = 0; stopCountdown() } else countdown.value--
    }, 1000)
  } catch (caught) {
    error.value = localizedError(caught, 'advanced.warning.sessionError')
  }
}

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    state.value = await advancedApi.status()
    if (!state.value.enabled && state.value.accountEligible && !warningToken.value) await startWarningSession()
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.loadFailed')
  } finally {
    loading.value = false
  }
}

async function confirmEnable(): Promise<void> {
  if (!warningToken.value || countdown.value > 0 || busy.value) return
  busy.value = true
  error.value = null
  try {
    state.value = await advancedApi.enable(warningToken.value)
    warningToken.value = null
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.saveFailed')
    warningToken.value = null
    await startWarningSession()
  } finally {
    busy.value = false
  }
}

async function copyBackupJSON(): Promise<void> {
  try {
    await globalThis.navigator.clipboard.writeText(JSON.stringify(await xnodeMemberApi.diy(), null, 2))
    backupCopied.value = true
  } catch {
    error.value = t('common.error')
  }
}

async function confirmDisable(): Promise<void> {
  if (busy.value) return
  busy.value = true
  error.value = null
  try {
    state.value = await advancedApi.disable(createUuid())
    disableOpen.value = false
    backupCopied.value = false
  } catch (caught) {
    error.value = localizedError(caught, 'xnode.saveFailed')
  } finally {
    busy.value = false
  }
}

const inCooldown = computed(() => Boolean(state.value?.cooldownUntil && Date.parse(state.value.cooldownUntil) > Date.now()))
const modules = computed(() => [
  { to: '/advanced/diy', icon: 'i-ph-path', tone: 'accent', title: t('advanced.hub.diyCard'), copy: t('advanced.hub.diyCopy') },
  { to: '/advanced/fingerprint', icon: 'i-ph-fingerprint', tone: 'success', title: t('advanced.hub.fingerprintCard'), copy: t('advanced.hub.fingerprintCopy') },
  { to: '/advanced/eim-nat', icon: 'i-ph-game-controller', tone: 'warning', title: t('advanced.hub.eimNatCard'), copy: t('advanced.hub.eimNatCopy') },
  { to: '/advanced/abuse-score', icon: 'i-ph-shield-check', tone: 'accent', title: t('advanced.hub.abuseCard'), copy: t('advanced.hub.abuseCopy') },
])
onMounted(() => void load())
onScopeDispose(stopCountdown)
</script>

<template>
  <div class="page advanced-page">
    <AdvancedFeatureHero :tone="state?.enabled ? 'success' : inCooldown ? 'warning' : 'accent'">
      <template #badge>
        <div class="flex items-center gap-2 flex-wrap">
          <UBadge :color="state?.enabled ? 'success' : 'neutral'" variant="subtle">{{ state?.enabled ? t('advanced.hub.statusEnabled') : t('advanced.badgeNew') }}</UBadge>
          <span v-if="state" class="text-xs font-mono text-muted">FP {{ state.fingerprintCapableNodes }}/{{ state.totalNodes }} · EIM {{ state.eimNatCapableNodes }}/{{ state.totalNodes }}</span>
        </div>
      </template>
      <template #title><h1>{{ t('advanced.title') }}</h1></template>
      <template #subtitle><p class="text-sm">{{ t('advanced.subtitle') }}</p></template>
      <template #visual><ShieldHeroScene scene="hub" /></template>
    </AdvancedFeatureHero>

    <UAlert color="neutral" variant="soft" icon="i-ph-robot-bold" :description="t('advanced.aiBlocked')" />
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="form" :rows="4" />

    <template v-else-if="state">
      <UAlert v-if="state.readOnlyDiy" color="info" variant="soft" :description="t('advanced.readOnlyDiyBanner')">
        <template #actions><UButton type="button" size="xs" variant="outline" data-haptic="navigate" :label="t('advanced.hub.diyCard')" @click="goTo('/advanced/diy')" /></template>
      </UAlert>

      <section v-if="!state.enabled && inCooldown" class="adv-card adv-card--warn">
        <h2>{{ t('advanced.warning.cooldownTitle') }}</h2>
        <p>{{ t('advanced.warning.cooldownCopy', { time: state.cooldownUntil ? formatDateTime(state.cooldownUntil) : '' }) }}</p>
      </section>

      <section v-else-if="!state.enabled" class="adv-card">
        <div class="flex items-center gap-2"><UIcon name="i-ph-shield-warning" class="size-6 text-amber-400" aria-hidden="true" /><h2>{{ t('advanced.warning.title') }}</h2></div>
        <p class="text-sm text-muted">{{ t('advanced.warning.subtitle') }}</p>
        <ul class="adv-bullets"><li>{{ t('advanced.warning.bullet1') }}</li><li>{{ t('advanced.warning.bullet2') }}</li><li>{{ t('advanced.warning.bullet3') }}</li></ul>
        <p class="text-xs font-mono text-muted">{{ t('advanced.warning.eligibleDays', { age: state.accountAgeDays, required: state.requiredAgeDays }) }}</p>
        <UAlert v-if="!state.accountEligible" color="warning" variant="soft" :title="t('advanced.warning.tooNew', { required: state.requiredAgeDays })" :description="state.eligibleAt ? t('advanced.warning.eligibleOn', { date: formatDateTime(state.eligibleAt) }) : undefined" />
        <UButton v-else color="primary" size="lg" block :loading="busy" :disabled="!warningToken || countdown > 0 || busy" :label="countdown > 0 ? t('advanced.warning.countdownButton', { seconds: countdown }) : t('advanced.warning.confirmButton')" @click="confirmEnable" />
      </section>

      <template v-else>
        <div class="adv-grid">
          <UButton v-for="(mod, idx) in modules" :key="mod.to" type="button" color="neutral" variant="ghost" class="adv-module" :ui="{ base: 'w-full justify-start items-center text-start whitespace-normal h-auto p-4 rounded-2xl gap-3 font-normal' }" data-haptic="navigate" :data-tone="mod.tone" :style="{ '--stagger': `${idx * 65}ms` }" @click="goTo(mod.to)">
            <span class="adv-module__icon"><UIcon :name="mod.icon" aria-hidden="true" /></span>
            <div class="min-w-0 flex-1"><strong>{{ mod.title }}</strong><p>{{ mod.copy }}</p></div>
            <UIcon name="i-ph-arrow-right" class="adv-module__arrow shrink-0 text-muted" aria-hidden="true" />
          </UButton>
        </div>
        <section class="adv-card adv-card--danger">
          <h2>{{ t('advanced.hub.dangerTitle') }}</h2>
          <p class="text-sm text-muted">{{ t('advanced.hub.dangerCopy') }}</p>
          <UButton color="error" variant="soft" class="justify-self-start" :label="t('advanced.hub.disableButton')" @click="disableOpen = true" />
        </section>
      </template>
    </template>

    <UModal v-model:open="disableOpen" :title="t('advanced.hub.disableModalTitle')" :description="t('advanced.hub.disableModalCopy')">
      <template #body><UButton variant="outline" color="neutral" icon="i-ph-copy" :label="backupCopied ? t('advanced.hub.backupCopied') : t('advanced.hub.copyBackup')" @click="copyBackupJSON" /></template>
      <template #footer>
        <div class="button-row"><UButton variant="soft" color="neutral" :label="t('common.cancel')" @click="disableOpen = false" /><UButton color="error" :loading="busy" :label="t('advanced.hub.confirmDisable')" @click="confirmDisable" /></div>
      </template>
    </UModal>
  </div>
</template>

<style scoped>
.advanced-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: max(6.5rem, var(--mobile-nav-clearance, 5.5rem)); }
.adv-card { display: grid; gap: .75rem; padding: 1.1rem; border-radius: 16px; border: 1px solid var(--line); background: var(--surface-raised); }
.adv-card h2 { margin: 0; font-size: 1.02rem; font-weight: 650; }
.adv-card--danger { border-color: color-mix(in srgb, var(--danger, #f0a5b3) 35%, var(--line)); }
.adv-card--warn { border-color: color-mix(in srgb, var(--warning, #e3c18b) 35%, var(--line)); }
.adv-bullets { margin: 0; padding-inline-start: 1.2rem; display: grid; gap: .45rem; font-size: .88rem; color: var(--text-muted); }
.adv-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: .75rem; }
@media (max-width: 599px) { .adv-grid { grid-template-columns: minmax(0, 1fr); } }
.adv-module { --mod-color: var(--accent, #8bd9e6); display: flex; align-items: center; gap: .8rem; width: 100%; padding: 1rem; border-radius: 16px; border: 1px solid var(--line); background: var(--surface-raised); text-decoration: none; text-align: start; color: inherit; cursor: pointer; transition: border-color 180ms var(--ease-out), transform 180ms var(--ease-out), background-color 180ms var(--ease-out); }
.adv-module[data-tone='success'] { --mod-color: var(--success, #90d4b2); }
.adv-module[data-tone='warning'] { --mod-color: var(--warning, #e3c18b); }
.adv-module__icon { display: grid; place-items: center; width: 2.5rem; height: 2.5rem; border-radius: 12px; flex-shrink: 0; font-size: 1.25rem; color: var(--mod-color); background: color-mix(in srgb, var(--mod-color) 14%, var(--surface)); border: 1px solid color-mix(in srgb, var(--mod-color) 28%, transparent); }
.adv-module__arrow { transition: transform 180ms var(--ease-out), color 180ms var(--ease-out); }
@media (hover: hover) {
  .adv-module:hover { border-color: color-mix(in srgb, var(--mod-color) 48%, var(--line)); background: var(--surface-hover); transform: translateY(-2px); }
  .adv-module:hover .adv-module__arrow { transform: translateX(3px); color: var(--mod-color); }
}
.adv-module:active { transform: scale(var(--press-scale, 0.96)); }
.adv-module:focus-visible { outline: 2px solid var(--accent); outline-offset: 2px; }
.adv-module strong { display: block; font-size: .94rem; }
.adv-module p { margin: .18rem 0 0; font-size: .78rem; color: var(--text-muted); line-height: 1.4; }
@media (prefers-reduced-motion: no-preference) {
  .adv-module { animation: adv-card-in 280ms cubic-bezier(0.2, 0, 0, 1) var(--stagger, 0ms) both; }
}
@keyframes adv-card-in { from { opacity: 0; transform: translate3d(0, 10px, 0); } to { opacity: 1; transform: translate3d(0, 0, 0); } }
</style>
