<script lang="ts">
  import { Dialog as VesselDialog } from "@iivanpopov/vessel"

  import type { DialogPopupProps } from "./types"

  import "./popup.css"

  let { class: className, ...external }: DialogPopupProps = $props()
</script>

<VesselDialog.Popup {...external} class={["nds-dialog-popup", className]} />
