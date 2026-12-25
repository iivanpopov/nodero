<script lang="ts">
  import { resolve } from "$app/paths"
  import { Button, Menu, Typography } from "@nodero/ui"

  import IconLogout from "~icons/hugeicons/logout-01"
  import IconSliders from "~icons/hugeicons/sliders-horizontal"
  import IconUserCircle from "~icons/hugeicons/user-circle"

  import { maskEmail } from "#common/lib/email.ts"
  import { logout } from "#routes/_/lib/session.ts"

  interface Props {
    email: string
  }

  let { email }: Props = $props()

  const handleLogout = async () => {
    await logout()
    window.location.assign(resolve("/auth"))
  }
</script>

<div class="root">
  <Menu.Root>
    <Menu.Trigger>
      {#snippet render(triggerProps)}
        <Button {...triggerProps} variant="ghost" class="trigger" aria-label="Account menu">
          <span class="icon">
            <IconUserCircle />
          </span>
          <Typography muted variant="caption" class="email">
            {maskEmail(email)}
          </Typography>
        </Button>
      {/snippet}
    </Menu.Trigger>

    <Menu.Popup side="bottom" align="end" class="popup">
      <Menu.Label>
        <Typography muted variant="caption">Signed in as</Typography>
        <Typography variant="caption" class="email">{email}</Typography>
      </Menu.Label>
      <Menu.Separator />
      <Menu.Item>
        {#snippet render(itemProps)}
          <a {...itemProps} href={resolve("/(protected)/settings")}>
            <IconSliders />
            Preferences
          </a>
        {/snippet}
      </Menu.Item>
      <Menu.Item variant="danger" onclick={handleLogout}>
        <IconLogout />
        Log out
      </Menu.Item>
    </Menu.Popup>
  </Menu.Root>
</div>

<style>
  .root {
    .icon {
      display: none;
      align-items: center;
      font-size: var(--icon-md);
      color: var(--muted-foreground);
    }

    :global(.popup .email) {
      font-weight: 500;
    }

    @media (width < 40rem) {
      .icon {
        display: inline-flex;
      }

      :global(.trigger .email) {
        display: none;
      }

      :global(.nds-button.trigger) {
        min-inline-size: var(--control-md);
        width: auto;
        padding-inline: var(--spacing-sm);
      }
    }
  }
</style>
