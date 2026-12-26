<script lang="ts">
  import type { FieldControlProps } from "./types"
  import { Input } from "../../atoms/input"
  import { getFieldContext } from "./context"

  let { value = $bindable(""), render, ...external }: FieldControlProps = $props()

  const ctx = getFieldContext()

  const controlProps = $derived({
    id: ctx.controlId,
    disabled: ctx.disabled || undefined,
    "aria-invalid": ctx.invalid ? ("true" as const) : undefined,
    "aria-describedby":
      [external["aria-describedby"], ctx.hasError ? ctx.errorId : undefined]
        .filter(Boolean)
        .join(" ") || undefined,
  })
</script>

{#if render}
  <Input {...external} {...controlProps} {render} />
{:else}
  <Input {...external} {...controlProps} bind:value />
{/if}
