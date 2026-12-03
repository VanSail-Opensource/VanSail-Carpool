<script setup lang="ts">
import { onScopeDispose, shallowRef, watch, type Component } from 'vue'
import InlineNotice from '@/components/common/InlineNotice.vue'
import SkeletonBlock from '@/components/common/SkeletonBlock.vue'
import { retryCatalogStyles } from './catalogPages'

defineOptions({ inheritAttrs: false })
const props = defineProps<{ load: () => Promise<{ default: Component }> }>()
const view = shallowRef<Component>()
const error = shallowRef<unknown>()
let generation = 0
async function loadPane(retry = false): Promise<void> {
  const current = ++generation
  const loader = props.load
  view.value = undefined
  const previous = error.value
  error.value = undefined
  try {
    if (retry) await retryCatalogStyles(previous)
    const entry = await loader()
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
    <UButton color="neutral" variant="outline" :label="$t('common.tryAgain')" @click="loadPane(true)" />
  </div>
  <div v-else><span class="sr-only" role="status">{{ $t('common.loading') }}</span><SkeletonBlock height="12rem" /></div>
</template>

<style scoped>
.catalog-chunk-error { display: grid; gap: .6rem; justify-items: start; }
</style>
