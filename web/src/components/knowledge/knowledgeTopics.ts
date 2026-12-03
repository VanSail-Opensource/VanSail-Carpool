import type { KnowledgeLesson } from './knowledgeLessonChapters'

export type KnowledgeTopicId = KnowledgeLesson | 'hourly' | 'traffic' | 'routing'
export interface KnowledgeTopic { id: KnowledgeTopicId; icon: string }

export const guideIntervals = { hourly: 3200, traffic: 3200, routing: 3200 } as const

export const knowledgeTopics: readonly KnowledgeTopic[] = [
  { id: 'subscription', icon: 'i-ph-rocket-launch-bold' },
  { id: 'networks', icon: 'i-ph-path-bold' },
  { id: 'payment', icon: 'i-ph-currency-circle-dollar-bold' },
  { id: 'sharing', icon: 'i-ph-users-three-bold' },
  { id: 'rules', icon: 'i-ph-shield-check-bold' },
  { id: 'why', icon: 'i-ph-sparkle-bold' },
  { id: 'hourly', icon: 'i-ph-clock-bold' },
  { id: 'traffic', icon: 'i-ph-arrows-down-up-bold' },
  { id: 'routing', icon: 'i-ph-git-branch-bold' },
]

export function isKnowledgeLesson(id: KnowledgeTopicId): id is KnowledgeLesson {
  return id !== 'hourly' && id !== 'traffic' && id !== 'routing'
}
