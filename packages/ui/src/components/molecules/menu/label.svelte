<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { MenuLabelProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, children, ...external }: MenuLabelProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = {
    class: "nds-menu-label",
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
    :global(.nds-menu-label) {
      display: flex;
      flex-direction: column;
      gap: 2px;
      padding: var(--spacing-xs) var(--spacing-sm);
      font-size: var(--typography-sm);
      line-height: 1.5;
      letter-spacing: 0.01em;
      color: var(--muted-foreground);
    }
  }
</style>
