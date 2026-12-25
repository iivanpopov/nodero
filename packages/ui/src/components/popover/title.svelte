<script lang="ts">
  import type { SvelteHTMLElements } from "svelte/elements"

  import type { PopoverTitleProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getPopoverContext } from "./context"

  let { render, children, ...external }: PopoverTitleProps = $props()

  const ctx = getPopoverContext()

  $effect(() => {
    ctx.hasTitle = true
    return () => {
      ctx.hasTitle = false
    }
  })

  const internal: SvelteHTMLElements["h2"] = $derived({
    id: ctx.titleId,
    class: "nds-popover-title",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <h2 {...merged}>
    {@render children?.()}
  </h2>
{/if}

<style>
  @layer nds {
    :global(.nds-popover-title) {
      font-size: var(--typography-md);
      font-weight: 500;
      line-height: 1.5;
      letter-spacing: -0.01em;
      color: var(--foreground);
      text-wrap: balance;
    }
  }
</style>
