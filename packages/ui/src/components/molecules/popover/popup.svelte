<script lang="ts">
  import { Popover as VesselPopover } from "@iivanpopov/vessel"

  import type { PopoverPopupProps } from "./types"

  import "./popup.css"

  let { class: className, ...external }: PopoverPopupProps = $props()
</script>

<VesselPopover.Popup {...external} class={["nds-popover-popup", className]} />
