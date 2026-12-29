<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxListProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getComboboxContext } from "./combobox.svelte"

  let { render, children, ...external }: ComboboxListProps = $props()

  const ctx = getComboboxContext()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    id: ctx.listId,
    role: "listbox",
    "aria-labelledby": external["aria-label"] ? undefined : ctx.popover.triggerId,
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
