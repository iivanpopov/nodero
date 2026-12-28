<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { CollapsibleContentProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getCollapsibleContext } from "./collapsible.svelte"

  let { render, children, ...external }: CollapsibleContentProps = $props()

  const ctx = getCollapsibleContext()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    "data-open": ctx.open ? "" : undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}
