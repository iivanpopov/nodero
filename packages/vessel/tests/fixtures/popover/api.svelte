<script lang="ts">
  import { Popover } from "../../../src/index"

  let { ontoggle }: Pick<Popover.PopupProps, "ontoggle"> = $props()
  let root: ReturnType<typeof Popover.Root>
</script>

<Popover.Root bind:this={root} mode="manual">
  <button type="button" data-testid="show" onclick={(event) => root.show(event.currentTarget)}>
    Show
  </button>
  <button type="button" data-testid="hide" onclick={() => root.hide()}>Hide</button>
  <button type="button" data-testid="toggle" onclick={(event) => root.toggle(event.currentTarget)}>
    Toggle
  </button>
  <Popover.Popup data-testid="popup" {ontoggle}>Content</Popover.Popup>
</Popover.Root>
