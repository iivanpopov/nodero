<script lang="ts">
  import type { DialogRootProps } from "./types"
  import { setDialogContext } from "./context"

  const generatedId = $props.id()

  let { id, closedby = "any", children }: DialogRootProps = $props()

  let hasTitle = $state(false)
  let hasDescription = $state(false)

  setDialogContext({
    get id() {
      return id ?? generatedId
    },
    get titleId() {
      return `${id ?? generatedId}-title`
    },
    get descriptionId() {
      return `${id ?? generatedId}-description`
    },
    get closedby() {
      return closedby
    },
    get hasTitle() {
      return hasTitle
    },
    set hasTitle(value: boolean) {
      hasTitle = value
    },
    get hasDescription() {
      return hasDescription
    },
    set hasDescription(value: boolean) {
      hasDescription = value
    },
  })
</script>

{@render children?.()}
