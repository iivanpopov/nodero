<script lang="ts">
  import type { TimeInputRootProps } from "./types"
  import { PopoverRootState, setPopoverContext } from "../popover/popover.svelte"
  import { TimeInputRootState, setTimeInputContext } from "./time-input.svelte"

  const generatedId = $props.id()

  let {
    id,
    mode = "auto",
    value = $bindable(""),
    disabled = false,
    readonly = false,
    onValueChange,
    children,
  }: TimeInputRootProps = $props()

  const popover = new PopoverRootState({
    id: () => id ?? generatedId,
    mode: () => mode,
  })

  const state = new TimeInputRootState({
    popover,
    value: () => value,
    setValue: (next) => {
      value = next
      onValueChange?.(next)
    },
    disabled: () => disabled,
    readonly: () => readonly,
  })

  setPopoverContext(popover)
  setTimeInputContext(state)
</script>

{@render children?.()}
