<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxGroupProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, children, ...external }: ComboboxGroupProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "group",
    class: "nds-combobox-group",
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
    :global(.nds-combobox-group) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
    }
  }
</style>
