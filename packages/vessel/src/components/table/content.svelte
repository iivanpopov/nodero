<script lang="ts">
  import type { HTMLTableAttributes } from "svelte/elements"

  import type { TableContentProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: TableContentProps = $props()

  const internal: HTMLTableAttributes = {
    class: "vsl-table",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <table {...merged}>
    {@render children?.()}
  </table>
{/if}

<style>
  @layer vessel {
    :global(.vsl-table) {
      inline-size: 100%;
      border-spacing: 0;
      border-collapse: separate;
    }
  }
</style>
