<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxListProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getComboboxContext } from "./context"

  let { render, children, ...external }: ComboboxListProps = $props()

  const ctx = getComboboxContext()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    id: ctx.listId,
    role: "listbox",
    class: "nds-combobox-list",
    "aria-labelledby": external["aria-label"] ? undefined : ctx.triggerId,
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
    :global(.nds-combobox-list) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
      max-height: 16rem;
      overflow-y: auto;
      overscroll-behavior: contain;
    }
  }
</style>
