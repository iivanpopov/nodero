<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxItemProps } from "./types"

  let { class: className, ...external }: ComboboxItemProps = $props()
</script>

<VesselCombobox.Item {...external} class={["nds-combobox-item", className]} />

<style>
  @layer nds {
    :global {
      .nds-combobox-item {
        display: flex;
        gap: var(--spacing-sm);
        align-items: center;
        justify-content: space-between;
        width: 100%;
        min-block-size: var(--control-sm);
        padding-inline: var(--spacing-sm);
        font-size: var(--typography-sm);
        line-height: 1;
        color: var(--muted-foreground);
        text-align: start;
        letter-spacing: 0.01em;
        white-space: nowrap;
        cursor: pointer;
        user-select: none;
        background: transparent;
        border: 1px solid transparent;
        border-radius: var(--radius-md);
        transition:
          color var(--transition-fast),
          background-color var(--transition-fast);

        &[hidden] {
          display: none;
        }

        & [data-icon] {
          flex-shrink: 0;
          font-size: var(--icon-sm);
        }

        &[data-selected] {
          color: var(--foreground);
        }

        &[data-highlighted]:not([aria-disabled="true"]),
        &:focus-visible {
          color: var(--foreground);
          background-color: var(--hover);
        }

        &:active:not([aria-disabled="true"]) {
          background-color: color-mix(in oklab, var(--foreground) 10%, transparent);
        }

        &:focus-visible {
          outline: 2px solid transparent;
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.5;
        }
      }
    }
  }
</style>
