<script lang="ts">
  import type { HTMLLabelAttributes } from "svelte/elements"

  import type { FieldLabelProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getFieldContext } from "./context"

  let { render, children, ...external }: FieldLabelProps = $props()

  const ctx = getFieldContext()

  const internal: HTMLLabelAttributes = $derived({
    for: ctx.controlId,
    class: "nds-field-label",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <label {...merged}>
    {@render children?.()}
  </label>
{/if}

<style>
  @layer nds {
    :global(.nds-field-label) {
      font-size: var(--typography-sm);
      font-weight: 500;
      line-height: 1.4;
      color: var(--foreground);
    }

    :global(.nds-field[data-disabled] .nds-field-label) {
      opacity: 0.5;
    }
  }
</style>
