<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { EmptyTitleProps } from "./types"

  let { render, children, ...external }: EmptyTitleProps = $props()

  const internal: HTMLAttributes<HTMLHeadingElement> = {
    class: "nds-empty-title",
  }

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
    :global(.nds-empty-title) {
      font-size: var(--typography-md);
      font-weight: 500;
      line-height: 1.4;
      color: var(--foreground);
      text-wrap: balance;
    }
  }
</style>
