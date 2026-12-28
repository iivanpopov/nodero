<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { FieldDescriptionProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getFieldContext } from "./field.svelte"

  const generatedId = $props.id()

  let { id: externalId, render, children, ...external }: FieldDescriptionProps = $props()

  const ctx = getFieldContext()

  const id = $derived(externalId ?? generatedId)

  $effect(() => {
    if (external.hidden) return
    const currentId = id
    ctx.registerDescription(currentId)
    return () => {
      ctx.unregisterDescription(currentId)
    }
  })

  const internal: HTMLAttributes<HTMLParagraphElement> = $derived({
    id,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <p {...merged}>
    {@render children?.()}
  </p>
{/if}
