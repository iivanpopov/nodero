<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxEmptyProps } from "./types"

  let { class: className, ...external }: ComboboxEmptyProps = $props()
</script>

<VesselCombobox.Empty {...external} class={["nds-combobox-empty", className]} />

<style>
  @layer nds {
    :global {
      .nds-combobox-empty {
        padding: var(--spacing-md) var(--spacing-sm);
        font-size: var(--typography-sm);
        color: var(--muted-foreground);
        text-align: center;

        &[hidden] {
          display: none;
        }
      }
    }
  }
</style>
