<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef } from 'vue'
import { advancedApi, type AdvancedFeatureState } from '@/api/advanced'
import { xnodeMemberApi } from '@/api/xnodeMember'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import { localizedError, useI18n } from '@/i18n'
import { createUuid } from '@/utils/browserCompatibility'
import { formatDateTime } from '@/utils/format'

const { t } = useI18n()
const state = shallowRef<AdvancedFeatureState | null>(null)
const loading = shallowRef(true)
const error = shallowRef<string | null>(null)
const busy = shallowRef(false)
// Keep warningToken strictly in component memory — never localStorage/sessionStorage/URL.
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
      if (countdown.value <= 1) { countdown.value = 0; stopCountdown() }
      else countdown.value--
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
    if (!state.value.enabled && state.value.accountEligible && !warningToken.value) {
      await startWarningSession()
    }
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
    const diy = await xnodeMemberApi.diy()
    await globalThis.navigator.clipboard.writeText(JSON.stringify(diy, null, 2))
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
  { to: '/advanced/diy', icon: 'i-ph-path', title: t('advanced.hub.diyCard'), copy: t('advanced.hub.diyCopy') },
  { to: '/advanced/fingerprint', icon: 'i-ph-fingerprint', title: t('advanced.hub.fingerprintCard'), copy: t('advanced.hub.fingerprintCopy') },
  { to: '/advanced/eim-nat', icon: 'i-ph-game-controller', title: t('advanced.hub.eimNatCard'), copy: t('advanced.hub.eimNatCopy') },
  { to: '/advanced/abuse-score', icon: 'i-ph-shield-check', title: t('advanced.hub.abuseCard'), copy: t('advanced.hub.abuseCopy') },
])

onMounted(() => void load())
onScopeDispose(stopCountdown)
</script>

<template>
  <div class="page advanced-page">
    <header class="page-header">
      <div class="flex items-center gap-2 flex-wrap">
        <h1>{{ t('advanced.title') }}</h1>
        <UBadge v-if="state?.enabled" color="success" variant="subtle">{{ t('advanced.hub.statusEnabled') }}</UBadge>
      </div>
      <p class="text-sm text-muted">{{ t('advanced.subtitle') }}</p>
    </header>

    <UAlert color="neutral" variant="soft" icon="i-ph-robot-bold" :description="t('advanced.aiBlocked')" />
    <UAlert v-if="error" color="warning" variant="soft" :title="error" />
    <LoadingPlaceholder v-if="loading && !state" variant="form" :rows="4" />

    <template v-else-if="state">
      <UAlert v-if="state.readOnlyDiy" color="info" variant="soft" :description="t('advanced.readOnlyDiyBanner')">
        <template #actions>
          <UButton to="/advanced/diy" size="xs" variant="outline" :label="t('advanced.hub.diyCard')" />
        </template>
      </UAlert>

      <section v-if="!state.enabled && inCooldown" class="adv-card adv-card--warn">
        <h2>{{ t('advanced.warning.cooldownTitle') }}</h2>
        <p>{{ t('advanced.warning.cooldownCopy', { time: state.cooldownUntil ? formatDateTime(state.cooldownUntil) : '' }) }}</p>
      </section>

      <section v-else-if="!state.enabled" class="adv-card adv-warning">
        <div class="flex items-center gap-2">
          <UIcon name="i-ph-shield-warning" class="size-6 text-amber-400" aria-hidden="true" />
          <h2>{{ t('advanced.warning.title') }}</h2>
        </div>
        <p class="text-sm text-muted">{{ t('advanced.warning.subtitle') }}</p>
        <ul class="adv-bullets">
          <li>{{ t('advanced.warning.bullet1') }}</li>
          <li>{{ t('advanced.warning.bullet2') }}</li>
          <li>{{ t('advanced.warning.bullet3') }}</li>
        </ul>
        <p class="text-xs font-mono text-muted">
          {{ t('advanced.warning.eligibleDays', { age: state.accountAgeDays, required: state.requiredAgeDays }) }}
        </p>
        <template v-if="!state.accountEligible">
          <UAlert color="warning" variant="soft" :title="t('advanced.warning.tooNew', { required: state.requiredAgeDays })" :description="state.eligibleAt ? t('advanced.warning.eligibleOn', { date: formatDateTime(state.eligibleAt) }) : undefined" />
        </template>
        <UButton
          v-else
          color="primary"
          size="lg"
          block
          :loading="busy"
          :disabled="!warningToken || countdown > 0 || busy"
          :label="countdown > 0 ? t('advanced.warning.countdownButton', { seconds: countdown }) : t('advanced.warning.confirmButton')"
          @click="confirmEnable"
        />
      </section>

      <template v-else>
        <div class="adv-grid">
          <RouterLink v-for="mod in modules" :key="mod.to" :to="mod.to" class="adv-module">
            <span class="feature-icon feature-icon--small"><UIcon :name="mod.icon" /></span>
            <div class="min-w-0">
              <strong>{{ mod.title }}</strong>
              <p>{{ mod.copy }}</p>
            </div>
            <UIcon name="i-ph-arrow-right" class="shrink-0 text-muted" />
          </RouterLink>
        </div>

        <section class="adv-card adv-card--danger">
          <h2>{{ t('advanced.hub.dangerTitle') }}</h2>
          <p class="text-sm text-muted">{{ t('advanced.hub.dangerCopy') }}</p>
          <UButton color="error" variant="soft" class="justify-self-start" :label="t('advanced.hub.disableButton')" @click="disableOpen = true" />
        </section>
      </template>
    </template>

    <UModal v-model:open="disableOpen" :title="t('advanced.hub.disableModalTitle')" :description="t('advanced.hub.disableModalCopy')">
      <template #body>
        <div class="grid gap-3">
          <UButton variant="outline" color="neutral" icon="i-ph-copy" :label="backupCopied ? t('advanced.hub.backupCopied') : t('advanced.hub.copyBackup')" @click="copyBackupJSON" />
        </div>
      </template>
      <template #footer>
        <div class="button-row">
          <UButton variant="soft" color="neutral" :label="t('common.cancel')" @click="disableOpen = false" />
          <UButton color="error" :loading="busy" :label="t('advanced.hub.confirmDisable')" @click="confirmDisable" />
        </div>
      </template>
    </UModal>
  </div>
</template>

<style scoped>
.advanced-page { display: grid; gap: 1rem; width: min(100%, var(--page-width-standard)); margin-inline: auto; padding-bottom: var(--mobile-nav-clearance, 2.5rem); }
.adv-card { display: grid; gap: .75rem; padding: 1.1rem; border-radius: 14px; border: 1px solid var(--line); background: var(--surface-raised); }
.adv-card h2 { margin: 0; font-size: 1.05rem; font-weight: 650; }
.adv-card--danger { border-color: color-mix(in srgb, var(--danger, #ef4444) 35%, var(--line)); }
.adv-card--warn { border-color: color-mix(in srgb, var(--warning, #f59e0b) 35%, var(--line)); }
.adv-bullets { margin: 0; padding-inline-start: 1.2rem; display: grid; gap: .45rem; font-size: .88rem; color: var(--text-muted); }
.adv-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: .75rem; }
.adv-module { display: flex; align-items: center; gap: .75rem; padding: .95rem; border-radius: 14px; border: 1px solid var(--line); background: var(--surface-raised); text-decoration: none; color: inherit; transition: border-color 140ms var(--ease-out); }
.adv-module:hover { border-color: var(--accent-line); }
.adv-module strong { display: block; font-size: .92rem; }
.adv-module p { margin: .15rem 0 0; font-size: .78rem; color: var(--text-muted); }
</style>
