<script lang="ts">
  import { Button, Dialog } from "../../../src/index"
</script>

<Dialog.Root>
  <Dialog.Trigger class="custom-trigger" style="letter-spacing: 0.02em;" data-testid="trigger">
    {#snippet render(props)}
      <Button {...props}>Open dialog</Button>
    {/snippet}
  </Dialog.Trigger>

  <Dialog.Popup data-testid="popup">
    <Dialog.Title data-testid="title">Dialog title</Dialog.Title>
    <Dialog.Close class="custom-close" data-testid="close">
      {#snippet render(props)}
        <Button {...props} variant="ghost">Close dialog</Button>
      {/snippet}
    </Dialog.Close>
  </Dialog.Popup>
</Dialog.Root>
