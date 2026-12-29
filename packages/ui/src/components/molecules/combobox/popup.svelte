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
        min-inline-size: min(anchor-size(inline), calc(100dvw - 16px));
        max-inline-size: calc(100dvw - 16px);
        padding: var(--spacing-xs);

        &:focus-visible {
          outline: none;
        }
      }
    }
  }
</style>
