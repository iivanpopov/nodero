<script lang="ts">
  import type { TooltipRootProps } from "./types"
  import { setTooltipContext, TooltipRootState } from "./tooltip.svelte"

  const generatedId = $props.id()

  let {
    id = `tooltip-${generatedId}`,
    hideDelay = 80,
    offset = 6,
    children,
  }: TooltipRootProps = $props()

  const state = new TooltipRootState({
    id: () => id,
    hideDelay: () => hideDelay,
    offset: () => offset,
  })

  $effect(() => () => state.dispose())

  setTooltipContext(state)
</script>

{@render children?.()}
