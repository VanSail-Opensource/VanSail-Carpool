<script setup lang="ts">
defineProps<{ title: string; icon: string; status?: string; ready?: boolean }>()
</script>

<template>
  <div class="demo-window">
    <div class="demo-window__bar">
      <span class="demo-window__title"><UIcon :name="icon" aria-hidden="true" />{{ title }}</span>
      <span v-if="status" class="demo-window__status" :class="{ 'is-ready': ready }"><i aria-hidden="true" />{{ status }}</span>
      <span v-else class="demo-window__dots" aria-hidden="true"><i /><i /><i /></span>
    </div>
    <div class="demo-window__body"><slot /></div>
    <div v-if="$slots.footer" class="demo-window__footer"><slot name="footer" /></div>
  </div>
</template>

<style scoped>
.demo-window {
  min-width: 0;
  overflow: hidden;
  border: 1px solid var(--line);
  border-radius: var(--radius-inner, 12px);
  background: var(--surface-raised, var(--surface));
  box-shadow: inset 0 1px 0 rgb(190 218 240 / 0.06);
}
.demo-window__bar { display: flex; align-items: center; justify-content: space-between; gap: .6rem; min-height: 2.6rem; padding: .55rem .85rem; border-bottom: 1px solid var(--line); background: color-mix(in srgb, var(--canvas-soft) 60%, var(--surface)); font-size: .78rem; }
.demo-window__title { display: flex; align-items: center; gap: .42rem; min-width: 0; color: var(--text-strong); font-weight: 600; font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.demo-window__title :deep(.iconify) { flex: none; color: var(--accent); font-size: 1rem; }
.demo-window__status {
  display: inline-flex;
  flex: none;
  align-items: center;
  gap: .34rem;
  padding: .14rem .5rem;
  border-radius: 999px;
  border: 1px solid color-mix(in srgb, var(--line) 85%, transparent);
  background: var(--canvas-soft);
  color: var(--text-muted);
  font-size: .75rem;
  font-weight: 550;
  white-space: nowrap;
}
.demo-window__status i, .demo-window__dots i { display: block; width: 6px; height: 6px; border-radius: 50%; background: currentColor; }
.demo-window__status.is-ready { border-color: color-mix(in srgb, var(--success) 38%, var(--line)); background: color-mix(in srgb, var(--success-soft) 72%, var(--canvas-soft)); color: var(--success); }
.demo-window__dots { display: flex; gap: 4px; color: var(--text-faint); opacity: .5; }
.demo-window__body { display: grid; gap: .8rem; min-width: 0; padding: .9rem; }
.demo-window__footer { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: .5rem; min-height: 2.5rem; padding: .55rem .85rem; border-top: 1px solid var(--line); background: color-mix(in srgb, var(--canvas-soft) 48%, var(--surface)); color: var(--text-muted); font-size: .76rem; text-align: center; }
@media (max-width: 380px) { .demo-window__body { padding: .72rem; gap: .68rem; } .demo-window__bar { padding-inline: .7rem; } }
</style>
