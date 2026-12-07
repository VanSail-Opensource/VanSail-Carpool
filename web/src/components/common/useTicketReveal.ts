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
  const tiltX = shallowRef(0)
  const tiltY = shallowRef(0)
  const foilX = shallowRef(50)
  const foilY = shallowRef(30)
  let activeAnimation: globalThis.Animation | undefined
  let stopOrientation: (() => void) | undefined

  function resetTilt(): void {
    tiltX.value = 0
    tiltY.value = 0
    foilX.value = 50
    foilY.value = 30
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
    tiltY.value = Number(((nx - 0.5) * 10).toFixed(2))
    tiltX.value = Number(((0.5 - ny) * 10).toFixed(2))
    foilX.value = Math.round(nx * 100)
    foilY.value = Math.round(ny * 100)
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
    revealed.value = true
    if (reducedMotion.value) return

    const origin = originRect()
    if (origin && typeof el.animate === 'function') {
      const target = el.getBoundingClientRect()
      const dx = (origin.left + origin.width / 2) - (target.left + target.width / 2)
      const dy = (origin.top + origin.height / 2) - (target.top + target.height / 2)
      const scale = clamp(origin.width / Math.max(target.width, 1), 0.28, 0.65)
      activeAnimation = el.animate([
        { transform: `translate3d(${dx}px,${dy}px,0) scale(${scale})`, opacity: 0.72 },
        { transform: 'translate3d(0,0,0) scale(1.015)', opacity: 1, offset: 0.72 },
        { transform: 'translate3d(0,0,0) scale(1)', opacity: 1 },
      ], { duration: 520, easing: 'cubic-bezier(0.16,1,0.3,1)', fill: 'both' })
    }

    stopOrientation = startTelegramOrientation(({ beta, gamma }) => {
      if (!open.value || reducedMotion.value) return
      const rx = clamp(((beta - 0.7) / 0.8) * 5, -5, 5)
      const ry = clamp((gamma / 0.8) * 5, -5, 5)
      tiltX.value = Number(rx.toFixed(2))
      tiltY.value = Number(ry.toFixed(2))
      foilX.value = Math.round(50 + ry * 6)
      foilY.value = Math.round(40 - rx * 6)
    })
  })

  onScopeDispose(() => {
    activeAnimation?.cancel()
    stopSensors()
  })

  return { revealed, tiltX, tiltY, foilX, foilY, onPointerMove, resetTilt }
}
