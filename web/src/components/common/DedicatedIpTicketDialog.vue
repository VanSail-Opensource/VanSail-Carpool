<script setup lang="ts">
import { computed, nextTick, onScopeDispose, shallowRef, watch } from 'vue'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { useI18n } from '@/i18n'

export interface TicketOriginRect { left: number; top: number; width: number; height: number }

const open = defineModel<boolean>('open', { required: true })
const props = withDefaults(defineProps<{
  originRect?: TicketOriginRect | null
  triggerEl?: globalThis.HTMLElement | null
}>(), { originRect: null, triggerEl: null })

const { t } = useI18n()
const { reducedMotion } = useMotionPreferences()
const ticketEl = shallowRef<globalThis.HTMLElement | null>(null)
const revealed = shallowRef(false)
let activeAnimation: globalThis.Animation | undefined

const modalUi = computed(() => ({
  overlay: ['bg-black/78', 'backdrop-blur-sm'].join(' '),
  content: ['w-auto', 'max-w-[92vw]', 'sm:max-w-[31rem]', 'bg-transparent', 'border-0', 'shadow-none', 'ring-0', 'p-0', 'overflow-visible'].join(' '),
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

watch(open, async value => {
  activeAnimation?.cancel()
  activeAnimation = undefined
  if (!value) { revealed.value = false; return }
  revealed.value = false
  await nextTick()
  await new Promise<void>(resolve => globalThis.requestAnimationFrame(() => resolve()))
  const el = ticketEl.value
  if (!el || !open.value) return
  revealed.value = true
  if (reducedMotion.value || !props.originRect || typeof el.animate !== 'function') return
  const target = el.getBoundingClientRect()
  const dx = (props.originRect.left + props.originRect.width / 2) - (target.left + target.width / 2)
  const dy = (props.originRect.top + props.originRect.height / 2) - (target.top + target.height / 2)
  const sx = Math.min(Math.max(props.originRect.width / Math.max(target.width, 1), 0.14), 0.48)
  const sy = Math.min(Math.max(props.originRect.height / Math.max(target.height, 1), 0.06), 0.22)
  activeAnimation = el.animate([
    { transform: `translate3d(${dx}px,${dy}px,0) scale(${sx},${sy})`, opacity: 0.94, offset: 0, easing: 'cubic-bezier(0.22,1,0.36,1)' },
    { transform: 'translate3d(0,0,0) scale(0.32,0.13)', opacity: 1, offset: 0.36, easing: 'cubic-bezier(0.16,1,0.3,1)' },
    { transform: 'translate3d(0,0,0) scale(1.03,0.18)', opacity: 1, offset: 0.62, easing: 'cubic-bezier(0.16,1,0.3,1)' },
    { transform: 'translate3d(0,0,0) scale(1,1)', opacity: 1, offset: 1 },
  ], { duration: 680, fill: 'both' })
})

onScopeDispose(() => { activeAnimation?.cancel() })
</script>

<template>
  <UModal v-model:open="open" :title="t('dedicatedIp.ticket.title')" :description="t('dedicatedIp.ticket.subtitle')" :transition="false" :close="false" :content="{ onCloseAutoFocus: restoreFocus }" :ui="modalUi">
    <template #body>
      <div class="golden-ticket-stage" :class="{ 'golden-ticket-stage--ready': revealed, 'golden-ticket-stage--reduced': reducedMotion }">
        <span class="golden-ticket-stage__aura" aria-hidden="true" />
        <article ref="ticketEl" class="golden-ticket">
          <span class="golden-ticket__sheen" aria-hidden="true" />
          <div class="golden-ticket__inner">
            <header class="golden-ticket__head">
              <div class="golden-ticket__brand">
                <span class="golden-ticket__eyebrow">
                  <UIcon name="i-ph-crown-simple" aria-hidden="true" />
                  <span>{{ t('dedicatedIp.ticket.eyebrow') }}</span>
                </span>
                <h3>{{ t('dedicatedIp.ticket.title') }}</h3>
                <p>{{ t('dedicatedIp.ticket.subtitle') }}</p>
              </div>
              <UButton color="neutral" variant="ghost" size="sm" icon="i-ph-x-bold" class="golden-ticket__close" :aria-label="t('common.close')" data-haptic="dismiss" @click="open = false" />
            </header>
            <div class="golden-ticket__specimen">
              <span class="golden-ticket__specimen-label">
                <UIcon name="i-ph-broadcast" aria-hidden="true" />
                <span>{{ t('dedicatedIp.ticket.prefixLabel') }}</span>
              </span>
              <code>{{ 'fd00:e730::/64' }}</code>
            </div>
            <div class="golden-ticket__perforation" aria-hidden="true" />
            <ul class="golden-ticket__pillars">
              <li v-for="item in pillars" :key="item.key" class="golden-ticket__pillar">
                <span class="golden-ticket__crest" aria-hidden="true"><UIcon :name="item.icon" /></span>
                <div class="golden-ticket__copy">
                  <strong>{{ item.title }}</strong>
                  <p>{{ item.body }}</p>
                </div>
              </li>
            </ul>
            <footer class="golden-ticket__foot">
              <p>{{ t('dedicatedIp.ticket.footnote') }}</p>
              <UButton color="neutral" variant="soft" size="sm" class="golden-ticket__done" :label="t('common.close')" data-haptic="dismiss" @click="open = false" />
            </footer>
          </div>
        </article>
      </div>
    </template>
  </UModal>
</template>

<style scoped>
.golden-ticket-stage { position: relative; display: grid; place-items: center; width: min(92vw, 31rem); opacity: 0; }
.golden-ticket-stage--ready { opacity: 1; transition: opacity 150ms ease-out; }
.golden-ticket-stage__aura { position: absolute; inset: -1.5rem -1rem; border-radius: 1.75rem; pointer-events: none; opacity: 0; background: radial-gradient(75% 65% at 50% 48%, rgb(246 206 112 / 0.34), rgb(210 156 54 / 0.1) 52%, transparent 78%); transform: scale(0.88); }
.golden-ticket { position: relative; width: 100%; max-height: 86dvh; overflow-x: hidden; overflow-y: auto; scrollbar-width: thin; scrollbar-color: rgb(240 199 112 / 0.42) transparent; border-radius: 1.1rem; border: 1px solid rgb(240 199 112 / 0.56); background: radial-gradient(115% 88% at 14% 0%, rgb(255 224 146 / 0.17), transparent 56%), radial-gradient(90% 70% at 88% 100%, rgb(224 170 68 / 0.12), transparent 58%), linear-gradient(150deg, #1d160b 0%, #100c07 52%, #1b140a 100%); box-shadow: 0 28px 80px -16px rgb(0 0 0 / 0.82), 0 0 44px -12px rgb(240 199 112 / 0.32), inset 0 1px 0 rgb(255 244 205 / 0.34); color: #f7eedb; }
.golden-ticket::-webkit-scrollbar { width: 5px; }
.golden-ticket::-webkit-scrollbar-thumb { border-radius: 999px; background: rgb(240 199 112 / 0.42); }
.golden-ticket__sheen { position: absolute; inset-block: -20%; inset-inline-start: 0; width: 46%; pointer-events: none; z-index: 2; opacity: 0; background: linear-gradient(108deg, transparent 0%, rgb(255 232 162 / 0.08) 36%, rgb(255 248 216 / 0.44) 50%, rgb(238 190 92 / 0.1) 64%, transparent 100%); transform: translateX(-160%) skewX(-20deg); }
.golden-ticket__inner { position: relative; z-index: 1; padding: 1.05rem 1.2rem; display: grid; gap: 0.72rem; }
.golden-ticket__head { display: flex; justify-content: space-between; align-items: flex-start; gap: 0.75rem; }
.golden-ticket__brand { display: grid; gap: 0.25rem; }
.golden-ticket__eyebrow { display: inline-flex; align-items: center; gap: 0.38rem; font-size: 0.68rem; font-weight: 700; letter-spacing: 0.14em; text-transform: uppercase; color: #f2cf80; }
.golden-ticket__head h3 { margin: 0; font-size: 1.12rem; font-weight: 700; letter-spacing: -0.02em; color: #fff6e0; }
.golden-ticket__head p { margin: 0; font-size: 0.8rem; line-height: 1.44; color: rgb(236 220 188 / 0.82); }
.golden-ticket__close { flex: none; color: #f2cf80; }
.golden-ticket__specimen { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0.5rem; padding: 0.48rem 0.75rem; border-radius: 0.65rem; border: 1px solid rgb(240 199 112 / 0.28); background: rgb(255 224 148 / 0.06); }
.golden-ticket__specimen-label { display: inline-flex; align-items: center; gap: 0.4rem; font-size: 0.74rem; font-weight: 600; color: #ecc97b; }
.golden-ticket__specimen code { font-family: var(--font-mono); font-size: 0.8rem; font-weight: 600; color: #fff1cb; letter-spacing: 0.02em; }
.golden-ticket__perforation { position: relative; height: 1px; margin-inline: -1.2rem; border-top: 1px dashed rgb(240 199 112 / 0.32); }
.golden-ticket__perforation::before, .golden-ticket__perforation::after { content: ''; position: absolute; top: -0.5rem; width: 1rem; height: 1rem; border-radius: 999px; background: #090b10; border: 1px solid rgb(240 199 112 / 0.44); }
.golden-ticket__perforation::before { inset-inline-start: -0.5rem; }
.golden-ticket__perforation::after { inset-inline-end: -0.5rem; }
.golden-ticket__pillars { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.65rem; }
.golden-ticket__pillar { display: grid; grid-template-columns: auto 1fr; gap: 0.75rem; align-items: flex-start; }
.golden-ticket__crest { display: grid; place-items: center; width: 2rem; height: 2rem; border-radius: 0.6rem; border: 1px solid rgb(240 199 112 / 0.36); background: linear-gradient(145deg, rgb(246 206 112 / 0.22), rgb(164 114 34 / 0.08)); color: #f6da93; font-size: 1rem; }
.golden-ticket__copy strong { display: block; font-size: 0.84rem; font-weight: 600; color: #fdf1d4; }
.golden-ticket__copy p { margin: 0.18rem 0 0; font-size: 0.77rem; line-height: 1.48; color: rgb(232 216 184 / 0.78); }
.golden-ticket__foot { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: 0.75rem; padding-top: 0.65rem; border-top: 1px solid rgb(240 199 112 / 0.18); }
.golden-ticket__foot p { margin: 0; flex: 1 1 12rem; font-size: 0.73rem; line-height: 1.4; color: rgb(228 210 176 / 0.66); }
.golden-ticket__done { color: #ffe7ad; background: rgb(240 199 112 / 0.14); border: 1px solid rgb(240 199 112 / 0.34); }
@media (prefers-reduced-motion: no-preference) {
  .golden-ticket-stage--ready:not(.golden-ticket-stage--reduced) .golden-ticket-stage__aura { animation: ticket-aura-in 760ms cubic-bezier(0.22, 1, 0.36, 1) 180ms both; }
  .golden-ticket-stage--ready:not(.golden-ticket-stage--reduced) .golden-ticket__sheen { animation: ticket-sheen-sweep 740ms cubic-bezier(0.16, 1, 0.3, 1) 300ms both; }
  .golden-ticket-stage--ready:not(.golden-ticket-stage--reduced) .golden-ticket__inner { animation: ticket-inner-in 320ms cubic-bezier(0.22, 1, 0.36, 1) 360ms both; }
}
@keyframes ticket-aura-in { 0% { opacity: 0; transform: scale(0.76); } 55% { opacity: 1; transform: scale(1.04); } 100% { opacity: 0.85; transform: scale(1); } }
@keyframes ticket-sheen-sweep { 0% { opacity: 0; transform: translateX(-160%) skewX(-20deg); } 20% { opacity: 1; } 100% { opacity: 0; transform: translateX(300%) skewX(-20deg); } }
@keyframes ticket-inner-in { from { opacity: 0; transform: translateY(8px); } to { opacity: 1; transform: translateY(0); } }
</style>
