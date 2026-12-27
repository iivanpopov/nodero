<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { MenuLabelProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: MenuLabelProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = {}

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}
