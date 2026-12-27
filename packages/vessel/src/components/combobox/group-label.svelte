<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxGroupLabelProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getComboboxGroupContext } from "./combobox.svelte"

  const generatedId = $props.id()

  let { id: externalId, render, children, ...external }: ComboboxGroupLabelProps = $props()

  const groupCtx = getComboboxGroupContext()
  const id = $derived(externalId ?? generatedId)

  $effect(() => {
    const currentId = id
    groupCtx.labelId = currentId
    return () => {
      if (groupCtx.labelId === currentId) groupCtx.labelId = undefined
    }
  })

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    id,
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
