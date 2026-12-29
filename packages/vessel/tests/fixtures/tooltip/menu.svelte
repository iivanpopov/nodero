<script lang="ts">
  import { Menu, Popover, Tooltip } from "../../../src/index"
</script>

<Tooltip.Root>
  <Popover.Root>
    <Tooltip.Trigger content="Group actions">
      {#snippet render(props)}
        <Menu.Trigger {...props} id="actions" data-testid="trigger">Actions</Menu.Trigger>
      {/snippet}
    </Tooltip.Trigger>
    <Menu.Popup data-testid="menu">
      <Menu.Item data-testid="item">Rename</Menu.Item>
    </Menu.Popup>
  </Popover.Root>
  <Tooltip.Popup data-testid="hint" />
</Tooltip.Root>
