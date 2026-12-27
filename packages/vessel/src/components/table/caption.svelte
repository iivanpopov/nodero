<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TableCaptionProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: TableCaptionProps = $props()

  const internal: HTMLAttributes<HTMLTableCaptionElement> = {}

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <caption {...merged}>
    {@render children?.()}
  </caption>
{/if}
