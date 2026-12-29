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

  const popover = new PopoverRootState({
    id: () => id ?? generatedId,
    mode: () => mode,
    open: () => open,
    setOpen: (next) => {
      open = next
    },
    onOpenChange: (next) => onOpenChange?.(next),
  })

  const state = new ComboboxRootState({
    popover,
    value: () => value,
    setValue: (next) => {
      value = next
    },
    onValueChange: (next) => onValueChange?.(next),
  })

  setPopoverContext(popover)
  setComboboxContext(state)

  export const close = (options?: { restoreFocus?: boolean }) => {
    state.close(options)
  }
</script>

{@render children?.()}
