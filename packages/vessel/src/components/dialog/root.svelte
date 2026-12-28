<script lang="ts">
  import type { DialogRootProps } from "./types"
  import { DialogRootState, setDialogContext } from "./dialog.svelte"

  const generatedId = $props.id()

  let { id, closedby = "any", children }: DialogRootProps = $props()

  const state = new DialogRootState({
    id: () => id ?? generatedId,
    closedby: () => closedby,
  })

  setDialogContext(state)
</script>

{@render children?.()}
