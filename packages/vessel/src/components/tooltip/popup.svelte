<script lang="ts">
  import type { TooltipPopupProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { Popup as PopoverPopup } from "../popover"
  import { setPopoverContext } from "../popover/popover.svelte"
  import { getTooltipContext } from "./tooltip.svelte"

  let { render, children, ...external }: TooltipPopupProps = $props()

  const ctx = getTooltipContext()
  // WHY: Only the popup should inherit this context. A trigger can also belong to a menu.
  setPopoverContext(ctx.popover)

  const merged = $derived(
    mergeProps(
      {
        class: "vsl-tooltip",
        role: "tooltip",
        "data-placement": ctx.placement,
        ontoggle: (event: ToggleEvent) => {
          if (event.newState === "closed") ctx.clearHideTimer()
        },
      },
      external,
    ),
  )
</script>

{#if render}
  <PopoverPopup side={ctx.placement} {render} {...merged} />
{:else}
  <PopoverPopup side={ctx.placement} {...merged}>
    {#if children}
      {@render children()}
    {:else}
      {ctx.text}
    {/if}
  </PopoverPopup>
{/if}

<style>
  @layer vessel {
    :global(.vsl-popover-popup.vsl-tooltip) {
      --vessel-popover-offset: var(--vessel-tooltip-offset, 6px);

      max-inline-size: calc(100dvw - 16px);
      pointer-events: none;
    }
  }
</style>
