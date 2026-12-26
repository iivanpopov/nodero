<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TypographyProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"

  let { render, children, variant = "body", muted = false, ...external }: TypographyProps = $props()

  const internal: HTMLAttributes<HTMLElement> = $derived({
    "data-variant": variant,
    "data-muted": muted || undefined,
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
    :where([data-variant]) {
      margin: 0;
      color: var(--foreground);
    }

    [data-variant="title"] {
      font-size: var(--typography-xl);
      font-weight: 425;
      line-height: 1.08;
      letter-spacing: -0.035em;
      text-wrap: balance;
    }

    [data-variant="heading"] {
      font-size: var(--typography-lg);
      font-weight: 500;
      line-height: 1.2;
      letter-spacing: -0.025em;
      text-wrap: balance;
    }

    [data-variant="body"] {
      font-size: var(--typography-md);
      font-weight: 500;
      line-height: 1.5;
      letter-spacing: -0.01em;
      text-wrap: pretty;
    }

    [data-variant="caption"] {
      font-size: var(--typography-sm);
      font-weight: 400;
      line-height: 1.5;
      letter-spacing: 0.01em;
    }

    :where([data-muted]) {
      color: var(--muted-foreground);
    }
  }
</style>
