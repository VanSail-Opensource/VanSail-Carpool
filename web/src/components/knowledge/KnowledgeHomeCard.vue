<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useI18n } from '@/i18n'
import { preloadMemberView } from '@/router/memberViews'

const { t } = useI18n()
const router = useRouter()
const path = '/ai-assisted-control'
</script>

<template>
  <section class="knowledge-home" aria-labelledby="knowledge-home-title">
    <div>
      <h2 id="knowledge-home-title">{{ t('knowledge.title') }}</h2>
      <p>{{ t('knowledge.homeNote') }}</p>
    </div>
    <UButton
      type="button" icon="i-ph-robot-bold" color="primary" variant="soft" :label="t('knowledge.start')" data-haptic="navigate"
      @pointerenter="preloadMemberView(path)" @focus="preloadMemberView(path)" @click="router.push(path)"
    />
  </section>
</template>

<style scoped>
.knowledge-home { display: flex; gap: 1rem; justify-content: space-between; flex-wrap: wrap; align-items: center; padding: 1.2rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); }
.knowledge-home h2 { margin: 0; font-size: 1.15rem; }
.knowledge-home p { max-width: 42ch; margin: .4rem 0 0; color: var(--text-muted); font-size: .875rem; }
.knowledge-home :deep(button) { min-height: 44px; }
</style>
