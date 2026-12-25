<script lang="ts">
  import { Button, Popover } from "../../../src/index"

  const titleId = $props.id()
</script>

<Popover.Root>
  <Popover.Trigger class="custom-trigger" style="letter-spacing: 0.02em;" data-testid="trigger">
    {#snippet render(props)}
      <Button {...props}>Open popover</Button>
    {/snippet}
  </Popover.Trigger>

  <Popover.Popup aria-labelledby={titleId} data-testid="popup">
    <Popover.Title id={titleId} data-testid="title">Popover title</Popover.Title>
    <Popover.Close class="custom-close" data-testid="close">
      {#snippet render(props)}
        <Button {...props} variant="ghost">Close popover</Button>
      {/snippet}
    </Popover.Close>
  </Popover.Popup>
</Popover.Root>
