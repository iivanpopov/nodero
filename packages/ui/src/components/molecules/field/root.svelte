<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { FieldRootProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { setFieldContext } from "./context"

  const generatedId = $props.id()

  let {
    id,
    invalid = false,
    disabled = false,
    render,
    children,
    ...external
  }: FieldRootProps = $props()

  let hasError = $state(false)

  const controlId = $derived(id ?? generatedId)
  const errorId = $derived(`${controlId}-error`)
  const isInvalid = $derived(invalid || hasError)

  setFieldContext({
    get controlId() {
      return controlId
    },
    get errorId() {
      return errorId
    },
    get invalid() {
      return isInvalid
    },
    get disabled() {
      return disabled
    },
    get hasError() {
      return hasError
    },
    set hasError(next: boolean) {
      hasError = next
    },
  })

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    class: "nds-field",
    "data-invalid": isInvalid ? "" : undefined,
    "data-disabled": disabled ? "" : undefined,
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
    :global(.nds-field) {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
    }
  }
</style>
