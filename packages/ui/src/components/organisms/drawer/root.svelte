<script lang="ts">
  import type { DrawerRootProps } from "./types"
  import { setDrawerContext } from "./context"

  const generatedId = $props.id()

  let {
    id,
    side = "left",
    open = $bindable(false),
    onOpenChange,
    children,
  }: DrawerRootProps = $props()

  let handlers: { open: () => void; close: () => void } | undefined

  const rootId = $derived(id ?? generatedId)

  const setOpenState = (next: boolean) => {
    if (open === next) return
    open = next
    onOpenChange?.(next)
  }

  setDrawerContext({
    get id() {
      return rootId
    },
    get side() {
      return side
    },
    get isOpen() {
      return open
    },
    setOpenState,
    open() {
      handlers?.open()
    },
    close() {
      handlers?.close()
    },
    registerHandlers(next) {
      handlers = next
      return () => {
        if (handlers === next) handlers = undefined
      }
    },
  })
</script>

{@render children?.()}
