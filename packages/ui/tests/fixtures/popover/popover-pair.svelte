<script lang="ts">
  import { Popover } from "../../../src/index"

  interface Props {
    firstMode?: Popover.Mode
    secondMode?: Popover.Mode
  }

  let { firstMode = "auto", secondMode = "auto" }: Props = $props()

  const id = $props.id()
</script>

<div style="display: flex; justify-content: space-between; width: 100%; padding: 24px;">
  <Popover.Root mode={firstMode}>
    <Popover.Trigger data-testid="first-trigger">Open first</Popover.Trigger>
    <Popover.Popup aria-describedby={`${id}-first`} data-testid="first-popup">
      <Popover.Description id={`${id}-first`}>First content</Popover.Description>
      <Popover.Close data-testid="first-close">Close first</Popover.Close>
    </Popover.Popup>
  </Popover.Root>

  <Popover.Root mode={secondMode}>
    <Popover.Trigger data-testid="second-trigger">Open second</Popover.Trigger>
    <Popover.Popup aria-describedby={`${id}-second`} data-testid="second-popup">
      <Popover.Description id={`${id}-second`}>Second content</Popover.Description>
      <Popover.Close data-testid="second-close">Close second</Popover.Close>
    </Popover.Popup>
  </Popover.Root>
</div>
