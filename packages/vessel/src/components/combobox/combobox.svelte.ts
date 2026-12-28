import { createContext } from "svelte"
import { SvelteMap } from "svelte/reactivity"

export interface ComboboxItemRecord {
  id: string
  value: string
  label: string
  keywords: readonly string[]
  disabled: boolean
}

export interface ComboboxRootStateOptions {
  readonly id: () => string
  readonly value: () => string
  readonly setValue: (next: string) => void
  readonly open: () => boolean
  readonly onValueChange?: (value: string) => void
}

export class ComboboxRootState {
  private readonly options: ComboboxRootStateOptions
  private readonly items = new SvelteMap<string, ComboboxItemRecord>()

  query = $state("")
  activeItemId = $state<string | undefined>()
  customTriggerId = $state<string>()

  constructor(options: ComboboxRootStateOptions) {
    this.options = options
  }

  get id(): string {
    return this.options.id()
  }

  get triggerId(): string {
    return this.customTriggerId ?? `${this.id}-trigger`
  }

  get inputId(): string {
    return `${this.id}-input`
  }

  get listId(): string {
    return `${this.id}-list`
  }

  get value(): string {
    return this.options.value()
  }

  set value(next: string) {
    this.options.setValue(next)
  }

  get open(): boolean {
    return this.options.open()
  }

  matchesItem = (item: Pick<ComboboxItemRecord, "value" | "label" | "keywords">): boolean => {
    const normalizedQuery = this.query.trim().toLowerCase()
    if (!normalizedQuery) return true
    if (item.label.toLowerCase().includes(normalizedQuery)) return true
    if (item.value.toLowerCase().includes(normalizedQuery)) return true
    return item.keywords.some((keyword) => keyword.toLowerCase().includes(normalizedQuery))
  }

  readonly visibleCount = $derived.by(() => {
    let count = 0
    for (const item of this.items.values()) {
      if (this.matchesItem(item)) count += 1
    }
    return count
  })

  readonly selectedLabel = $derived.by(() => {
    const current = this.value
    if (!current) return ""
    for (const item of this.items.values()) {
      if (item.value === current) return item.label
    }
    return current
  })

  registerItem = (item: ComboboxItemRecord) => {
    this.items.set(item.id, item)
  }

  unregisterItem = (id: string) => {
    this.items.delete(id)
  }

  close = ({ restoreFocus = false }: { restoreFocus?: boolean } = {}) => {
    const popup = document.querySelector<HTMLElement>(`#${CSS.escape(this.id)}`)
    if (popup?.matches(":popover-open")) {
      popup.hidePopover()
    }
    if (restoreFocus) {
      document.querySelector<HTMLElement>(`#${CSS.escape(this.triggerId)}`)?.focus()
    }
  }

  select = (nextValue: string) => {
    this.value = nextValue
    this.options.onValueChange?.(nextValue)
    this.close({ restoreFocus: true })
  }
}

export interface ComboboxItemStateOptions {
  readonly selected: () => boolean
}

export class ComboboxItemState {
  private readonly options: ComboboxItemStateOptions

  constructor(options: ComboboxItemStateOptions) {
    this.options = options
  }

  get selected(): boolean {
    return this.options.selected()
  }
}

export class ComboboxGroupState {
  labelId = $state<string | undefined>()
}

export const [getComboboxContext, setComboboxContext] = createContext<ComboboxRootState>()
export const [getComboboxItemContext, setComboboxItemContext] = createContext<ComboboxItemState>()
export const [getComboboxGroupContext, setComboboxGroupContext] =
  createContext<ComboboxGroupState>()

export const getVisibleEnabledOptions = (container: Element | null): HTMLElement[] => {
  if (!container) return []
  return [
    ...container.querySelectorAll<HTMLElement>(
      '[role="option"]:not([hidden]):not([aria-disabled="true"])',
    ),
  ]
}
