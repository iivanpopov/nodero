<script lang="ts">
  import { Button as VesselButton } from "@iivanpopov/vessel"

  import type { ButtonProps } from "./types"

  let { variant = "secondary", size = "md", class: className, ...external }: ButtonProps = $props()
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
        font-weight: 500;
        line-height: 1;
        color: var(--foreground);
        white-space: nowrap;
        text-decoration: none;
        cursor: pointer;
        background: transparent;
        border: 1px solid transparent;
        border-radius: var(--radius-md);
        transition:
          color var(--transition-fast),
          background-color var(--transition-fast),
          border-color var(--transition-fast),
          scale var(--transition-fast);

        & [data-icon] {
          font-size: var(--icon-md);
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
          font-size: var(--control-font);

          & [data-icon] {
            font-size: var(--icon-md);
          }
        }

        &:focus-visible {
          outline: var(--focus-outline);
          outline-offset: 2px;
        }

        &:disabled {
          pointer-events: none;
          opacity: 0.45;
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.45;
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

        &[data-variant="primary"] {
          color: var(--foreground);
          background-color: var(--brand-surface);
          border-color: var(--brand-border);

          &:focus-visible {
            background-color: var(--brand-surface-hover);
            border-color: var(--brand-border);
          }

          &:hover:not(:disabled, [aria-disabled="true"]) {
            background-color: var(--brand-surface-hover);
            border-color: color-mix(in oklab, var(--brand) 65%, transparent);
          }

          &:active:not(:disabled, [aria-disabled="true"]) {
            background-color: color-mix(in oklab, var(--brand-surface) 90%, var(--background));
          }
        }

        &[data-variant="secondary"] {
          color: var(--foreground);
          background-color: var(--control);
          border-color: var(--border-control);

          &:focus-visible {
            border-color: var(--focus-border);
          }

          &:hover:not(:disabled, [aria-disabled="true"]) {
            background-color: color-mix(in oklab, var(--foreground) 6%, var(--control));
            border-color: var(--border-highlight);
          }
        }

        &[data-variant="danger"] {
          color: var(--danger);
          background-color: var(--danger-surface);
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
          }

          &:hover:not(:disabled, [aria-disabled="true"]),
          &[aria-current="page"],
          &[data-active] {
            color: var(--foreground);
          }

          &:hover:not(:disabled, [aria-disabled="true"]) {
            background-color: var(--hover-item);
          }

          &[aria-current="page"],
          &[data-active] {
            background-color: var(--hover-item);
          }
        }
      }
    }
  }
</style>
