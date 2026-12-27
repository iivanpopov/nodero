<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { SpinnerProps } from "./types"

  let { size = "sm", ...external }: SpinnerProps = $props()

  const isLabelled = $derived(Boolean(external["aria-label"] || external["aria-labelledby"]))

  const internal: HTMLAttributes<HTMLSpanElement> = $derived({
    class: "nds-spinner",
    "data-size": size,
    "aria-hidden": isLabelled ? undefined : "true",
    role: isLabelled ? "status" : undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

<span {...merged}></span>

<style>
  @layer nds {
    @keyframes nds-spin {
      to {
        rotate: 360deg;
      }
    }

    :global(.nds-spinner) {
      display: inline-block;
      flex-shrink: 0;
      width: var(--icon-sm);
      height: var(--icon-sm);
      border: 2px solid color-mix(in oklab, currentColor 28%, transparent);
      border-top-color: currentColor;
      border-radius: var(--rounded-full);
      animation: nds-spin 0.65s linear infinite;

      &[data-size="md"] {
        width: var(--icon-md);
        height: var(--icon-md);
      }

      &[data-size="lg"] {
        width: var(--icon-lg);
        height: var(--icon-lg);
      }
    }

    @media (prefers-reduced-motion: reduce) {
      :global(.nds-spinner) {
        animation: none;
      }
    }
  }
</style>
