import { useI18n } from 'vue-i18n'

export function useContentPath(): (path?: string) => string {
  const { locale } = useI18n()
  return (path = '') => `/${locale.value}${path === '/' ? '' : path}`.replace(/\/$/, '')
}
