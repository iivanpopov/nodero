<script lang="ts">
  import { AlertDialog as VesselAlertDialog } from "@iivanpopov/vessel"

  import type { AlertDialogPopupProps } from "./types"

  import "../dialog/popup.css"

  let { class: className, ...external }: AlertDialogPopupProps = $props()
</script>

<VesselAlertDialog.Popup {...external} class={["nds-dialog-popup", className]} />
