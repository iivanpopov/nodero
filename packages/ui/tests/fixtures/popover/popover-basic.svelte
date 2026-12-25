<script lang="ts">
  import { Popover } from "../../../src/index"

  interface Props {
    mode?: Popover.Mode
    action?: "toggle" | "show" | "hide"
    side?: Popover.Side
    align?: Popover.Align
    sideOffset?: number
    triggerStyle?: string
  }

  let { mode, action, side, align, sideOffset, triggerStyle }: Props = $props()

  const titleId = $props.id()
  const descriptionId = `${titleId}-description`
</script>

<div style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;">
  <Popover.Root {mode}>
    <Popover.Trigger {action} style={triggerStyle} data-testid="trigger">
      Open popover
    </Popover.Trigger>

    <Popover.Popup
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
      {side}
      {align}
      {sideOffset}
      data-testid="popup"
    >
      <Popover.Title id={titleId} data-testid="title">Popover title</Popover.Title>
      <Popover.Description id={descriptionId} data-testid="description">
        Popover content with enough width to test alignment cleanly.
      </Popover.Description>
      <Popover.Close data-testid="close">Close popover</Popover.Close>
    </Popover.Popup>
  </Popover.Root>
</div>
