<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxGroupLabelProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, children, ...external }: ComboboxGroupLabelProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    class: "nds-combobox-group-label",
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
    :global(.nds-combobox-group-label) {
      padding: var(--spacing-xs) var(--spacing-sm);
      font-size: var(--typography-sm);
      font-weight: 500;
      line-height: 1.5;
      letter-spacing: 0.01em;
      color: var(--muted-foreground);
    }
  }
</style>
