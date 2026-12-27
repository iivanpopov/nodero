<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { MenuSeparatorProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let { render, ...external }: MenuSeparatorProps = $props()

  const internal: HTMLAttributes<HTMLHRElement> = {
    "aria-hidden": "true",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <hr {...merged} />
{/if}
