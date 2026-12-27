<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxItemIndicatorProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getComboboxItemContext } from "./combobox.svelte"

  let { render, children, ...external }: ComboboxItemIndicatorProps = $props()

  const itemCtx = getComboboxItemContext()

  const internal: HTMLAttributes<HTMLSpanElement> = {
    "aria-hidden": "true",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if itemCtx.selected}
  {#if render}
    {@render render(merged)}
  {:else}
    <span {...merged}>
      {@render children?.()}
    </span>
  {/if}
{/if}
