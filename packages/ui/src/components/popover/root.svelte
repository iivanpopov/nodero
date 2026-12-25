<script lang="ts">
  import type { PopoverRootProps } from "./types"
  import { setPopoverContext } from "./context"

  const generatedId = $props.id()

  let { id, mode = "auto", children }: PopoverRootProps = $props()

  let hasTitle = $state(false)
  let hasDescription = $state(false)
  let isOpen = $state(false)
  let openByKeyboard = false

  setPopoverContext({
    get id() {
      return id ?? generatedId
    },
    get triggerId() {
      return `${id ?? generatedId}-trigger`
    },
    get titleId() {
      return `${id ?? generatedId}-title`
    },
    get descriptionId() {
      return `${id ?? generatedId}-description`
    },
    get mode() {
      return mode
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
