<script lang="ts">
  import { Tooltip as VesselTooltip } from "@iivanpopov/vessel"

  import type { TooltipPopupProps } from "./types"

  import "./popup.css"

  let { class: className, ...external }: TooltipPopupProps = $props()
</script>

<VesselTooltip.Popup {...external} class={["nds-tooltip", className]} />
