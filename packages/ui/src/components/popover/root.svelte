<script lang="ts">
  import type { PopoverRootProps } from "./types"
  import { setPopoverContext } from "./context"

  const generatedId = $props.id()

  let { id, mode = "auto", children }: PopoverRootProps = $props()

  let isOpen = $state(false)
  let openByKeyboard = false

  setPopoverContext({
    get id() {
      return id ?? generatedId
    },
    get triggerId() {
      return `${id ?? generatedId}-trigger`
    },
    get mode() {
      return mode
    },
    get isOpen() {
      return isOpen
    },
    set isOpen(value: boolean) {
      isOpen = value
    },
    get openByKeyboard() {
      return openByKeyboard
    },
    set openByKeyboard(value: boolean) {
      openByKeyboard = value
    },
  })
</script>

{@render children?.()}
