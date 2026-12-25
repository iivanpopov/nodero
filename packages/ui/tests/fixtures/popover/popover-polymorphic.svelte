<script lang="ts">
  import { Button, Popover } from "../../../src/index"
</script>

<Popover.Root>
  <Popover.Trigger class="custom-trigger" style="letter-spacing: 0.02em;" data-testid="trigger">
    {#snippet render(props)}
      <Button {...props}>Open popover</Button>
    {/snippet}
  </Popover.Trigger>

  <Popover.Popup data-testid="popup">
    <Popover.Title data-testid="title">Popover title</Popover.Title>
    <Popover.Close class="custom-close" data-testid="close">
      {#snippet render(props)}
        <Button {...props} variant="ghost">Close popover</Button>
      {/snippet}
    </Popover.Close>
  </Popover.Popup>
</Popover.Root>
