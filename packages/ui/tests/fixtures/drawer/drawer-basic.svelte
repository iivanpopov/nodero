<script lang="ts">
  import { Button, Drawer } from "../../../src/index"

  interface Props {
    side?: Drawer.Side
  }

  let { side = "left" }: Props = $props()

  const titleId = $props.id()
  const descriptionId = `${titleId}-description`
</script>

<div style="min-height: 100dvh; padding: 24px;">
  <Drawer.Root {side}>
    <Drawer.Trigger data-testid="trigger">
      {#snippet render(triggerProps)}
        <Button {...triggerProps}>Open drawer</Button>
      {/snippet}
    </Drawer.Trigger>

    <Drawer.Popup aria-labelledby={titleId} aria-describedby={descriptionId} data-testid="popup">
      <div
        style="display: flex; align-items: center; justify-content: space-between; padding: 16px;"
      >
        <Drawer.Title id={titleId} data-testid="title">Navigation</Drawer.Title>
        <Drawer.Close data-testid="close">
          {#snippet render(closeProps)}
            <Button {...closeProps} variant="ghost" autofocus>Close</Button>
          {/snippet}
        </Drawer.Close>
      </div>
      <Drawer.Description id={descriptionId} data-testid="description">
        Drawer navigation links.
      </Drawer.Description>
    </Drawer.Popup>
  </Drawer.Root>
</div>
