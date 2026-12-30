<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { EmptyDescriptionProps } from "./types"

  let { render, children, ...external }: EmptyDescriptionProps = $props()

  const internal: HTMLAttributes<HTMLParagraphElement> = {
    class: "nds-empty-description",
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
    :global(.nds-empty-description) {
      max-width: 48ch;
      font-size: var(--typography-sm);
      line-height: 1.5;
      color: var(--muted-foreground);
      text-wrap: pretty;
    }
  }
</style>
