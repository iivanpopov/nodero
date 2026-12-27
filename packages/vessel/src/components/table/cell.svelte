<script lang="ts">
  import type { HTMLTdAttributes } from "svelte/elements"

  import type { TableCellProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { align = "start", render, children, ...external }: TableCellProps = $props()

  const internal: HTMLTdAttributes = $derived({
    "data-align": align,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <td {...merged}>
    {@render children?.()}
  </td>
{/if}
