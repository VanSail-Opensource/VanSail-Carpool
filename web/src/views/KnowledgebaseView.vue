<script setup lang="ts">
import KnowledgePage from '@/components/knowledge/KnowledgePage.vue'
import { useSessionStore } from '@/stores/session'

const session = useSessionStore()
</script>

<template>
  <KnowledgePage v-if="session.user" :key="session.user.id" />
</template>
