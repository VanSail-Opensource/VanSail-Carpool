<script setup lang="ts">
import { computed, shallowRef } from 'vue'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useTelegramBackButton } from '@/composables/useTelegramBackButton'
import { useTelegramVerticalSwipeLock } from '@/composables/useTelegramVerticalSwipeLock'
import { useI18n } from '@/i18n'
import { useTicketReveal, type TicketOriginRect } from './useTicketReveal'

export type { TicketOriginRect }

const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{
  originRect?: TicketOriginRect | null
  triggerEl?: globalThis.HTMLElement | null
}>(), { originRect: null, triggerEl: null })

const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const ticketEl = shallowRef<globalThis.HTMLElement | null>(null)
const { revealed, onPointerMove, resetTilt } = useTicketReveal(
  open,
  reducedMotion,
  () => props.originRect,
  ticketEl,
)

useTelegramBackButton(open, () => { open.value = false })
useTelegramVerticalSwipeLock(open)

const modalUi = computed(() => ({
  overlay: ['z-[60]', 'bg-black/80', 'backdrop-blur-sm'].join(' '),
  content: ['z-[61]', 'tg-modal--chromeless', 'divide-y-0', 'p-0', 'overflow-visible'].join(' '),
  header: 'sr-only',
  body: ['p-0', 'overflow-visible'].join(' '),
}))

const pillars = computed(() => [
  { key: 'slaac', icon: 'i-ph-house-line', title: t('dedicatedIp.ticket.slaac.title'), body: t('dedicatedIp.ticket.slaac.body') },
  { key: 'rotation', icon: 'i-ph-arrows-clockwise', title: t('dedicatedIp.ticket.rotation.title'), body: t('dedicatedIp.ticket.rotation.body') },
  { key: 'scope', icon: 'i-ph-shield-check', title: t('dedicatedIp.ticket.scope.title'), body: t('dedicatedIp.ticket.scope.body') },
])

function restoreFocus(event: globalThis.Event): void {
  if (props.triggerEl && props.triggerEl.isConnected) {
    event.preventDefault()
    props.triggerEl.focus({ preventScroll: true })
  }
}
</script>

<template>
  <UModal v-model:open="open" :title="t('dedicatedIp.ticket.title')" :description="t('dedicatedIp.ticket.subtitle')" :transition="false" :close="false" :content="{ onCloseAutoFocus: restoreFocus }" :ui="modalUi">
    <template #body>
      <div class="golden-ticket-stage" :class="{ 'golden-ticket-stage--ready': revealed, 'golden-ticket-stage--reduced': reducedMotion }">
        <span class="golden-ticket-stage__aura" aria-hidden="true" />
        <article
          ref="ticketEl"
          class="golden-ticket"
          @pointermove="onPointerMove"
          @pointerleave="resetTilt"
        >
          <span class="golden-ticket__foil" aria-hidden="true" />
          <span class="golden-ticket__sheen" aria-hidden="true" />
          <div class="golden-ticket__scroll">
            <div class="golden-ticket__inner">
              <header class="golden-ticket__head">
                <div class="golden-ticket__brand">
                  <span class="golden-ticket__eyebrow">
                    <UIcon name="i-ph-sketch-logo-duotone" class="golden-ticket__emblem" aria-hidden="true" />
                    <span>{{ t('dedicatedIp.ticket.eyebrow') }}</span>
                  </span>
                  <h3>{{ t('dedicatedIp.ticket.title') }}</h3>
                  <p>{{ t('dedicatedIp.ticket.subtitle') }}</p>
                </div>
                <UButton color="neutral" variant="ghost" size="sm" icon="i-ph-x-bold" class="golden-ticket__close" :aria-label="t('common.close')" data-haptic="dismiss" @click="open = false" />
              </header>

              <div class="golden-ticket__diagram" role="group" :aria-label="t('dedicatedIp.ticket.diagramLabel')">
                <div class="golden-ticket__node golden-ticket__node--device">
                  <UIcon name="i-ph-device-mobile" aria-hidden="true" />
                  <span>{{ t('dedicatedIp.ticket.diagramDevice') }}</span>
                </div>
                <svg class="golden-ticket__lanes golden-ticket__lanes--wide" viewBox="0 0 64 56" aria-hidden="true">
                  <path d="M2 28 C 22 28, 28 12, 62 12" class="lane-v6" />
                  <path d="M2 28 C 22 28, 28 44, 62 44" class="lane-v4" />
                </svg>
                <svg class="golden-ticket__lanes golden-ticket__lanes--stack" viewBox="0 0 180 26" aria-hidden="true">
                  <path d="M90 2 C 90 14, 46 10, 46 24" class="lane-v6" />
                  <path d="M90 2 C 90 14, 134 10, 134 24" class="lane-v4" />
                </svg>
                <div class="golden-ticket__exits">
                  <div class="golden-ticket__exit golden-ticket__exit--v6">
                    <strong>{{ t('dedicatedIp.ticket.diagramIpv6Title') }}</strong>
                    <span>{{ t('dedicatedIp.ticket.diagramIpv6Hint') }}</span>
                  </div>
                  <div class="golden-ticket__exit golden-ticket__exit--v4">
                    <strong>{{ t('dedicatedIp.ticket.diagramIpv4Title') }}</strong>
                    <span>{{ t('dedicatedIp.ticket.diagramIpv4Hint') }}</span>
                  </div>
                </div>
              </div>

              <div class="golden-ticket__perforation" aria-hidden="true" />
              <ul class="golden-ticket__pillars">
                <li v-for="(item, index) in pillars" :key="item.key" class="golden-ticket__pillar" :style="{ '--stagger': `${index * 60}ms` }">
                  <span class="golden-ticket__crest" aria-hidden="true"><UIcon :name="item.icon" /></span>
                  <div class="golden-ticket__copy">
                    <strong>{{ item.title }}</strong>
                    <p>{{ item.body }}</p>
                  </div>
                </li>
              </ul>
              <footer class="golden-ticket__foot">
                <UButton color="neutral" variant="soft" size="sm" class="golden-ticket__done" :label="t('common.close')" data-haptic="dismiss" @click="open = false" />
              </footer>
            </div>
          </div>
        </article>
      </div>
    </template>
  </UModal>
</template>

<style scoped>
.golden-ticket-stage { position: relative; display: grid; place-items: center; width: 100%; max-width: 100%; perspective: 900px; opacity: 0; }
.golden-ticket-stage--ready { opacity: 1; transition: opacity 160ms ease-out; }
.golden-ticket-stage__aura { position: absolute; inset: -1rem -0.65rem; border-radius: 1.65rem; pointer-events: none; opacity: 0; background: radial-gradient(75% 65% at 50% 48%, rgb(232 200 130 / 0.28), rgb(200 157 76 / 0.08) 54%, transparent 78%); transform: scale(0.92); }
.golden-ticket { position: relative; display: flex; flex-direction: column; width: 100%; max-height: calc(var(--tg-viewport-stable-height, 100dvh) - var(--shell-safe-top, var(--app-safe-top, 0px)) - var(--app-safe-bottom, 0px) - 2rem); overflow: hidden; border-radius: var(--radius-panel, 20px); border: 1px solid rgb(232 200 130 / 0.56); background: radial-gradient(115% 88% at 14% 0%, rgb(255 224 146 / 0.16), transparent 56%), radial-gradient(90% 70% at 88% 100%, rgb(200 157 76 / 0.12), transparent 58%), linear-gradient(150deg, #1b150c 0%, #100c08 52%, #19130b 100%); box-shadow: 0 28px 80px -16px rgb(0 0 0 / 0.84), 0 0 42px -12px rgb(232 200 130 / 0.28), inset 0 1px 0 rgb(255 246 214 / 0.34); color: #f7eedb; transform: rotateX(var(--tilt-x, 0deg)) rotateY(var(--tilt-y, 0deg)); transition: transform 180ms var(--ease-out); }
.golden-ticket__foil { position: absolute; inset: 0; pointer-events: none; z-index: 1; opacity: 0.72; background: radial-gradient(240px circle at var(--foil-x, 50%) var(--foil-y, 30%), rgb(255 236 178 / 0.14), transparent 72%); }
.golden-ticket__sheen { position: absolute; inset-block: -15%; inset-inline-start: 0; width: 46%; pointer-events: none; z-index: 2; opacity: 0; background: linear-gradient(108deg, transparent 0%, rgb(255 232 162 / 0.08) 36%, rgb(255 248 216 / 0.4) 50%, rgb(232 200 130 / 0.1) 64%, transparent 100%); transform: translateX(-160%) skewX(-20deg); }
.golden-ticket__scroll { position: relative; z-index: 3; overflow-x: hidden; overflow-y: auto; overscroll-behavior: contain; min-height: 0; scrollbar-width: thin; scrollbar-color: rgb(232 200 130 / 0.42) transparent; }
.golden-ticket__inner { padding: 1.05rem 1.15rem; display: grid; gap: 0.78rem; }
.golden-ticket__head { display: flex; justify-content: space-between; align-items: flex-start; gap: 0.6rem; }
.golden-ticket__brand { display: grid; gap: 0.26rem; min-width: 0; flex: 1 1 auto; }
.golden-ticket__eyebrow { display: inline-flex; align-items: center; gap: 0.35rem; font-size: 0.72rem; font-weight: 700; letter-spacing: 0.09em; text-transform: uppercase; color: #f2cf80; }
.golden-ticket__emblem { font-size: 1.05rem; color: #ffe59e; filter: drop-shadow(0 0 8px rgb(246 206 112 / 0.52)); }
.golden-ticket__head h3 { margin: 0; font-size: 1.12rem; font-weight: 700; letter-spacing: -0.02em; color: #fff7e4; text-wrap: balance; }
.golden-ticket__head p { margin: 0; font-size: 0.82rem; line-height: 1.46; color: rgb(238 224 194 / 0.86); }
.golden-ticket__close { flex: none; color: #f2cf80; }
.golden-ticket__diagram { display: grid; grid-template-columns: auto 2.8rem minmax(0, 1fr); align-items: center; gap: 0.35rem; padding: 0.68rem 0.78rem; border-radius: var(--radius-inner, 12px); border: 1px solid rgb(232 200 130 / 0.24); background: rgb(255 232 172 / 0.05); }
.golden-ticket__node { display: inline-flex; align-items: center; justify-content: center; gap: 0.32rem; padding: 0.42rem 0.62rem; border-radius: var(--radius-chip, 8px); border: 1px solid rgb(232 200 130 / 0.32); background: rgb(18 14 9 / 0.85); color: #f7e4b2; font-size: 0.75rem; font-weight: 600; white-space: nowrap; }
.golden-ticket__lanes--wide { width: 100%; height: 3.4rem; overflow: visible; }
.golden-ticket__lanes--stack { display: none; width: 100%; height: 1.6rem; overflow: visible; }
.lane-v6 { fill: none; stroke: #f2cf80; stroke-width: 2.2; stroke-linecap: round; }
.lane-v4 { fill: none; stroke: rgb(168 184 200 / 0.55); stroke-width: 1.8; stroke-dasharray: 4 3; stroke-linecap: round; }
.golden-ticket__exits { display: grid; gap: 0.4rem; min-width: 0; }
.golden-ticket__exit { display: grid; gap: 0.08rem; min-width: 0; padding: 0.38rem 0.58rem; border-radius: var(--radius-chip, 8px); border: 1px solid transparent; }
.golden-ticket__exit strong { font-size: 0.76rem; font-weight: 650; }
.golden-ticket__exit span { font-size: 0.72rem; color: rgb(234 220 192 / 0.78); }
.golden-ticket__exit--v6 { border-color: rgb(232 200 130 / 0.44); background: rgb(232 200 130 / 0.14); color: #fff2cc; }
.golden-ticket__exit--v4 { border-color: rgb(168 184 200 / 0.24); background: rgb(255 255 255 / 0.03); color: #d0dce8; }
.golden-ticket__perforation { position: relative; height: 1px; margin-inline: -1.15rem; border-top: 1px dashed rgb(232 200 130 / 0.32); }
.golden-ticket__pillars { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.62rem; }
.golden-ticket__pillar { display: grid; grid-template-columns: auto minmax(0, 1fr); gap: 0.7rem; align-items: flex-start; }
.golden-ticket__crest { display: grid; place-items: center; width: 1.95rem; height: 1.95rem; flex: none; border-radius: var(--radius-chip, 8px); border: 1px solid rgb(232 200 130 / 0.36); background: linear-gradient(145deg, rgb(246 206 112 / 0.22), rgb(164 114 34 / 0.08)); color: #f6da93; font-size: 0.98rem; }
.golden-ticket__copy { min-width: 0; }
.golden-ticket__copy strong { display: block; font-size: 0.84rem; font-weight: 600; color: #fdf1d4; }
.golden-ticket__copy p { margin: 0.14rem 0 0; font-size: 0.77rem; line-height: 1.46; color: rgb(232 216 184 / 0.82); }
.golden-ticket__foot { display: flex; justify-content: flex-end; padding-top: 0.55rem; border-top: 1px solid rgb(232 200 130 / 0.18); }
.golden-ticket__done { color: #ffe7ad; background: rgb(232 200 130 / 0.16); border: 1px solid rgb(232 200 130 / 0.38); }
@media (max-width: 480px) {
  .golden-ticket-stage__aura { inset: -0.5rem -0.25rem; }
  .golden-ticket__inner { padding: 0.92rem 0.95rem; gap: 0.68rem; }
  .golden-ticket__perforation { margin-inline: -0.95rem; }
  .golden-ticket__head h3 { font-size: 1.04rem; }
  .golden-ticket__head p { font-size: 0.79rem; }
  .golden-ticket__diagram { grid-template-columns: minmax(0, 1fr); justify-items: center; gap: 0.18rem; padding: 0.62rem; }
  .golden-ticket__lanes--wide { display: none; }
  .golden-ticket__lanes--stack { display: block; }
  .golden-ticket__exits { width: 100%; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 0.42rem; }
  .golden-ticket__exit { text-align: center; padding: 0.4rem 0.42rem; }
  .golden-ticket__foot { justify-content: stretch; }
  .golden-ticket__done { width: 100%; justify-content: center; }
}
@media (prefers-reduced-motion: no-preference) {
  .golden-ticket-stage--ready:not(.golden-ticket-stage--reduced) .golden-ticket-stage__aura { animation: ticket-aura-in 640ms cubic-bezier(0.22, 1, 0.36, 1) 120ms both; }
  .golden-ticket-stage--ready:not(.golden-ticket-stage--reduced) .golden-ticket__sheen { animation: ticket-sheen-sweep 680ms cubic-bezier(0.16, 1, 0.3, 1) 220ms both; }
  .golden-ticket-stage--ready:not(.golden-ticket-stage--reduced) .golden-ticket__pillar { animation: ticket-pillar-in 300ms cubic-bezier(0.16, 1, 0.3, 1) calc(190ms + var(--stagger, 0ms)) both; }
}
@media (prefers-reduced-motion: reduce) {
  .golden-ticket { transform: none; transition: none; }
  .golden-ticket__foil, .golden-ticket__sheen { display: none; }
}
@keyframes ticket-aura-in { 0% { opacity: 0; transform: scale(0.84); } 60% { opacity: 1; transform: scale(1.02); } 100% { opacity: 0.82; transform: scale(1); } }
@keyframes ticket-sheen-sweep { 0% { opacity: 0; transform: translateX(-160%) skewX(-20deg); } 20% { opacity: 1; } 100% { opacity: 0; transform: translateX(300%) skewX(-20deg); } }
@keyframes ticket-pillar-in { from { opacity: 0; transform: translateY(6px); } to { opacity: 1; transform: none; } }
</style>
