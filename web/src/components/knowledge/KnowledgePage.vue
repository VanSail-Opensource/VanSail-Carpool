<script setup lang="ts">
import { defineAsyncComponent, shallowRef } from 'vue'
import { useI18n } from '@/i18n'
import KnowledgeCard from './KnowledgeCard.vue'
import { isKnowledgeLesson, knowledgeTopics, type KnowledgeTopicId } from './knowledgeTopics'
import { loadKnowledgePlayer, preloadKnowledgePlayer } from './knowledgePlayers'
import { useKnowledgePlayer } from './useKnowledgePlayer'

const KnowledgePlayer = defineAsyncComponent(() => loadKnowledgePlayer('subscription'))
const BillingDemo = defineAsyncComponent(() => loadKnowledgePlayer('traffic'))
const RoutingDemo = defineAsyncComponent(() => loadKnowledgePlayer('routing'))
const { t } = useI18n()
const { selected, open, trigger, loadingTopic, errorTopic, play, cancelPending } = useKnowledgePlayer()
const expanded = shallowRef<KnowledgeTopicId | null>('subscription')
function toggle(topic: KnowledgeTopicId) {
  cancelPending()
  expanded.value = expanded.value === topic ? null : topic
}
</script>

<template>
  <div class="page page--knowledgebase">
    <header class="page-header knowledge-page__header">
      <h1>{{ t('knowledge.title') }}</h1>
      <p>{{ t('knowledgePrompts.howTo') }}</p>
    </header>
    <div class="knowledge-page__topics">
      <KnowledgeCard
        v-for="topic in knowledgeTopics" :key="topic.id" :topic="topic" :expanded="expanded === topic.id"
        :loading="loadingTopic === topic.id" :error="errorTopic === topic.id" @toggle="toggle(topic.id)"
        @intent="preloadKnowledgePlayer(topic.id)" @play="play(topic.id, $event)"
      />
    </div>
    <KnowledgePlayer v-if="open && isKnowledgeLesson(selected)" v-model:open="open" :topic="selected" :return-focus="trigger" />
    <BillingDemo v-else-if="open && (selected === 'traffic' || selected === 'hourly')" v-model:open="open" :mode="selected" :return-focus="trigger" />
    <RoutingDemo v-else-if="open && selected === 'routing'" v-model:open="open" :return-focus="trigger" />
  </div>
</template>

<style scoped>
.page--knowledgebase { display: grid; gap: 1.25rem; max-width: 56rem; }
.knowledge-page__header { display: block; margin: 0; }
.knowledge-page__header h1 { margin: 0; }
.knowledge-page__header p { max-width: 65ch; margin: .55rem 0 0; line-height: 1.55; }
.knowledge-page__topics { border-top: 1px solid var(--line); }
</style>
