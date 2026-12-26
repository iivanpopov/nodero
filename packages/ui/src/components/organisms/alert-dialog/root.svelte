<script lang="ts">
  import type { AlertDialogRootProps } from "./types"
  import { Root as DialogRoot } from "../dialog"

  // WHY: Alert dialogs require explicit dismissal or Escape, never accidental backdrop clicks.
  let { id, closedby = "closerequest", children }: AlertDialogRootProps = $props()
</script>

<DialogRoot {id} {closedby}>
  {@render children?.()}
</DialogRoot>
