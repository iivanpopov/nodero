<script lang="ts">
  import { Combobox as VesselCombobox } from "@iivanpopov/vessel"

  import type { ComboboxPopupProps } from "./types"

  import "../popover/popup.css"

  let { class: className, ...external }: ComboboxPopupProps = $props()
</script>

<VesselCombobox.Popup
  {...external}
  class={["nds-popover-popup", "nds-combobox-popup", className]}
/>

<style>
  @layer nds {
    :global {
      .nds-popover-popup.nds-combobox-popup {
        gap: var(--spacing-xs);
        min-width: 14rem;
        padding: var(--spacing-xs);

        &:focus-visible {
          outline: none;
        }
      }
    }
  }
</style>
