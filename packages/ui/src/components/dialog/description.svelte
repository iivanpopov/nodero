<script lang="ts">
  import type { SvelteHTMLElements } from "svelte/elements"

  import type { DialogDescriptionProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getDialogContext } from "./context"

  let { render, children, ...external }: DialogDescriptionProps = $props()

  const ctx = getDialogContext()

  $effect(() => {
    ctx.hasDescription = true
    return () => {
      ctx.hasDescription = false
    }
  })

  const internal: SvelteHTMLElements["p"] = $derived({
    id: ctx.descriptionId,
    class: "nds-dialog-description",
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

<style>
  @layer nds {
    :global(.nds-dialog-description) {
      font-size: var(--typography-sm);
      font-weight: 400;
      line-height: 1.5;
      letter-spacing: 0.01em;
      color: var(--muted-foreground);
      text-wrap: pretty;
    }
  }
</style>
