export interface CodeSpan {
  text: string
  color?: string
}

export interface ChoiceOption<T extends string = string> {
  value: T
  label: string
  disabled?: boolean
}

export interface PickOption extends ChoiceOption {
  /** Optional trailing count rendered in meta type, e.g. a result count. */
  count?: number
}

export interface NavigationItem {
  value: string
  label: string
  href?: string
}

export interface SidebarItem extends NavigationItem {
  children?: SidebarItem[]
}

export interface SidebarGroup {
  label?: string
  items: SidebarItem[]
}

export interface SidebarLinkProps {
  'class': string
  'href': string
  'aria-current': 'page' | 'location' | undefined
  'onClick': (event: MouseEvent) => void
}

/** Match a sidebar item to the active one. Receives the item; `isGroup` marks a parent whose own link renders the group entry. */
export type SidebarCurrent = (item: SidebarItem) => 'page' | 'location' | false | undefined

export interface NavigationLinkProps extends Omit<SidebarLinkProps, 'aria-current'> {
  'aria-current': 'page' | 'location' | undefined
}

export type BreadcrumbLinkProps = Omit<NavigationLinkProps, 'onClick'>

export interface PaginationControlProps {
  'class': string
  'type'?: 'button'
  'href'?: string
  'disabled'?: boolean
  'aria-disabled'?: true
  'aria-label': string
  'aria-current'?: 'page'
  'onClick': (event: MouseEvent) => void
}

export interface CollapsibleTriggerProps {
  'id': string
  'type': 'button'
  'class': string
  'disabled': boolean
  'aria-expanded': boolean
  'aria-controls': string
  'onClick': (event?: Event) => void
}

export interface FieldControlProps {
  'id': string
  'required': boolean
  'aria-labelledby': string
  'aria-describedby': string | undefined
  'aria-invalid': true | undefined
  'aria-required': true | undefined
}

/** Gregorian range. An empty string means that end is unset. */
export interface DateRangeValue {
  start: string
  end: string
}

export interface TableColumn<T extends object = Record<string, unknown>> {
  key: keyof T & string
  label: string
  align?: 'start' | 'center' | 'end'
}

export interface MenuItem {
  value: string
  label: string
  disabled?: boolean
  separatorBefore?: boolean
  children?: MenuItem[]
}
