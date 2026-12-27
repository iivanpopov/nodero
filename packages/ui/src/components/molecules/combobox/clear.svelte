<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxClearProps } from "./types"

  let { class: className, ...external }: ComboboxClearProps = $props()
</script>

<VesselCombobox.Clear {...external} class={["nds-combobox-clear", className]} />

<style>
  @layer nds {
    :global {
      .nds-combobox-clear {
        display: grid;
        flex-shrink: 0;
        place-items: center;
        min-inline-size: var(--control-sm);
        min-block-size: var(--control-sm);
        color: var(--muted-foreground);
        cursor: pointer;
        background: transparent;
        border: 1px solid transparent;
        border-radius: var(--rounded-md);
        transition:
          color var(--transition-fast),
          background-color var(--transition-fast),
          border-color var(--transition-fast);

        &:hover:not(:disabled, [aria-disabled="true"]) {
          color: var(--foreground);
          background-color: var(--hover-subtle);
        }

        &:focus-visible {
          color: var(--foreground);
          outline: 2px solid transparent;
          background-color: var(--hover-subtle);
          border-color: var(--foreground);
        }

        &:disabled {
          pointer-events: none;
          opacity: 0.5;
        }

        &[aria-disabled="true"] {
          cursor: auto;
          opacity: 0.5;
        }
      }
    }
  }
</style>
