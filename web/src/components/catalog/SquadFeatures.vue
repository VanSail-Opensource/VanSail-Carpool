<script setup lang="ts">
import { squadFeatureIcon } from '@/components/squad-profile/featureIcons'

defineProps<{ features: readonly { icon: string; title: string; detail?: string }[] }>()
</script>

<template>
  <section v-if="features.length" class="squad-features" :aria-label="$t('catalog.features')">
    <div class="squad-features__heading sr-only"><span>{{ $t('catalog.features') }}</span></div>
    <ul>
      <li v-for="(feature, index) in features" :key="index">
        <span class="squad-features__icon" aria-hidden="true"><UIcon :name="squadFeatureIcon(feature.icon)" /></span>
        <span class="squad-features__copy">
          <strong>{{ feature.title }}</strong>
          <small v-if="feature.detail">{{ feature.detail }}</small>
        </span>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.squad-features { min-width: 0; padding-top: .6rem; border-top: 1px dashed color-mix(in srgb, var(--line) 85%, transparent); }
.squad-features ul { display: grid; gap: .5rem; margin: 0; padding: 0; list-style: none; }
.squad-features li { display: grid; grid-template-columns: 1.5rem minmax(0, 1fr); align-items: start; gap: .5rem; min-width: 0; }
.squad-features__icon {
  display: grid;
  place-items: center;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: var(--radius-chip, 8px);
  border: 1px solid color-mix(in srgb, var(--squad-profile-tone, var(--accent)) 24%, var(--line));
  background: color-mix(in srgb, var(--squad-profile-tone, var(--accent)) 10%, var(--canvas-soft));
  color: var(--squad-profile-tone, var(--accent));
  font-size: .88rem;
}
.squad-features__copy { display: grid; gap: .12rem; min-width: 0; text-align: start; overflow-wrap: anywhere; }
.squad-features__copy strong { color: var(--text); font-size: .8125rem; font-weight: 600; line-height: 1.35; }
.squad-features__copy small { color: var(--text-muted); font-size: .75rem; line-height: 1.45; text-wrap: pretty; }
</style>
