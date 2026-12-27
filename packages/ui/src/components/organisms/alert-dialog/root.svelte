<script lang="ts">
  import { AlertDialog as VesselAlertDialog } from "@iivanpopov/vessel"

  import type { AlertDialogRootProps } from "./types"

  let { ...external }: AlertDialogRootProps = $props()
</script>

<VesselAlertDialog.Root {...external} />
