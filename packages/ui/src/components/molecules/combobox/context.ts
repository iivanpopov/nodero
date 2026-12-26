import { createContext } from "svelte"

export interface ComboboxItemRecord {
  id: string
  value: string
  label: string
  keywords: readonly string[]
  disabled: boolean
}

export interface ComboboxContext {
  readonly id: string
  readonly triggerId: string
  readonly inputId: string
  readonly listId: string
  value: string
  query: string
  isOpen: boolean
  activeItemId: string | undefined
  readonly visibleCount: number
  readonly selectedLabel: string
  readonly matchesItem: (item: Pick<ComboboxItemRecord, "value" | "label" | "keywords">) => boolean
  registerItem: (item: ComboboxItemRecord) => void
  unregisterItem: (id: string) => void
  select: (value: string) => void
  close: (options?: { restoreFocus?: boolean }) => void
}

export interface ComboboxItemContext {
  readonly isSelected: boolean
}

export const [getComboboxContext, setComboboxContext] = createContext<ComboboxContext>()
export const [getComboboxItemContext, setComboboxItemContext] = createContext<ComboboxItemContext>()

export const getVisibleEnabledOptions = (container: Element | null): HTMLElement[] => {
  if (!container) return []
  return [
    ...container.querySelectorAll<HTMLElement>(
      '[role="option"]:not([hidden]):not([aria-disabled="true"])',
    ),
  ]
}
