<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { FieldErrorProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getFieldContext } from "./context"

  let { render, children, errors, ...external }: FieldErrorProps = $props()

  const ctx = getFieldContext()

  const message = $derived.by(() => {
    if (!errors || errors.length === 0) return ""
    const first = errors.find((item) => Boolean(item))
    if (typeof first === "string") return first
    if (first && typeof first === "object" && typeof first.message === "string") {
      return first.message
    }
    return ""
  })

  const isShown = $derived(Boolean(children) || message.length > 0)

  $effect(() => {
    ctx.hasError = isShown
    return () => {
      ctx.hasError = false
    }
  })

  const internal: HTMLAttributes<HTMLParagraphElement> = $derived({
    id: ctx.errorId,
    role: "status",
    class: "nds-field-error",
    hidden: !isShown || undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <p {...merged}>
    {#if isShown}
      {#if children}
        {@render children()}
      {:else}
        {message}
      {/if}
    {/if}
  </p>
{/if}

<style>
  @layer nds {
    :global(.nds-field-error) {
      font-size: var(--typography-sm);
      line-height: 1.4;
      color: var(--danger);

      &[hidden] {
        display: none;
      }
    }
  }
</style>
