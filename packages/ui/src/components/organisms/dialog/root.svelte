<script lang="ts">
  import type { DialogRootProps } from "./types"
  import { setDialogContext } from "./context"

  const generatedId = $props.id()

  let { id, closedby = "any", children }: DialogRootProps = $props()

  setDialogContext({
    get id() {
      return id ?? generatedId
    },
    get closedby() {
      return closedby
    },
  })
</script>

{@render children?.()}
