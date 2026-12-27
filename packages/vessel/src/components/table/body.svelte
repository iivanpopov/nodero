<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TableSectionProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: TableSectionProps = $props()

  const internal: HTMLAttributes<HTMLTableSectionElement> = {}

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <tbody {...merged}>
    {@render children?.()}
  </tbody>
{/if}
