<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxSeparatorProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, ...external }: ComboboxSeparatorProps = $props()

  const internal: HTMLAttributes<HTMLHRElement> = $derived({
    "aria-hidden": "true",
    class: "nds-combobox-separator",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <hr {...merged} />
{/if}

<style>
  @layer nds {
    :global(.nds-combobox-separator) {
      height: 1px;
      margin: var(--spacing-xs) calc(-1 * var(--spacing-xs));
      background-color: var(--border);
      border: none;
    }
  }
</style>
