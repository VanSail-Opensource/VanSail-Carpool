<script setup lang="ts">
import { computed } from 'vue'
import { useIPLookupAvailability } from '@/composables/useIPLookupAvailability'
import { useRouter } from 'vue-router'
import { usePreferencesStore } from '@/stores/preferences'

const props = defineProps<{ hasValidCombo: boolean }>()

const items = [
  { to: '/affiliates', labelKey: 'affiliates.title', noteKey: 'affiliates.dashboardNote', icon: 'i-ph-users-three' },
  { to: '/community', labelKey: 'community.title', noteKey: 'community.subtitle', icon: 'i-ph-users-three' },
]

const advancedChips = [
  { to: '/advanced/diy', labelKey: 'advanced.hub.diyCard' },
  { to: '/advanced/fingerprint', labelKey: 'advanced.hub.fingerprintCard' },
  { to: '/advanced/eim-nat', labelKey: 'advanced.hub.eimNatCard' },
  { to: '/advanced/abuse-score', labelKey: 'advanced.abuseScore.title' },
]

const { enabled: ipLookupEnabled } = useIPLookupAvailability()
const visibleItems = computed(() => [
  { to: '/ai-assisted-control', labelKey: 'knowledge.title', noteKey: 'knowledge.subtitle', icon: 'i-ph-robot-bold' },
  ...(ipLookupEnabled.value ? [{ to: '/ip-lookup', labelKey: 'ipLookup.title', noteKey: 'ipLookup.subtitle', icon: 'i-ph-globe-hemisphere-west' }] : []),
  ...(props.hasValidCombo && preferences.showAroundTX ? items : []),
])
const router = useRouter()
const preferences = usePreferencesStore()

function goTo(to: string): void {
  void router.push(to).catch(() => undefined)
}
</script>

<template>
  <section class="section-block home-around">
    <div class="section-heading">
      <h2>{{ $t('dashboard.aroundTx') }}</h2>
      <span class="section-heading__meta">{{ $t('dashboard.memberTools') }}</span>
    </div>
    <div class="home-around__links">
      <div class="home-around__advanced">
        <UButton
          type="button"
          color="neutral"
          variant="ghost"
          class="home-around__link"
          data-haptic="navigate"
          @click="goTo('/advanced')"
        >
          <span class="feature-icon feature-icon--small"><UIcon name="i-ph-sliders-horizontal-bold" /></span>
          <span>
            <strong class="inline-flex items-center gap-1.5">{{ $t('advanced.title') }} <UBadge size="xs" variant="subtle" color="primary">{{ $t('advanced.badgeNew') }}</UBadge></strong>
            <small>{{ $t('advanced.subtitle') }}</small>
          </span>
          <UIcon name="i-ph-arrow-right" />
        </UButton>
        <div class="home-around__chips">
          <UButton
            v-for="chip in advancedChips"
            :key="chip.to"
            type="button"
            size="xs"
            color="neutral"
            variant="soft"
            data-haptic="navigate"
            :label="$t(chip.labelKey)"
            @click="goTo(chip.to)"
          />
        </div>
      </div>
      <UButton
        v-for="item in visibleItems"
        :key="item.to"
        type="button"
        color="neutral"
        variant="ghost"
        class="home-around__link"
        data-haptic="navigate"
        @click="goTo(item.to)"
      >
        <span class="feature-icon feature-icon--small"><UIcon :name="item.icon" /></span>
        <span><strong>{{ $t(item.labelKey) }}</strong><small>{{ $t(item.noteKey) }}</small></span>
        <UIcon name="i-ph-arrow-right" />
      </UButton>
    </div>
  </section>
</template>

<style scoped>
.home-around__advanced { display: grid; gap: .45rem; }
.home-around__chips { display: flex; flex-wrap: wrap; gap: .35rem; padding-inline: .75rem .5rem; }
@media (min-width: 900px) { .home-around { display: none; } }
</style>
