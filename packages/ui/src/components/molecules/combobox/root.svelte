<script lang="ts">
  import { SvelteMap } from "svelte/reactivity"

  import type { ComboboxItemRecord } from "./context"
  import type { ComboboxRootProps } from "./types"
  import { setPopoverContext } from "../popover/context"
  import { setComboboxContext } from "./context"

  const generatedId = $props.id()

  let {
    id,
    mode = "auto",
    value = $bindable(""),
    open = $bindable(false),
    onValueChange,
    onOpenChange,
    children,
  }: ComboboxRootProps = $props()

  let openByKeyboard = false
  let query = $state("")
  let activeItemId = $state<string | undefined>()

  const items = new SvelteMap<string, ComboboxItemRecord>()

  const rootId = $derived(id ?? generatedId)
  const triggerId = $derived(`${rootId}-trigger`)
  const inputId = $derived(`${rootId}-input`)
  const listId = $derived(`${rootId}-list`)

  const matchesItem = (item: Pick<ComboboxItemRecord, "value" | "label" | "keywords">) => {
    const normalizedQuery = query.trim().toLowerCase()
    if (!normalizedQuery) return true
    if (item.label.toLowerCase().includes(normalizedQuery)) return true
    if (item.value.toLowerCase().includes(normalizedQuery)) return true
    return item.keywords.some((keyword) => keyword.toLowerCase().includes(normalizedQuery))
  }

  const visibleCount = $derived.by(() => {
    let count = 0
    for (const item of items.values()) {
      if (matchesItem(item)) count += 1
    }
    return count
  })

  const selectedLabel = $derived.by(() => {
    if (!value) return ""
    for (const item of items.values()) {
      if (item.value === value) return item.label
    }
    return value
  })

  const setOpenState = (next: boolean) => {
    if (open === next) return
    open = next
    onOpenChange?.(next)
  }

  export const close = ({ restoreFocus = false }: { restoreFocus?: boolean } = {}) => {
    const popup = document.querySelector<HTMLElement>(`#${CSS.escape(rootId)}`)
    if (popup?.matches(":popover-open")) {
      popup.hidePopover()
    }
    if (restoreFocus) {
      document.querySelector<HTMLElement>(`#${CSS.escape(triggerId)}`)?.focus()
    }
  }

  const select = (nextValue: string) => {
    value = nextValue
    onValueChange?.(nextValue)
    close({ restoreFocus: true })
  }

  setPopoverContext({
    get id() {
      return rootId
    },
    get triggerId() {
      return triggerId
    },
    get mode() {
      return mode
    },
    get isOpen() {
      return open
    },
    set isOpen(next: boolean) {
      setOpenState(next)
    },
    get openByKeyboard() {
      return openByKeyboard
    },
    set openByKeyboard(next: boolean) {
      openByKeyboard = next
    },
  })

  setComboboxContext({
    get id() {
      return rootId
    },
    get triggerId() {
      return triggerId
    },
    get inputId() {
      return inputId
    },
    get listId() {
      return listId
    },
    get value() {
      return value
    },
    set value(next: string) {
      value = next
    },
    get query() {
      return query
    },
    set query(next: string) {
      query = next
    },
    get isOpen() {
      return open
    },
    get activeItemId() {
      return activeItemId
    },
    set activeItemId(next: string | undefined) {
      activeItemId = next
    },
    get visibleCount() {
      return visibleCount
    },
    get selectedLabel() {
      return selectedLabel
    },
    matchesItem,
    registerItem(item) {
      items.set(item.id, item)
    },
    unregisterItem(itemId) {
      items.delete(itemId)
    },
    select,
    close,
  })
</script>

{@render children?.()}
