<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { TypographyProps } from "./types"

  let { render, children, variant = "body", ...external }: TypographyProps = $props()

  const internal: HTMLAttributes<HTMLElement> = $derived({
    class: "nds-typography",
    "data-variant": variant,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}

<style>
  @layer nds {
    :global {
      :where(.nds-typography[data-variant]) {
        margin: 0;
        color: var(--foreground);
      }

      .nds-typography {
        &[data-variant="title"] {
          font-size: var(--typography-xl);
          font-weight: 500;
          line-height: 1.08;
          letter-spacing: -0.03em;
          text-wrap: balance;
        }

        &[data-variant="heading"] {
          font-size: var(--typography-lg);
          font-weight: 500;
          line-height: 1.25;
          letter-spacing: -0.02em;
          text-wrap: balance;
        }

        &[data-variant="body"],
        &[data-variant="description"] {
          font-size: var(--typography-md);
          font-weight: 500;
          line-height: 1.4;
          letter-spacing: -0.01em;
          text-wrap: pretty;
        }

        &[data-variant="caption"] {
          font-size: var(--typography-sm);
          font-weight: 400;
          line-height: 1.5;
        }
      }

      :where(.nds-typography[data-variant="description"], .nds-typography[data-variant="caption"]) {
        color: var(--muted-foreground);
      }
    }
  }
</style>
