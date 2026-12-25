<script lang="ts">
  import type { SvelteHTMLElements } from "svelte/elements"

  import type { DialogTitleProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getDialogContext } from "./context"

  let { render, children, ...external }: DialogTitleProps = $props()

  const ctx = getDialogContext()

  $effect(() => {
    ctx.hasTitle = true
    return () => {
      ctx.hasTitle = false
    }
  })

  const internal: SvelteHTMLElements["h1"] = $derived({
    id: ctx.titleId,
    class: "nds-dialog-title",
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <h1 {...merged}>
    {@render children?.()}
  </h1>
{/if}

<style>
  @layer nds {
    :global(.nds-dialog-title) {
      font-size: var(--typography-md);
      font-weight: 500;
      line-height: 1.5;
      letter-spacing: -0.01em;
      color: var(--foreground);
      text-wrap: balance;
    }
  }
</style>
