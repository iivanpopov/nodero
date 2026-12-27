<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"

  import type { FieldControlProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getFieldContext } from "./field.svelte"

  let {
    id: externalId,
    value = $bindable(""),
    render,
    "aria-describedby": externalDescribedBy,
    ...external
  }: FieldControlProps = $props()

  const ctx = getFieldContext()

  $effect(() => {
    const nextId = externalId ?? undefined
    ctx.customControlId = nextId
    return () => {
      if (ctx.customControlId === nextId) ctx.customControlId = undefined
    }
  })

  const internal: HTMLInputAttributes = $derived({
    id: ctx.controlId,
    disabled: ctx.disabled || undefined,
    "aria-invalid": ctx.invalid ? ("true" as const) : undefined,
    "aria-describedby": ctx.getDescribedBy(externalDescribedBy),
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <input {...merged} bind:value />
{/if}
