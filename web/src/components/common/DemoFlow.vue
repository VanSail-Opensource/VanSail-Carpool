<script setup lang="ts">
import { computed } from 'vue'
import { between, ease } from './illustrationTimeline'

const props = defineProps<{
  nodes: readonly { icon: string; label: string }[]
  phase: number
  active?: number
  blocked?: boolean
  reducedMotion: boolean
}>()
const travel = computed(() => props.reducedMotion ? 1 : ease(between(props.phase, .08, .86)))
const x = (index: number) => (index + .5) * 100 / props.nodes.length
</script>

<template>
  <div class="demo-flow" :class="{ 'is-blocked': blocked }" :style="{ '--flow-count': nodes.length }">
    <svg class="demo-flow__paths" viewBox="0 0 100 44" preserveAspectRatio="none">
      <path v-for="(_, index) in nodes.slice(1)" :key="index" :d="`M ${x(index)} 22 H ${x(index + 1)}`" class="demo-flow__line" />
      <path :d="`M ${x(0)} 22 H ${x(nodes.length - 1)}`" class="demo-flow__trace" pathLength="1" :stroke-dasharray="`${travel} 1`" />
      <circle v-if="!reducedMotion && !blocked" :cx="x(0) + (x(nodes.length - 1) - x(0)) * travel" cy="22" r="1.4" class="demo-flow__packet" />
    </svg>
    <div v-for="(node, index) in nodes" :key="index" class="demo-flow__node" :class="{ 'is-active': active === index, 'is-passed': travel >= index / Math.max(1, nodes.length - 1) }">
      <span class="demo-flow__icon"><UIcon :name="blocked && index === nodes.length - 1 ? 'i-ph-prohibit-bold' : node.icon" /></span>
      <span class="demo-flow__label">{{ node.label }}</span>
    </div>
  </div>
</template>

<style scoped>
.demo-flow { position: relative; display: grid; grid-template-columns: repeat(var(--flow-count), minmax(0, 1fr)); align-items: start; gap: .45rem; min-width: 0; padding-block: .45rem .25rem; }
.demo-flow__paths { position: absolute; top: .45rem; left: 0; width: 100%; height: 44px; overflow: visible; }
.demo-flow__line { fill: none; stroke: var(--line); stroke-width: 1.1; stroke-linecap: round; }
.demo-flow__trace { fill: none; stroke: var(--accent); stroke-width: 1.1; stroke-linecap: round; }
.demo-flow__packet { fill: var(--accent-strong); }
.demo-flow__node { position: relative; display: grid; justify-items: center; gap: .48rem; min-width: 0; color: var(--text-muted); }
.demo-flow__icon {
  display: grid;
  place-items: center;
  width: 44px;
  height: 44px;
  border: 1px solid var(--line);
  border-radius: var(--radius-inner, 12px);
  background: var(--canvas-soft);
  font-size: 1.2rem;
  transition: border-color 180ms ease-out, background-color 180ms ease-out, color 180ms ease-out;
}
.demo-flow__label { max-width: 100%; text-align: center; font-size: .75rem; font-variant-numeric: tabular-nums; line-height: 1.35; overflow-wrap: anywhere; }
.is-passed .demo-flow__icon { color: var(--accent); border-color: var(--accent-line); }
.is-active .demo-flow__icon { color: var(--accent-strong); border-color: var(--accent); background: color-mix(in srgb, var(--accent-soft) 85%, var(--surface)); box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 16%, transparent); }
.is-active .demo-flow__label { color: var(--text-strong); font-weight: 600; }
.is-blocked .demo-flow__trace { stroke: var(--warning, var(--text-muted)); }
.is-blocked .demo-flow__node:last-child .demo-flow__icon { color: var(--warning, var(--text-muted)); border-color: currentColor; background: var(--warning-soft); }
@media (max-width: 350px) { .demo-flow { gap: .22rem; } .demo-flow__label { font-size: .7rem; } }
</style>
