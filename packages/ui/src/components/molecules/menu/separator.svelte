<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { MenuSeparatorProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, ...external }: MenuSeparatorProps = $props()

  const internal: HTMLAttributes<HTMLHRElement> = {
    "aria-hidden": "true",
    class: "nds-menu-separator",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <hr {...merged} />
{/if}

<style>
  @layer nds {
    :global(.nds-menu-separator) {
      height: 1px;
      margin: var(--spacing-xs) calc(var(--spacing-xs) * -1);
      background-color: var(--border);
      border: none;
    }
  }
</style>
