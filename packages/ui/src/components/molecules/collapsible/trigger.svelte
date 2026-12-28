<script lang="ts">
  import { Collapsible } from "@iivanpopov/vessel"

  import type { CollapsibleTriggerProps } from "./types"

  let { class: className, ...external }: CollapsibleTriggerProps = $props()
</script>

<Collapsible.Trigger {...external} class={["nds-collapsible-trigger", className]} />

<style>
  @layer nds {
    :global {
      .nds-collapsible-trigger {
        --collapsible-chevron: url("data:image/svg+xml;utf8,<svg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 24 24' fill='none' stroke='black' stroke-width='2' stroke-linecap='round' stroke-linejoin='round'><polyline points='6 9 12 15 18 9'/></svg>");

        display: flex;
        gap: var(--spacing-xs);
        align-items: center;
        min-block-size: var(--control-sm);
        cursor: pointer;
        user-select: none;
        list-style: none;
        border-radius: var(--rounded-md);

        &::-webkit-details-marker {
          display: none;
        }

        &::before {
          flex-shrink: 0;
          inline-size: var(--icon-sm);
          aspect-ratio: 1;
          content: "";
          background-color: var(--muted-foreground);
          mask: var(--collapsible-chevron) no-repeat center / contain;
          rotate: -90deg;
          transition: rotate var(--transition-fast) ease;
        }

        &[data-open]::before {
          rotate: 0deg;
        }

        &:hover:not([aria-disabled="true"]) {
          background-color: var(--hover-subtle);
        }

        &:focus-visible {
          outline: 2px solid var(--foreground);
          outline-offset: -2px;
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.5;
        }
      }

      @media (prefers-reduced-motion: reduce) {
        .nds-collapsible-trigger::before {
          transition: none;
        }
      }
    }
  }
</style>
