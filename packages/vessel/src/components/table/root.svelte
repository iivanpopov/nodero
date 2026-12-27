<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TableRootProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { label, labelledby, render, children, ...external }: TableRootProps = $props()

  const hasLabel = $derived(
    Boolean(label || labelledby || external["aria-label"] || external["aria-labelledby"]),
  )

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    class: "vsl-table-root",
    role: hasLabel ? "region" : undefined,
    tabindex: hasLabel ? 0 : undefined,
    "aria-label": label,
    "aria-labelledby": labelledby,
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

<style>
  @layer vessel {
    :global(.vsl-table-root) {
      max-inline-size: 100%;
      overflow: auto;
    }
  }
</style>
