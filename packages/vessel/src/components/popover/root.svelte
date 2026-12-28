<script lang="ts">
  import type { PopoverRootProps } from "./types"
  import { PopoverRootState, setPopoverContext } from "./popover.svelte"

  const generatedId = $props.id()

  let { id, mode = "auto", children }: PopoverRootProps = $props()

  const state = new PopoverRootState({
    id: () => id ?? generatedId,
    mode: () => mode,
  })

  setPopoverContext(state)
</script>

{@render children?.()}
