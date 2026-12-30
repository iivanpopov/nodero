<script lang="ts">
  import { Menu as VesselMenu } from "@iivanpopov/vessel"

  import type { MenuItemProps } from "./types"

  let { variant = "default", class: className, ...external }: MenuItemProps = $props()
</script>

<VesselMenu.Item {...external} data-variant={variant} class={["nds-menu-item", className]} />

<style>
  @layer nds {
    :global {
      .nds-menu-item {
        display: flex;
        gap: var(--spacing-sm);
        align-items: center;
        width: 100%;
        min-block-size: var(--control-sm);
        padding-inline: var(--spacing-sm);
        font-size: var(--typography-sm);
        line-height: 1;
        color: var(--muted-foreground);
        text-align: start;
        letter-spacing: 0.01em;
        white-space: nowrap;
        text-decoration: none;
        cursor: pointer;
        background: transparent;
        border: 1px solid transparent;
        border-radius: var(--radius-md);
        transition:
          color var(--transition-fast),
          background-color var(--transition-fast),
          border-color var(--transition-fast);

        & [data-icon] {
          font-size: var(--icon-sm);
        }

        &:hover:not(:disabled, [aria-disabled="true"]),
        &:focus-visible {
          color: var(--foreground);
          background-color: var(--hover);
        }

        &:active:not(:disabled, [aria-disabled="true"]) {
          background-color: color-mix(in oklab, var(--foreground) 10%, transparent);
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

        &[data-variant="danger"] {
          color: var(--danger);

          &:focus-visible,
          &:hover:not(:disabled, [aria-disabled="true"]) {
            color: var(--danger);
            background-color: color-mix(in oklab, var(--danger) 18%, transparent);
          }

          &:active:not(:disabled, [aria-disabled="true"]) {
            background-color: color-mix(in oklab, var(--danger) 24%, transparent);
          }
        }
      }
    }
  }
</style>
