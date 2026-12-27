<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { BadgeProps } from "./types"

  let {
    render,
    children,
    variant = "neutral",
    size = "sm",
    mono = false,
    ...external
  }: BadgeProps = $props()

  const internal: HTMLAttributes<HTMLSpanElement> = $derived({
    class: "nds-badge",
    "data-variant": variant,
    "data-size": size,
    "data-mono": mono ? "" : undefined,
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
      border-radius: var(--rounded-full);

      &[data-size="sm"] {
        padding: 0.25rem 0.5rem;
      }

      &[data-size="md"] {
        padding: 0.3125rem 0.625rem;
        font-size: var(--control-font);
      }

      &[data-mono] {
        font-family: var(--font-mono);
        font-weight: 400;
      }

      &[data-variant="brand"] {
        color: var(--brand);
        background-color: color-mix(in oklab, var(--brand) 12%, transparent);
        border-color: color-mix(in oklab, var(--brand) 35%, transparent);
      }

      &[data-variant="danger"] {
        color: var(--danger);
        background-color: color-mix(in oklab, var(--danger) 12%, transparent);
        border-color: var(--danger-border);
      }
    }
  }
</style>
