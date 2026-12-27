<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { EmptyActionsProps } from "./types"

  let { children, ...external }: EmptyActionsProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = {
    class: "nds-empty-actions",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

<div {...merged}>
  {@render children?.()}
</div>

<style>
  @layer nds {
    :global(.nds-empty-actions) {
      display: flex;
      flex-wrap: wrap;
      gap: var(--spacing-sm);
      align-items: center;
      justify-content: center;
      margin-block-start: var(--spacing-sm);
    }
  }
</style>
