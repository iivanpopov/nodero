<script lang="ts">
  import { Button, Menu } from "../../../src/index"

  interface Props {
    side?: Menu.Side
    align?: Menu.Align
    onLogout?: () => void
  }

  let { side = "bottom", align = "end", onLogout }: Props = $props()
</script>

<div style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;">
  <Menu.Root>
    <Menu.Trigger>
      {#snippet render(props)}
        <Button {...props} variant="ghost" data-testid="trigger">u***@example.com</Button>
      {/snippet}
    </Menu.Trigger>

    <Menu.Popup {side} {align} data-testid="popup">
      <Menu.Label data-testid="label">
        <span>Signed in as</span>
        <span>u***@example.com</span>
      </Menu.Label>
      <Menu.Separator data-testid="separator" />
      <Menu.Item data-testid="settings">Settings</Menu.Item>
      <Menu.Item disabled data-testid="disabled">Billing</Menu.Item>
      <Menu.Item variant="danger" data-testid="logout" onclick={onLogout}>Log out</Menu.Item>
    </Menu.Popup>
  </Menu.Root>
</div>
