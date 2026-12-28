<script lang="ts">
  import { Button as VesselButton } from "@iivanpopov/vessel"

  import type { ButtonProps } from "./types"

  let { variant = "outline", size = "md", class: className, ...external }: ButtonProps = $props()
</script>

<VesselButton
  {...external}
  data-variant={variant}
  data-size={size}
  class={["nds-button", className]}
/>

<style>
  @layer nds {
    :global {
      .nds-button {
        display: flex;
        gap: var(--spacing-sm);
        align-items: center;
        justify-content: center;
        width: 100%;
        max-width: 18rem;
        min-block-size: var(--control-md);
        padding-inline: var(--spacing-md);
        font-size: var(--control-font);
        line-height: 1;
        color: var(--foreground);
        white-space: nowrap;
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

        & [data-icon] {
          font-size: 1rem;
        }

        & [data-variant] {
          color: inherit;
        }

        &[data-size="sm"] {
          gap: var(--spacing-xs);
          min-block-size: var(--control-sm);
          padding-inline: var(--spacing-sm);
          font-size: var(--typography-sm);

          & [data-icon] {
            font-size: var(--icon-sm);
          }
        }

        &[data-size="lg"] {
          min-block-size: var(--control-lg);
          padding-inline: var(--spacing-lg);
          font-size: var(--typography-md);

          & [data-icon] {
            font-size: var(--icon-md);
          }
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
            scale: 0.98;
          }
        }

        &[data-variant="brand"] {
          font-weight: 500;
          color: var(--background);
          background-color: var(--brand);
          border-color: var(--brand);

          &:focus-visible {
            background-color: color-mix(in oklab, var(--brand) 88%, var(--foreground));
            border-color: var(--foreground);
          }

          &:hover:not(:disabled, [aria-disabled="true"]) {
            background-color: color-mix(in oklab, var(--brand) 88%, var(--foreground));
            border-color: color-mix(in oklab, var(--brand) 88%, var(--foreground));
          }

          &:active:not(:disabled, [aria-disabled="true"]) {
            background-color: color-mix(in oklab, var(--brand) 90%, var(--background));
            border-color: color-mix(in oklab, var(--brand) 90%, var(--background));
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

        &[data-variant="danger"] {
          color: var(--danger);
          border-color: var(--danger-border);

          &:focus-visible,
          &:hover:not(:disabled, [aria-disabled="true"]) {
            color: var(--danger);
            background-color: var(--danger-hover);
            border-color: var(--danger);
          }

          &:active:not(:disabled, [aria-disabled="true"]) {
            background-color: var(--danger-active);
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
