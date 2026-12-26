<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxEmptyProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getComboboxContext } from "./context"

  let { render, children, ...external }: ComboboxEmptyProps = $props()

  const ctx = getComboboxContext()

  const isEmpty = $derived(ctx.visibleCount === 0)

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "status",
    class: "nds-combobox-empty",
    hidden: !isEmpty || undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {#if isEmpty}
      {@render children?.()}
    {/if}
  </div>
{/if}

<style>
  @layer nds {
    :global(.nds-combobox-empty) {
      padding: var(--spacing-md) var(--spacing-sm);
      font-size: var(--typography-sm);
      color: var(--muted-foreground);
      text-align: center;

      &[hidden] {
        display: none;
      }
    }
  }
</style>
