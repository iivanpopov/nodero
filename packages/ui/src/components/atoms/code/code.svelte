<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { CodeProps } from "./types"

  let { children, ...external }: CodeProps = $props()

  const internal: HTMLAttributes<HTMLElement> = {
    class: "nds-code",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

<code {...merged}>
  {@render children?.()}
</code>

<style>
  @layer nds {
    :global(.nds-code) {
      display: inline-flex;
      align-items: center;
      padding: 2px 6px;
      font-family: var(--font-mono);
      font-size: 0.75rem;
      font-variant-numeric: tabular-nums;
      line-height: 1.4;
      color: var(--foreground);
      background-color: var(--hover);
      border: 1px solid var(--border);
      border-radius: var(--radius-sm);
    }
  }
</style>
