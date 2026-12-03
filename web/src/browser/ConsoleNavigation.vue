<script setup lang="ts">
import { computed, onMounted, onScopeDispose, shallowRef, useTemplateRef, watch } from 'vue'
import { useI18n } from '@/i18n'
import { adminGroups } from './navigation'

const props = defineProps<{ section: string; collapsed: boolean }>()
const emit = defineEmits<{ navigate: [] }>()
const { t } = useI18n()
const query = shallowRef('')
const list = useTemplateRef<globalThis.HTMLElement>('list')
const contents = useTemplateRef<globalThis.HTMLElement>('contents')
const groups = computed(() => {
  const term = query.value.trim().toLowerCase()
  return adminGroups.map(group => ({
    label: t(group.labelKey),
    items: group.sections.filter(item => !term ||
      [t(group.labelKey), t(item.labelKey), item.value].some(text => text.toLowerCase().includes(term))),
  })).filter(group => group.items.length)
})

watch(() => props.collapsed, () => { query.value = '' })
// Route focus and scroll restoration finish after the Vue post-flush callbacks.
function revealCurrent(): void {
  const container = list.value
  if (!container?.clientHeight || query.value.trim()) return
  const link = container.querySelector('[aria-current="page"]')
  if (!link) return
  const bounds = container.getBoundingClientRect()
  const active = link.getBoundingClientRect()
  if (active.top < bounds.top) container.scrollTop += active.top - bounds.top
  else if (active.bottom > bounds.bottom) container.scrollTop += active.bottom - bounds.bottom
}
watch([list, () => props.section, () => props.collapsed, groups], (_value, _previous, onCleanup) => {
  const frame = globalThis.requestAnimationFrame(revealCurrent)
  onCleanup(() => globalThis.cancelAnimationFrame(frame))
}, { flush: 'post' })
// A translated label can wrap after its font loads or the sidebar is resized.
let observer: globalThis.ResizeObserver | undefined
onMounted(() => {
  if (!globalThis.ResizeObserver || !list.value || !contents.value) return
  observer = new globalThis.ResizeObserver(revealCurrent)
  observer.observe(list.value)
  observer.observe(contents.value)
})
onScopeDispose(() => observer?.disconnect())
function navigate(): void {
  query.value = ''
  emit('navigate')
}
</script>

<template>
  <nav class="console-nav" :class="{ 'console-nav--compact': collapsed }" :aria-label="t('nav.primary')">
    <UInput
      v-if="!collapsed" v-model="query" type="search" icon="i-ph-magnifying-glass"
      class="console-nav__search" variant="outline"
      :placeholder="t('adminNav.findSection')" :aria-label="t('adminNav.findSection')"
      @keydown.esc="query = ''"
    />
    <div ref="list" class="console-nav__links">
      <div ref="contents">
        <div v-for="group in groups" :key="group.label" class="console-nav__group">
          <p :class="collapsed ? 'sr-only' : 'console-nav__group-name'">{{ group.label }}</p>
          <ul>
            <li v-for="item in group.items" :key="item.value">
              <RouterLink
                :to="`/admin/${item.value}`" class="console-nav__link"
                :aria-current="item.value === section ? 'page' : undefined"
                :title="collapsed ? t(item.labelKey) : undefined"
                @click="navigate"
              >
                <UIcon :name="item.icon" aria-hidden="true" />
                <span :class="{ 'sr-only': collapsed }">{{ t(item.labelKey) }}</span>
              </RouterLink>
            </li>
          </ul>
        </div>
        <p v-if="!groups.length" class="console-nav__empty" role="status">{{ t('adminNav.noSections') }}</p>
      </div>
    </div>
  </nav>
</template>
