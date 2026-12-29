<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { EmptyRootProps } from "./types"

  let { variant = "dashed", render, children, ...external }: EmptyRootProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    class: "nds-empty",
    "data-variant": variant,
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
    :global(.nds-empty) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-sm);
      align-items: center;
      justify-content: center;
      padding: var(--spacing-2xl) var(--spacing-xl);
      text-align: center;
      border-radius: var(--radius-lg);

      &[data-variant="dashed"] {
        padding: var(--spacing-xl) var(--spacing-lg);
        background-color: transparent;
        border: 1px dashed var(--border-control);
      }

      &[data-variant="plain"] {
        padding-block: var(--spacing-xl);
      }
    }
  }
</style>
