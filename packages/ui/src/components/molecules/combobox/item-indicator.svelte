<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxItemIndicatorProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getComboboxItemContext } from "./context"

  let { render, children, ...external }: ComboboxItemIndicatorProps = $props()

  const itemCtx = getComboboxItemContext()

  const internal: HTMLAttributes<HTMLSpanElement> = $derived({
    class: "nds-combobox-item-indicator",
    "aria-hidden": "true",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if itemCtx.isSelected}
  {#if render}
    {@render render(merged)}
  {:else}
    <span {...merged}>
      {@render children?.()}
    </span>
  {/if}
{/if}

<style>
  @layer nds {
    :global(.nds-combobox-item-indicator) {
      display: inline-flex;
      flex-shrink: 0;
      align-items: center;
      margin-inline-start: auto;
      color: var(--foreground);
    }
  }
</style>
