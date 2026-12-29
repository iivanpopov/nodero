<script module lang="ts">
  import type { FieldErrorItem } from "./types"

  const getErrorMessage = (item: FieldErrorItem): string => {
    if (typeof item === "string") return item
    if (item && typeof item === "object" && typeof item.message === "string") {
      return item.message
    }
    return ""
  }
</script>

<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { FieldErrorProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getFieldContext } from "./field.svelte"

  const generatedId = $props.id()

  let { id: externalId, render, children, errors, ...external }: FieldErrorProps = $props()

  const ctx = getFieldContext()

  const id = $derived(externalId ?? generatedId)

  const message = $derived.by(() => {
    if (!errors || errors.length === 0) return ""
    for (const item of errors) {
      const text = getErrorMessage(item)
      if (text.length > 0) return text
    }
    return ""
  })

  const shown = $derived(Boolean(children) || message.length > 0)

  $effect(() => {
    if (!shown || external.hidden) return
    const currentId = id
    ctx.registerError(currentId)
    return () => {
      ctx.unregisterError(currentId)
    }
  })

  const internal: HTMLAttributes<HTMLParagraphElement> = $derived({
    id,
    role: "status",
    hidden: !shown || undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <p {...merged}>
    {#if shown}
      {#if children}
        {@render children()}
      {:else}
        {message}
      {/if}
    {/if}
  </p>
{/if}
