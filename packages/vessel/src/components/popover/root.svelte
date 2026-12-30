<script lang="ts">
  import type { PopoverRootProps } from "./types"
  import { PopoverRootState, setPopoverContext } from "./popover.svelte"

  const generatedId = $props.id()

  let { id = generatedId, mode = "auto", children }: PopoverRootProps = $props()

  const state = new PopoverRootState({
    id: () => id,
    mode: () => mode,
  })

  setPopoverContext(state)

  export const show = state.show
  export const hide = state.hide
  export const toggle = state.toggle
</script>

{@render children?.()}
