import { useLocalePath } from '#imports'

const EXTERNAL = /^[a-z][a-z\d+.-]*:/i

export function useSiteLink(): (to: string) => string {
  const localePath = useLocalePath()
  return to => {
    if (EXTERNAL.test(to)) return to
    const [path = '/', hash] = to.split('#')
    const resolved = localePath(path || '/')
    return hash ? `${resolved}#${hash}` : resolved
  }
}
