import type { MaybeRefOrGetter } from 'vue'
import { computed, toValue } from 'vue'

/**
 * Resolve where an overlay should teleport. Overlay content carries its own
 * `.ui` class, so `--ui-*` tokens are self-contained — the default resolves to
 * the document body so the popper positions against the viewport, not against a
 * (possibly transformed) `.ui` ancestor. Pass `portalTo` to nest elsewhere.
 */
export function usePortalTarget(source: MaybeRefOrGetter<HTMLElement | null>) {
  return computed(() => {
    const element = toValue(source)
    if (element) return element.ownerDocument.body
    // On the client the body exists before the component mounts. Resolving it late made
    // the portal switch from disabled to enabled on the first open, and a panel that
    // mounts inline and then moves to the body never gets positioned.
    return typeof document === 'undefined' ? undefined : document.body
  })
}
