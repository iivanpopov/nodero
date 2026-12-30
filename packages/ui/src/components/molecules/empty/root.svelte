<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { EmptyRootProps } from "./types"

  let { render, children, ...external }: EmptyRootProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = {
    class: "nds-empty",
  }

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
    :global(.nds-empty) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-sm);
      align-items: center;
      justify-content: center;
      padding: var(--spacing-xl) var(--spacing-lg);
      text-align: center;
      background-color: transparent;
      border: 1px dashed var(--border);
      border-radius: var(--radius-md);
    }
  }
</style>
