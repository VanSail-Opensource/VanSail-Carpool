<script setup lang="ts">
import { onScopeDispose, shallowRef, watch, type Component } from 'vue'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import { retryCatalogStyles } from './catalogPages'

type PaneLoader = () => Promise<{ default: Component }>
const resolvedLoaders = new WeakMap<PaneLoader, Component>()

defineOptions({ inheritAttrs: false })
const props = defineProps<{ load: PaneLoader }>()
const view = shallowRef<Component | undefined>(resolvedLoaders.get(props.load))
const error = shallowRef<unknown>()
let generation = 0
async function loadPane(retry = false): Promise<void> {
  const current = ++generation
  const loader = props.load
  if (!retry) {
    const cached = resolvedLoaders.get(loader)
    if (cached) {
      view.value = cached
      error.value = undefined
      return
    }
  }
  view.value = undefined
  const previous = error.value
  error.value = undefined
  try {
    if (retry) await retryCatalogStyles(previous)
    const entry = await loader()
    resolvedLoaders.set(loader, entry.default)
    if (current === generation) view.value = entry.default
  } catch (caught) {
    if (current === generation) error.value = caught ?? true
  }
}
watch(() => props.load, () => { void loadPane() }, { immediate: true })
onScopeDispose(() => { generation++ })
</script>

<template>
  <component :is="view" v-if="view" v-bind="$attrs" />
  <div v-else-if="error" role="alert" class="catalog-chunk-error">
    <InlineNotice tone="warning">{{ $t('payg.paneLoadFailed') }}</InlineNotice>
    <UButton color="neutral" variant="outline" icon="i-ph-arrow-clockwise" class="catalog-chunk-error__retry" :label="$t('common.tryAgain')" data-haptic="retry" @click="loadPane(true)" />
  </div>
  <div v-else class="catalog-chunk-skeleton">
    <span class="sr-only" role="status">{{ $t('common.loading') }}</span>
    <SkeletonBlock height="6.2rem" />
    <div class="catalog-chunk-skeleton__grid">
      <SkeletonBlock v-for="index in 3" :key="index" height="10.5rem" />
    </div>
  </div>
</template>

<style scoped>
.catalog-chunk-error { display: grid; gap: .75rem; justify-items: start; padding: 1rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); }
.catalog-chunk-error__retry { min-height: 44px; transition: transform var(--press-duration, 150ms) ease-out; }
.catalog-chunk-error__retry:not(:disabled):active { transform: scale(var(--press-scale, 0.96)); }
.catalog-chunk-skeleton { display: grid; gap: .75rem; }
.catalog-chunk-skeleton__grid { display: grid; gap: .7rem; grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); }
</style>
