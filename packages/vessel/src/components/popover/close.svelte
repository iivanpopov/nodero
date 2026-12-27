<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { PopoverCloseProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getPopoverContext } from "./popover.svelte"

  let { render, children, ...external }: PopoverCloseProps = $props()

  const ctx = getPopoverContext()

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    popovertarget: ctx.id,
    popovertargetaction: "hide",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <button {...merged}>
    {@render children?.()}
  </button>
{/if}
