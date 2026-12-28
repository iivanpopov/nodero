<script lang="ts">
  import { Button as VesselButton } from "@iivanpopov/vessel"

  import type { IconButtonProps } from "./types"

  let { variant = "ghost", size = "md", class: className, ...external }: IconButtonProps = $props()
</script>

<VesselButton
  {...external}
  data-variant={variant}
  data-size={size}
  class={["nds-icon-button", className]}
/>

<style>
  @layer nds {
    :global {
      .nds-icon-button {
        display: inline-grid;
        flex-shrink: 0;
        place-items: center;
        min-inline-size: var(--control-md);
        min-block-size: var(--control-md);
        font-size: var(--icon-md);
        color: var(--foreground);
        text-decoration: none;
        cursor: pointer;
        background: transparent;
        border: 1px solid transparent;
        border-radius: var(--rounded-md);
        transition:
          color var(--transition-fast),
          background-color var(--transition-fast),
          border-color var(--transition-fast),
          scale var(--transition-fast);

        &[data-size="sm"] {
          min-inline-size: var(--control-sm);
          min-block-size: var(--control-sm);
          font-size: var(--icon-sm);
        }

        &[data-size="lg"] {
          min-inline-size: var(--control-lg);
          min-block-size: var(--control-lg);
          font-size: var(--icon-lg);
        }

        &:focus-visible {
          outline: 2px solid transparent;
        }

        &:disabled {
          pointer-events: none;
          opacity: 0.5;
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.5;
        }

        &:active:not(
            :disabled,
            [aria-disabled="true"],
            [aria-haspopup],
            [popovertarget],
            [aria-expanded]
          ) {
          @media (prefers-reduced-motion: no-preference) {
            scale: 0.96;
          }
        }

        &[data-variant="outline"] {
          color: var(--foreground);
          border-color: var(--border);

          &:focus-visible {
            border-color: var(--foreground);
          }

          &:hover:not(:disabled, [aria-disabled="true"]) {
            border-color: var(--border-highlight);
          }
        }

        &[data-variant="ghost"] {
          color: var(--muted-foreground);

          &:focus-visible {
            color: var(--foreground);
            background-color: var(--hover-subtle);
            border-color: var(--foreground);
          }

          &:hover:not(:disabled, [aria-disabled="true"]),
          &[aria-current="page"],
          &[data-active] {
            color: var(--foreground);
          }

          &:hover:not(:disabled, [aria-disabled="true"]) {
            background-color: var(--hover-subtle);
          }

          &[aria-current="page"],
          &[data-active] {
            background-color: var(--surface);
          }
        }
      }
    }
  }
</style>
