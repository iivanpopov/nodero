<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxValueProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getComboboxContext } from "./context"

  let { render, children, placeholder = "", ...external }: ComboboxValueProps = $props()

  const ctx = getComboboxContext()

  const hasValue = $derived(ctx.value.length > 0)

  const internal: HTMLAttributes<HTMLSpanElement> = $derived({
    class: "nds-combobox-value",
    "data-placeholder": hasValue ? undefined : "",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <span {...merged}>
    {#if children}
      {@render children()}
    {:else}
      {hasValue ? ctx.selectedLabel : placeholder}
    {/if}
  </span>
{/if}

<style>
  @layer nds {
    :global(.nds-combobox-value) {
      min-width: 0;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;

      &[data-placeholder] {
        color: var(--muted-foreground);
      }
    }
  }
</style>
