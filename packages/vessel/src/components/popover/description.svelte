<script lang="ts">
  import type { SvelteHTMLElements } from "svelte/elements"

  import type { PopoverDescriptionProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: PopoverDescriptionProps = $props()

  const internal: SvelteHTMLElements["p"] = {}

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <p {...merged}>
    {@render children?.()}
  </p>
{/if}
