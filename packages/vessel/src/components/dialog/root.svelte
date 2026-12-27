<script lang="ts">
  import type { DialogRootProps } from "./types"
  import { DialogRootState, setDialogContext } from "./dialog.svelte"

  const generatedId = $props.id()

  let { id, closedby = "any", children }: DialogRootProps = $props()

  setDialogContext(
    new DialogRootState({
      id: () => id ?? generatedId,
      closedby: () => closedby,
    }),
  )
</script>

{@render children?.()}
