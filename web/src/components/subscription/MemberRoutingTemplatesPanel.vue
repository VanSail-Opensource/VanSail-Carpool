<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { ApiError } from '@/api/http'
import { xnodeMemberApi, type MemberRoutingTemplateResult, type RoutingChoice, type RoutingTemplate } from '@/api/xnodeMember'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { localizedError, useI18n } from '@/i18n'
import { notifyHaptic } from '@/utils/telegramHaptics'
import MemberRoutingTemplateModal from './MemberRoutingTemplateModal.vue'

const props = defineProps<{
  templates: RoutingTemplate[]
  choices: RoutingChoice[]
  revision: number
  disabled?: boolean
}>()

const emit = defineEmits<{ changed: [result: MemberRoutingTemplateResult] }>()
const { t } = useI18n()

const customTemplates = computed(() => props.templates.filter(item => item.scope === 'member'))
const inUseIds = computed(() => new Set(props.choices.map(choice => choice.templateId)))
const expanded = shallowRef(false)
const modalOpen = shallowRef(false)
const editing = shallowRef<RoutingTemplate | null>(null)
const pendingDelete = shallowRef<RoutingTemplate | null>(null)
const deleting = shallowRef(false)
const deleteError = shallowRef<string | null>(null)

function openCreate() {
  editing.value = null
  modalOpen.value = true
}

function openEdit(item: RoutingTemplate) {
  editing.value = item
  modalOpen.value = true
}

function promptDelete(item: RoutingTemplate) {
  deleteError.value = null
  pendingDelete.value = item
}

function handleSaved(result: MemberRoutingTemplateResult) {
  expanded.value = true
  emit('changed', result)
}

async function confirmDelete() {
  const target = pendingDelete.value
  if (!target || deleting.value) return
  deleting.value = true
  deleteError.value = null
  try {
    const result = await xnodeMemberApi.deleteRoutingTemplate(target.id, props.revision)
    notifyHaptic('success')
    pendingDelete.value = null
    emit('changed', result)
  } catch (caught) {
    notifyHaptic('error')
    if (caught instanceof ApiError && caught.code === 'ROUTING_TEMPLATE_IN_USE') {
      deleteError.value = t('managedRouting.myTemplates.inUseError')
    } else if (caught instanceof ApiError && caught.code === 'XNODE_CONFLICT') {
      deleteError.value = t('managedRouting.myTemplates.conflict')
    } else {
      deleteError.value = localizedError(caught, 'managedRouting.myTemplates.deleteFailed')
    }
  } finally {
    deleting.value = false
  }
}

function summaryChips(item: RoutingTemplate): string[] {
  const chips: string[] = []
  if (item.match.domain?.length) chips.push(t('managedRouting.myTemplates.domainCount', { count: item.match.domain.length }))
  if (item.match.ip?.length) chips.push(t('managedRouting.myTemplates.ipCount', { count: item.match.ip.length }))
  if (item.match.port) chips.push(item.match.port)
  if (item.match.network?.length) chips.push(item.match.network.join('/').toUpperCase())
  if (item.match.protocol?.length) chips.push(item.match.protocol.join('/').toUpperCase())
  return chips
}
</script>

<template>
  <section class="route-templates-panel">
    <div class="route-templates-panel__head">
      <div class="route-templates-panel__title">
        <UButton type="button" color="neutral" variant="ghost" size="sm" :icon="expanded ? 'i-ph-caret-down' : 'i-ph-caret-right'" :aria-expanded="expanded" :label="t('managedRouting.myTemplates.title')" data-haptic="navigate" @click="expanded = !expanded" />
        <span class="route-templates-panel__quota">{{ t('managedRouting.myTemplates.quota', { count: customTemplates.length, limit: 32 }) }}</span>
      </div>
      <UButton type="button" color="neutral" variant="soft" size="sm" icon="i-ph-plus" :label="t('managedRouting.addTemplate')" :disabled="disabled || customTemplates.length >= 32" data-haptic="open" @click="openCreate" />
    </div>
    <div v-if="expanded" class="route-templates-panel__body">
      <p v-if="!customTemplates.length" class="route-templates-panel__empty">{{ t('managedRouting.myTemplates.empty') }}</p>
      <ul v-else class="route-templates-list">
        <li v-for="item in customTemplates" :key="item.id" class="route-templates-row">
          <div class="route-templates-row__info">
            <div class="route-templates-row__name">
              <strong>{{ item.name }}</strong>
              <UBadge v-if="inUseIds.has(item.id)" color="primary" variant="soft" size="sm" :label="t('managedRouting.myTemplates.inUse')" />
            </div>
            <div class="route-templates-row__chips">
              <span v-for="chip in summaryChips(item)" :key="chip" class="route-templates-chip">{{ chip }}</span>
            </div>
          </div>
          <div class="route-templates-row__actions">
            <UButton type="button" color="neutral" variant="ghost" size="sm" icon="i-ph-pencil-simple" :aria-label="t('managedRouting.myTemplates.editAction', { name: item.name })" :disabled="disabled" data-haptic="open" @click="openEdit(item)" />
            <UButton type="button" color="error" variant="ghost" size="sm" icon="i-ph-trash" :aria-label="t('managedRouting.myTemplates.deleteAction', { name: item.name })" :disabled="disabled" data-haptic="destructive" @click="promptDelete(item)" />
          </div>
        </li>
      </ul>
    </div>
    <MemberRoutingTemplateModal v-model:open="modalOpen" :revision="revision" :editing="editing" @saved="handleSaved" />
    <ConfirmDialog
      :open="Boolean(pendingDelete)"
      :title="t('managedRouting.myTemplates.deleteTitle', { name: pendingDelete?.name ?? '' })"
      :description="inUseIds.has(pendingDelete?.id ?? '') ? t('managedRouting.myTemplates.inUseError') : t('managedRouting.myTemplates.deleteBody')"
      :confirm-label="t('common.delete')"
      :busy="deleting"
      :error="deleteError"
      danger
      @update:open="!$event && (pendingDelete = null)"
      @confirm="confirmDelete"
    />
  </section>
</template>

<style scoped>
.route-templates-panel { display: grid; gap: .65rem; padding: .85rem .95rem; border: 1px solid var(--line); border-radius: var(--radius-panel); background: var(--surface); }
.route-templates-panel__head { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .5rem; }
.route-templates-panel__title { display: inline-flex; align-items: center; gap: .5rem; min-width: 0; }
.route-templates-panel__quota { font-family: var(--font-mono); font-size: .75rem; color: var(--text-muted); font-variant-numeric: tabular-nums; }
.route-templates-panel__body { display: grid; gap: .6rem; padding-top: .5rem; border-top: 1px solid var(--line); }
.route-templates-panel__empty { margin: 0; font-size: .82rem; color: var(--text-muted); }
.route-templates-list { list-style: none; margin: 0; padding: 0; display: grid; gap: .55rem; }
.route-templates-row { display: flex; align-items: center; justify-content: space-between; gap: .75rem; padding: .65rem .75rem; border: 1px solid var(--line); border-radius: var(--radius-inner, var(--radius-control)); background: var(--surface-raised); }
.route-templates-row__info { display: grid; gap: .3rem; min-width: 0; }
.route-templates-row__name { display: flex; flex-wrap: wrap; align-items: center; gap: .4rem; }
.route-templates-row__name strong { font-size: .88rem; font-weight: 600; color: var(--text); }
.route-templates-row__chips { display: flex; flex-wrap: wrap; gap: .35rem; }
.route-templates-chip { padding: .12rem .45rem; border-radius: var(--radius-chip, 8px); border: 1px solid var(--line); background: var(--surface); color: var(--text-muted); font-family: var(--font-mono); font-size: .75rem; }
.route-templates-row__actions { display: inline-flex; align-items: center; gap: .15rem; flex: none; }
</style>
