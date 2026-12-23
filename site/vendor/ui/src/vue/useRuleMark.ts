import type { SlideBox } from '../core'
import { prefersReducedMotion, slideFrames, SLIDE_MS } from '../core'
import { onBeforeUnmount, reactive, ref } from 'vue'

/** A box in the mark's offset space: the parent's padding edge, not its border edge. */
export function ruleBox(el: HTMLElement, parent: HTMLElement): SlideBox {
  const origin = parent.getBoundingClientRect()
  const rect = el.getBoundingClientRect()
  return {
    left: rect.left - origin.left - parent.clientLeft,
    top: rect.top - origin.top - parent.clientTop,
    width: rect.width,
    height: rect.height,
  }
}

function same(a: SlideBox, b: SlideBox): boolean {
  return a.left === b.left && a.top === b.top && a.width === b.width && a.height === b.height
}

/** The shared accent rule. `move` snaps when the ends match, motion is reduced, or there is nowhere to land. */
export function useRuleMark() {
  const mark = ref<HTMLElement>()
  const rest = reactive({ x: 0, y: 0, w: 0, h: 0 })
  const placed = ref(false)
  let motion: Animation | undefined

  function read(el: HTMLElement): SlideBox {
    const parent = el.offsetParent
    if (!(parent instanceof HTMLElement)) {
      return {
        left: el.offsetLeft,
        top: el.offsetTop,
        width: el.offsetWidth,
        height: el.offsetHeight,
      }
    }
    return ruleBox(el, parent)
  }

  function settle(box: SlideBox | undefined): void {
    if (!box) {
      placed.value = false
      return
    }
    rest.x = box.left
    rest.y = box.top
    rest.w = box.width
    rest.h = box.height
    placed.value = true
  }

  function move(
    from: SlideBox | undefined,
    to: SlideBox | undefined,
    orientation: 'horizontal' | 'vertical',
  ): void {
    if (!to) {
      motion?.cancel()
      settle(undefined)
      return
    }
    const el = mark.value
    const start = el && motion?.playState === 'running' ? read(el) : from
    motion?.cancel()
    settle(to)
    if (!el || !start || prefersReducedMotion() || same(start, to)) return
    motion = el.animate(slideFrames(start, to, orientation), { duration: SLIDE_MS })
  }

  onBeforeUnmount(() => motion?.cancel())

  return { mark, rest, placed, move }
}
