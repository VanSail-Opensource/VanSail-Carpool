import { onScopeDispose, shallowRef, watch, type Ref } from 'vue'

import { selectedPreviewIndex, settlingStepCount, type DrawPresenterProps } from '../selection'
import { useMotionPreferences } from '@/composables/useMotionPreferences'
import { usePreview } from './usePreview'

export function useSelectionTicker(
  props: DrawPresenterProps,
  _scope: Readonly<Ref<HTMLElement | null>>,
  started: () => void,
  finished: () => void,
) {
  const visible = usePreview(props)
  const { reducedMotion } = useMotionPreferences()
  const active = shallowRef(-1)
  const running = shallowRef(false)
  let cursor = 0
  let frame = 0
  let settling = false
  let disposed = false
  let lastTime = 0

  function stopFrame(): void {
    if (frame) {
      globalThis.cancelAnimationFrame(frame)
      frame = 0
    }
  }

  function updateIndex(): void {
    active.value = Math.floor(cursor) % Math.max(visible.value.length, 1)
  }

  function settle(): void {
    if (settling) return
    settling = true
    stopFrame()
    if (reducedMotion.value) { finished(); return }
    const target = selectedPreviewIndex(visible.value, props.result)
    if (target < 0) { finished(); return }
    const startVal = Math.floor(cursor)
    const steps = settlingStepCount(startVal, target, visible.value.length)
    const begin = globalThis.performance.now()
    const duration = 2100
    const step = (now: number) => {
      if (disposed) return
      const t = Math.min(1, Math.max(0, (now - begin) / duration))
      const eased = 1 - Math.pow(1 - t, 3)
      cursor = startVal + steps * eased
      updateIndex()
      if (t < 1) frame = globalThis.requestAnimationFrame(step)
      else { frame = 0; finished() }
    }
    frame = globalThis.requestAnimationFrame(step)
  }

  function start(): void {
    if (running.value || disposed) return
    running.value = true
    active.value = 0
    started()
    if (props.result) { settle(); return }
    if (reducedMotion.value) return
    lastTime = globalThis.performance.now()
    const speed = 8 / 1350
    const tick = (now: number) => {
      if (disposed || settling) return
      cursor += (now - lastTime) * speed
      lastTime = now
      updateIndex()
      frame = globalThis.requestAnimationFrame(tick)
    }
    frame = globalThis.requestAnimationFrame(tick)
  }

  watch(() => props.result, (value) => { if (value && running.value) settle() })
  watch(reducedMotion, (value) => { if (value) stopFrame() })
  onScopeDispose(() => { disposed = true; stopFrame() })
  return { visible, active, running, start }
}
