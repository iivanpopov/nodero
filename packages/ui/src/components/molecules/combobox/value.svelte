<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxValueProps } from "./types"

  let { class: className, ...external }: ComboboxValueProps = $props()
</script>

<VesselCombobox.Value {...external} class={["nds-combobox-value", className]} />

<style>
  @layer nds {
    :global {
      .nds-combobox-value {
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;

        &[data-placeholder] {
          color: var(--muted-foreground);
        }
      }
    }
  }
</style>
