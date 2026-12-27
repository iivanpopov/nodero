<script lang="ts">
  import type { SvelteHTMLElements } from "svelte/elements"

  import type { PopoverTitleProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: PopoverTitleProps = $props()

  const internal: SvelteHTMLElements["h2"] = {}

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <h2 {...merged}>
    {@render children?.()}
  </h2>
{/if}
