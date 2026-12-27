<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TableRowProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: TableRowProps = $props()

  const internal: HTMLAttributes<HTMLTableRowElement> = {}

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <tr {...merged}>
    {@render children?.()}
  </tr>
{/if}
