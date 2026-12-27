<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { FieldRootProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { FieldRootState, setFieldContext } from "./field.svelte"

  const generatedId = $props.id()

  let {
    id,
    invalid = false,
    disabled = false,
    render,
    children,
    ...external
  }: FieldRootProps = $props()

  const state = new FieldRootState({
    controlId: () => id ?? generatedId,
    invalid: () => invalid,
    disabled: () => disabled,
  })

  setFieldContext(state)

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    "data-invalid": state.invalid ? "" : undefined,
    "data-disabled": state.disabled ? "" : undefined,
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
