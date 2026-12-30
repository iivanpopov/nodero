<script lang="ts">
  import { TimeInput as VesselTimeInput } from "@iivanpopov/vessel"

  import type { TimeInputPopupProps } from "./types"

  import "../popover/popup.css"

  let { class: className, ...external }: TimeInputPopupProps = $props()
</script>

<VesselTimeInput.Popup
  {...external}
  class={["nds-popover-popup", "nds-time-input-popup", className]}
/>

<style>
  @layer nds {
    :global {
      .nds-popover-popup.nds-time-input-popup {
        grid-template-columns: repeat(2, 3.75rem);
        gap: 0;
        min-inline-size: 0;
        padding: 0;
        overflow: hidden;

        &:popover-open {
          display: grid;
        }

        &:focus-visible {
          outline: none;
        }
      }
    }
  }
</style>
