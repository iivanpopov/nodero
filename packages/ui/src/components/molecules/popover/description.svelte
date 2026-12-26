<script lang="ts">
  import type { SvelteHTMLElements } from "svelte/elements"

  import type { PopoverDescriptionProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, children, ...external }: PopoverDescriptionProps = $props()

  const internal: SvelteHTMLElements["p"] = {
    class: "nds-popover-description",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <p {...merged}>
    {@render children?.()}
  </p>
{/if}

<style>
  @layer nds {
    :global(.nds-popover-description) {
      font-size: var(--typography-sm);
      font-weight: 400;
      line-height: 1.5;
      letter-spacing: 0.01em;
      color: var(--muted-foreground);
      text-wrap: pretty;
    }
  }
</style>
