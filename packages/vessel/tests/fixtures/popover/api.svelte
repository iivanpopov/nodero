<script lang="ts">
  import { Popover } from "../../../src/index"

  let { onOpenChange }: Pick<Popover.RootProps, "onOpenChange"> = $props()
  let root: ReturnType<typeof Popover.Root>
  let open = $state(false)
</script>

<Popover.Root bind:this={root} bind:open {onOpenChange} mode="manual">
  <button type="button" data-testid="show" onclick={(event) => root.show(event.currentTarget)}>
    Show
  </button>
  <button type="button" data-testid="hide" onclick={() => root.hide()}>Hide</button>
  <button type="button" data-testid="toggle" onclick={(event) => root.toggle(event.currentTarget)}>
    Toggle
  </button>
  <button type="button" data-testid="bind" onclick={() => (open = !open)}>Bind</button>
  <output data-testid="state">{open}</output>
  <Popover.Popup data-testid="popup">Content</Popover.Popup>
</Popover.Root>
