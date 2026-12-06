<script setup lang="ts">
import { computed } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from '@/i18n'
import { mobileNavigationItems } from './navigation'

const props = defineProps<{ isAdmin: boolean; isNewUser: boolean; showActivity: boolean }>()
const { t } = useI18n()
const items = computed(() => mobileNavigationItems(props.isAdmin, props.showActivity, props.isNewUser))
</script>

<template>
  <nav class="bottom-nav" :aria-label="t('nav.primary')">
    <div class="bottom-nav__list">
      <RouterLink v-for="item in items" :key="item.to" v-slot="{ isExactActive, navigate }" :to="item.to" custom>
        <UButton
          type="button" color="neutral" variant="ghost" class="bottom-nav__item"
          :aria-current="isExactActive ? 'page' : undefined" data-haptic="navigate" @click="navigate()"
        >
          <UIcon :name="item.icon" class="bottom-nav__icon" aria-hidden="true" />
          <span class="bottom-nav__label">{{ t(item.labelKey) }}</span>
        </UButton>
      </RouterLink>
    </div>
  </nav>
</template>
