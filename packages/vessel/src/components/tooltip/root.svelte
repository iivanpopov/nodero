<script lang="ts">
  import type { TooltipRootProps } from "./types"
  import { setTooltipContext, TooltipRootState } from "./tooltip.svelte"

  const generatedId = $props.id()

  let { id = `tooltip-${generatedId}`, hideDelay = 80, children }: TooltipRootProps = $props()

  const state = new TooltipRootState({
    id: () => id,
    hideDelay: () => hideDelay,
  })

  $effect(() => () => state.clearHideTimer())

  setTooltipContext(state)
</script>

{@render children?.()}
