<script lang="ts">
  import type { HTMLThAttributes } from "svelte/elements"

  import type { TableHeadProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { align = "start", scope = "col", render, children, ...external }: TableHeadProps = $props()

  const internal: HTMLThAttributes = $derived({
    scope,
    "data-align": align,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <th {...merged}>
    {@render children?.()}
  </th>
{/if}
