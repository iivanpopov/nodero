<script lang="ts">
  import type { HTMLLabelAttributes } from "svelte/elements"

  import type { FieldLabelProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getFieldContext } from "./field.svelte"

  let { render, children, ...external }: FieldLabelProps = $props()

  const ctx = getFieldContext()

  const internal: HTMLLabelAttributes = $derived({
    for: ctx.controlId,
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
