<script lang="ts">
  import type { SvelteHTMLElements } from "svelte/elements"

  import type { DialogTitleProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: DialogTitleProps = $props()

  const internal: SvelteHTMLElements["h1"] = {}

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <h1 {...merged}>
    {@render children?.()}
  </h1>
{/if}
