<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxItemIndicatorProps } from "./types"

  let { class: className, ...external }: ComboboxItemIndicatorProps = $props()
</script>

<VesselCombobox.ItemIndicator {...external} class={["nds-combobox-item-indicator", className]} />

<style>
  @layer nds {
    :global(.nds-combobox-item-indicator) {
      display: inline-flex;
      flex-shrink: 0;
      align-items: center;
      margin-inline-start: auto;
      color: var(--foreground);
    }
  }
</style>
