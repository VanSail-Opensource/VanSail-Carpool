import { nextTick, onScopeDispose, shallowRef, watch, type Ref } from 'vue'
import { startTelegramOrientation } from '@/utils/telegramCapabilities'

export interface TicketOriginRect {
  left: number
  top: number
  width: number
  height: number
}

function clamp(value: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, value))
}

export function useTicketReveal(
  open: Readonly<Ref<boolean>>,
  reducedMotion: Readonly<Ref<boolean>>,
  originRect: () => TicketOriginRect | null | undefined,
  ticketEl: Ref<globalThis.HTMLElement | null>,
) {
  const revealed = shallowRef(false)
  let activeAnimation: globalThis.Animation | undefined
  let stopOrientation: (() => void) | undefined

  function applyStyle(rx: number, ry: number, fx: number, fy: number): void {
    const el = ticketEl.value
    if (!el) return
    el.style.setProperty('--tilt-x', `${rx}deg`)
    el.style.setProperty('--tilt-y', `${ry}deg`)
    el.style.setProperty('--foil-x', `${fx}%`)
    el.style.setProperty('--foil-y', `${fy}%`)
  }

  function resetTilt(): void {
    applyStyle(0, 0, 50, 30)
  }

  function stopSensors(): void {
    stopOrientation?.()
    stopOrientation = undefined
  }

  function onPointerMove(event: globalThis.PointerEvent): void {
    if (reducedMotion.value || event.pointerType !== 'mouse') return
    const el = ticketEl.value
    if (!el) return
    const rect = el.getBoundingClientRect()
    if (rect.width <= 0 || rect.height <= 0) return
    const nx = clamp((event.clientX - rect.left) / rect.width, 0, 1)
    const ny = clamp((event.clientY - rect.top) / rect.height, 0, 1)
    const rx = Number(((0.5 - ny) * 9).toFixed(2))
    const ry = Number(((nx - 0.5) * 9).toFixed(2))
    applyStyle(rx, ry, Math.round(nx * 100), Math.round(ny * 100))
  }

  watch(open, async (value) => {
    activeAnimation?.cancel()
    activeAnimation = undefined
    stopSensors()
    resetTilt()
    if (!value) {
      revealed.value = false
      return
    }
    revealed.value = false
    await nextTick()
    await new Promise<void>((resolve) => globalThis.requestAnimationFrame(() => resolve()))
    const el = ticketEl.value
    if (!el || !open.value) return
    resetTilt()
    revealed.value = true
    if (reducedMotion.value) return

    const origin = originRect()
    if (origin && typeof el.animate === 'function') {
      const target = el.getBoundingClientRect()
      const dx = (origin.left + origin.width / 2) - (target.left + target.width / 2)
      const dy = (origin.top + origin.height / 2) - (target.top + target.height / 2)
      const scale = clamp(origin.width / Math.max(target.width, 1), 0.28, 0.65)
      const anim = el.animate([
        { transform: `translate3d(${dx}px,${dy}px,0) scale(${scale})`, opacity: 0.72 },
        { transform: 'translate3d(0,0,0) scale(1.015)', opacity: 1, offset: 0.72 },
        { transform: 'translate3d(0,0,0) scale(1)', opacity: 1 },
      ], { duration: 480, easing: 'cubic-bezier(0.16,1,0.3,1)', fill: 'both' })
      activeAnimation = anim
      void anim.finished.then(() => {
        if (activeAnimation === anim) {
          anim.cancel()
          activeAnimation = undefined
        }
      }).catch(() => undefined)
    }

    stopOrientation = startTelegramOrientation(({ beta, gamma }) => {
      if (!open.value || reducedMotion.value) return
      const rx = Number(clamp(((beta - 0.7) / 0.8) * 4.5, -4.5, 4.5).toFixed(2))
      const ry = Number(clamp((gamma / 0.8) * 4.5, -4.5, 4.5).toFixed(2))
      applyStyle(rx, ry, Math.round(50 + ry * 6), Math.round(40 - rx * 6))
    })
  })

  onScopeDispose(() => {
    activeAnimation?.cancel()
    stopSensors()
  })

  return { revealed, onPointerMove, resetTilt }
}
