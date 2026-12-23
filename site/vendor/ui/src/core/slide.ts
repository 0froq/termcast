export interface SlideBox {
  left: number
  top: number
  width: number
  height: number
}

/** How long the rule takes to stretch onto the next mark and settle. */
export const SLIDE_MS = 640

function frame(box: SlideBox, offset: number, easing: string): Keyframe {
  return {
    left: `${box.left}px`,
    top: `${box.top}px`,
    width: `${box.width}px`,
    height: `${box.height}px`,
    offset,
    easing,
  }
}

/**
 * Stretch across both marks, then settle on the next one.
 * A column stretches in height. The cross-axis size stays the destination's.
 */
export function slideFrames(
  start: SlideBox,
  end: SlideBox,
  orientation: 'horizontal' | 'vertical',
): Keyframe[] {
  const span: SlideBox =
    orientation === 'vertical'
      ? {
          left: end.left,
          top: Math.min(start.top, end.top),
          width: end.width,
          height:
            Math.max(start.top + start.height, end.top + end.height) - Math.min(start.top, end.top),
        }
      : {
          left: Math.min(start.left, end.left),
          top: end.top,
          width:
            Math.max(start.left + start.width, end.left + end.width) -
            Math.min(start.left, end.left),
          height: end.height,
        }
  return [
    frame(start, 0, 'cubic-bezier(0.5, 0, 0.75, 0)'),
    frame(span, 0.46, 'cubic-bezier(0.16, 1, 0.3, 1)'),
    frame(end, 1, 'cubic-bezier(0.7, 0, 0.84, 0)'),
  ]
}
