<script lang="ts">
  import { Dialog } from "../../../src/index"
</script>

<Dialog.Root>
  <Dialog.Trigger data-testid="trigger">Open dialog</Dialog.Trigger>
  <Dialog.Popup data-testid="popup">
    <Dialog.Close data-testid="close">Close dialog</Dialog.Close>
  </Dialog.Popup>
</Dialog.Root>
