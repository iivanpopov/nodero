<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { BadgeProps } from "./types"

  let { render, children, variant = "default", size = "sm", ...external }: BadgeProps = $props()

  const internal: HTMLAttributes<HTMLSpanElement> = $derived({
    class: "nds-badge",
    "data-variant": variant,
    "data-size": size,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <span {...merged}>
    {@render children?.()}
  </span>
{/if}

<style>
  @layer nds {
    :global(.nds-badge) {
      display: inline-flex;
      flex-shrink: 0;
      gap: var(--spacing-xs);
      align-items: center;
      font-size: var(--typography-sm);
      font-weight: 500;
      line-height: 1;
      color: var(--muted-foreground);
      white-space: nowrap;
      border: 1px solid var(--border);
      border-radius: var(--radius-sm);

      &[data-size="sm"] {
        padding: 0.25rem 0.5rem;
      }

      &[data-size="md"] {
        padding: 0.3125rem 0.625rem;
        font-size: var(--control-font);
      }

      &[data-variant="primary"] {
        color: var(--brand);
        background-color: var(--brand-tint);
        border-color: var(--brand-tint-border);
      }

      &[data-variant="danger"] {
        color: var(--danger);
        background-color: var(--danger-surface);
        border-color: var(--danger-border);
      }
    }
  }
</style>
