<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { EmptyIconProps } from "./types"

  let { children, ...external }: EmptyIconProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = {
    class: "nds-empty-icon",
    "aria-hidden": "true",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

<div {...merged}>
  {@render children?.()}
</div>

<style>
  @layer nds {
    :global(.nds-empty-icon) {
      display: grid;
      place-items: center;
      margin-block-end: var(--spacing-xs);
      font-size: var(--icon-md);
      color: var(--muted-foreground);
    }
  }
</style>
