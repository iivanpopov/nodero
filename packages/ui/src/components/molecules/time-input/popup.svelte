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
        flex-direction: row;
        gap: 0;
        min-inline-size: 0;
        block-size: fit-content;
        padding: 0;
        overflow: hidden;

        &:focus-visible {
          outline: none;
        }
      }
    }
  }
</style>
