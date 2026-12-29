<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { PopoverTriggerProps } from "./types"
  import { stopPropagation } from "../../internal/events"
  import { mergeProps } from "../../internal/merge-props"
  import { getPopoverContext } from "./popover.svelte"

  let { render, children, action = "toggle", ...external }: PopoverTriggerProps = $props()

  const ctx = getPopoverContext()

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    popovertarget: ctx.id,
    popovertargetaction: action,
    onpointerdown: stopPropagation,
    onmousedown: stopPropagation,
    onclick: stopPropagation,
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
