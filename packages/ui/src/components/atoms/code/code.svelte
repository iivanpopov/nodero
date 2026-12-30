<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { CodeProps } from "./types"

  let { variant = "default", children, ...external }: CodeProps = $props()

  const internal: HTMLAttributes<HTMLElement> = $derived({
    class: "nds-code",
    "data-variant": variant === "muted" ? "muted" : undefined,
  })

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
      color: var(--label-foreground);
      background-color: var(--code-surface);
      border: 1px solid var(--border);
      border-radius: var(--radius-sm);

      &[data-variant="muted"] {
        color: var(--muted-foreground);
      }
    }
  }
</style>
