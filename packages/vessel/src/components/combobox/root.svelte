<script lang="ts">
  import type { ComboboxRootProps } from "./types"
  import { PopoverRootState, setPopoverContext } from "../popover/popover.svelte"
  import { ComboboxRootState, setComboboxContext } from "./combobox.svelte"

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

  const setOpenState = (next: boolean) => {
    if (open === next) return
    open = next
    onOpenChange?.(next)
  }

  const state = new ComboboxRootState({
    id: () => id ?? generatedId,
    value: () => value,
    setValue: (next) => {
      value = next
    },
    open: () => open,
    onValueChange: (next) => onValueChange?.(next),
  })

  const popoverState = new PopoverRootState({
    id: () => id ?? generatedId,
    mode: () => mode,
    open: () => open,
    setOpen: setOpenState,
  })

  setPopoverContext(popoverState)

  setComboboxContext(state)

  $effect(() => {
    const popup = popoverState.popup
    if (!popup) return
    const isDomOpen = popup.matches(":popover-open")
    if (open && !isDomOpen) {
      popup.showPopover()
    } else if (!open && isDomOpen) {
      popup.hidePopover()
    }
  })

  export const close = (options?: { restoreFocus?: boolean }) => {
    state.close(options)
  }
</script>

{@render children?.()}
