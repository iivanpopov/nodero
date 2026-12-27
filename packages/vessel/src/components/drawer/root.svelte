<script lang="ts">
  import type { DrawerRootProps } from "./types"
  import { DrawerRootState, setDrawerContext } from "./drawer.svelte"

  const generatedId = $props.id()

  let {
    id,
    side = "left",
    open = $bindable(false),
    onOpenChange,
    children,
  }: DrawerRootProps = $props()

  const setOpenState = (next: boolean) => {
    if (open === next) return
    open = next
    onOpenChange?.(next)
  }

  const state = new DrawerRootState({
    id: () => id ?? generatedId,
    side: () => side,
    open: () => open,
    setOpen: setOpenState,
  })

  setDrawerContext(state)

  $effect(() => {
    const isOpen = open
    const dialog = state.dialog
    if (!dialog) return
    if (isOpen && !dialog.open) {
      state.show()
    } else if (!isOpen && dialog.open) {
      state.close()
    }
  })
</script>

{@render children?.()}
