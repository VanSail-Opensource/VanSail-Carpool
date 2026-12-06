<script setup lang="ts">
import { shallowRef } from 'vue'
import { useI18n } from '@/i18n'
import LoadingPlaceholder from '@/components/common/LoadingPlaceholder.vue'
import XNodeGlobalPolicies from './XNodeGlobalPolicies.vue'
import XNodeGlobalDetection from './XNodeGlobalDetection.vue'
import XNodeDNSProviders from './XNodeDNSProviders.vue'
import { useXNodeGlobalSettings } from './useXNodeGlobalSettings'
const { t } = useI18n()
const { draft, loading, busy, error, canSave, load, save } = useXNodeGlobalSettings()
const validPolicies = shallowRef(true)
</script>

<template>
  <LoadingPlaceholder v-if="loading" :variant="draft ? 'compact' : 'form'" :rows="6" />
  <UAlert v-if="error" role="alert" color="warning" variant="soft" :title="error" />
  <UButton v-if="!loading && !canSave && !busy" class="justify-self-start" variant="outline" color="neutral" :label="t('common.tryAgain')" @click="load" />
  <form v-if="draft" class="global-settings" @submit.prevent="validPolicies && save()">
    <fieldset :disabled="!canSave" class="contents">
      <fieldset class="global-group">
        <legend>{{ t('xnode.workspace.trafficPolicy') }}</legend>
        <div class="global-fields">
          <UFormField :label="t('xnode.connectionLimit')" :description="t('xnode.connectionLimitHint')"><UInput v-model.number="draft.connectionLimit" type="number" min="0" max="1000000" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.establishedConnectionLimit')" :description="t('xnode.establishedConnectionLimitHint')"><UInput v-model.number="draft.establishedConnectionLimit" type="number" min="0" max="1000000" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.activeIpLimit')" :description="t('xnode.activeIpLimitHint')"><UInput v-model.number="draft.activeIpLimit" type="number" min="0" max="1000000" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.blockNewAfterSeconds')" :description="t('xnode.blockNewAfterSecondsHint')"><UInput v-model.number="draft.blockNewAfterSeconds" type="number" min="0" max="86400" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.blockedPorts')" :description="t('xnode.blockedPortsHint')"><UInput v-model="draft.blockedPorts" class="w-full" /></UFormField>
          <UFormField><USwitch v-model="draft.torrent.enabled" :label="t('xnode.torrentBlocker')" /></UFormField>
          <UFormField :label="t('xnode.torrentBanSeconds')"><UInput v-model.number="draft.torrent.ban_seconds" type="number" min="1" max="604800" class="w-full" /></UFormField>
        </div>
      </fieldset>
      <fieldset class="global-group">
        <legend>{{ t('xnode.workspace.geodata') }}</legend>
        <div class="global-fields">
          <UFormField :label="t('xnode.geoIpUrl')"><UInput v-model="draft.geoIpUrl" type="url" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.geoIpHash')"><UInput v-model="draft.geoIpHash" class="w-full font-mono" /></UFormField>
          <UFormField :label="t('xnode.geoSiteUrl')"><UInput v-model="draft.geoSiteUrl" type="url" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.geoSiteHash')"><UInput v-model="draft.geoSiteHash" class="w-full font-mono" /></UFormField>
        </div>
      </fieldset>
      <fieldset class="global-group">
        <legend>{{ t('xnode.workspace.agentBehavior') }}</legend>
        <div class="global-fields">
          <UFormField :label="t('xnode.sampleSeconds')" :description="t('xnode.activitySamplingHint')"><UInput v-model.number="draft.telemetry.sample_seconds" type="number" min="1" max="3600" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.reportSeconds')"><UInput v-model.number="draft.telemetry.report_seconds" type="number" min="1" max="3600" class="w-full" /></UFormField>
          <UFormField><USwitch v-model="draft.updates.enabled" :label="t('xnode.automaticUpdates')" /></UFormField>
          <UFormField :label="t('xnode.updateVersion')"><UInput v-model="draft.updates.version" class="w-full" /></UFormField>
        </div>
      </fieldset>
      <fieldset class="global-group">
        <legend>{{ t('xnode.workspace.speedTests') }}</legend>
        <div class="global-fields">
          <UFormField :label="t('xnode.speedtestDownloadUrl')"><UInput v-model="draft.speedtestDownloadUrl" type="url" class="w-full" /></UFormField>
          <UFormField :label="t('xnode.speedtestUploadUrl')"><UInput v-model="draft.speedtestUploadUrl" type="url" class="w-full" /></UFormField>
        </div>
      </fieldset>
      <XNodeGlobalPolicies v-model="draft" @valid="validPolicies = $event" />
      <XNodeGlobalDetection v-model="draft" />
      <details><summary>{{ t('xnode.dnsProviders') }}</summary><XNodeDNSProviders v-model="draft.providers" /></details>
      <div class="flex justify-end"><UButton type="submit" :loading="busy" :disabled="!validPolicies || !canSave" :label="t('common.save')" /></div>
    </fieldset>
  </form>
</template>

<style scoped>
.global-settings { container: global-settings / inline-size; display: grid; gap: 1.5rem; }
.global-group { min-width: 0; margin: 0; padding: 0; border: 0; }
.global-group legend { padding: 0 0 .65rem; color: var(--text); font-size: 1rem; font-weight: 600; }
.global-fields { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1rem 1.5rem; padding-top: .8rem; border-top: 1px solid var(--line); }
summary { cursor: pointer; font-weight: 600; }
@container global-settings (min-width: 32rem) { .global-fields { grid-template-columns: repeat(2, minmax(0, 1fr)); } }
</style>
