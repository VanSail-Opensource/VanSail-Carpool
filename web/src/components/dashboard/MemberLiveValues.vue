<script setup lang="ts">
import type { DeepReadonly } from '@/api/types'
import type { XNodeUserMetrics } from '@/api/xnodeMember'
import AbuseScoreTile from './AbuseScoreTile.vue'
import LiveThroughput from './LiveThroughput.vue'

defineProps<{ metrics: DeepReadonly<XNodeUserMetrics> | null }>()
</script>

<template>
  <div class="member-live-values">
    <LiveThroughput :metrics="metrics" />
    <AbuseScoreTile
      :score="metrics?.maxAbuseScore"
      :tier="metrics?.maxAbuseTier"
      :node-name="metrics?.maxAbuseNodeName"
      :available="Boolean(metrics?.abuseScoreAvailable)"
    />
  </div>
</template>

<style scoped>
.member-live-values { container: live-values / inline-size; display: grid; gap: .78rem; min-width: 0; }
</style>
