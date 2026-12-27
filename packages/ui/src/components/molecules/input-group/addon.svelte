<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { InputGroupAddonProps } from "./types"

  let { align = "end", render, children, ...external }: InputGroupAddonProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    class: "nds-input-group-addon",
    "data-align": align,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}

<style>
  @layer nds {
    :global {
      .nds-input-group-addon {
        display: inline-flex;
        flex-shrink: 0;
        gap: var(--spacing-xs);
        align-items: center;
        color: var(--muted-foreground);
      }
    }
  }
</style>
