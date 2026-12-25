<script lang="ts">
  import { Popover } from "../../../src/index"
</script>

<Popover.Root>
  <Popover.Trigger data-testid="trigger">Open popover</Popover.Trigger>
  <Popover.Popup data-testid="popup">
    <Popover.Close data-testid="close">Close popover</Popover.Close>
  </Popover.Popup>
</Popover.Root>
