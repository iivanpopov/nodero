<script lang="ts">
  import { page } from "$app/state"
  import { Button, Menu, Typography } from "@nodero/ui"

  import IconBan from "~icons/hugeicons/ban"
  import IconHome from "~icons/hugeicons/home-09"
  import IconLaptop from "~icons/hugeicons/laptop"
  import IconLogout from "~icons/hugeicons/logout-01"
  import IconPanelLeft from "~icons/hugeicons/panel-left"
  import IconSettings from "~icons/hugeicons/settings-01"

  import { postApiV1AuthLogout } from "#api"
  import { maskEmail } from "#common/lib/email.ts"
  import { LOCALSTORAGE_SESSION_TOKEN } from "#routes/_/constants/session.ts"

  import type { LayoutProps } from "./$types"

  let { children, data }: LayoutProps = $props()

  const NAV_ITEMS = [
    { href: "/", label: "Home", icon: IconHome },
    { href: "/devices", label: "Device groups", icon: IconLaptop },
    { href: "/rules", label: "Rule groups", icon: IconBan },
  ] as const

  let email = $derived(maskEmail(data.user.email))
  let isExpanded = $state(false)
  let isLoggingOut = $state(false)

  const handleLogout = async () => {
    isLoggingOut = true
    try {
      await postApiV1AuthLogout({ throwOnError: false })
    } finally {
      localStorage.removeItem(LOCALSTORAGE_SESSION_TOKEN)
      window.location.assign("/auth")
    }
  }
</script>

<div class="root" data-expanded={isExpanded || undefined}>
  <header>
    <a href="/" class="logo">
      <img src="/favicon.svg" alt="Nodero home" width="20" height="20" />
    </a>

    <div class="actions">
      <Menu.Root>
        <Menu.Trigger>
          {#snippet render(props)}
            <Button {...props} variant="ghost">
              <Typography muted variant="caption">
                {email}
              </Typography>
            </Button>
          {/snippet}
        </Menu.Trigger>

        <Menu.Popup side="bottom" align="end">
          <Menu.Label>
            <Typography muted variant="caption">Signed in as</Typography>
            <Typography variant="caption" class="menu-email">{data.user.email}</Typography>
          </Menu.Label>
          <Menu.Separator />
          <Menu.Item>
            {#snippet render(props)}
              <a {...props} href="/settings">
                <IconSettings />
                Settings
              </a>
            {/snippet}
          </Menu.Item>
          <Menu.Item variant="danger" disabled={isLoggingOut} onclick={handleLogout}>
            <IconLogout />
            Log out
          </Menu.Item>
        </Menu.Popup>
      </Menu.Root>
    </div>
  </header>

  <aside>
    <nav aria-label="Primary">
      <ul>
        {#each NAV_ITEMS as item (item.href)}
          <li>
            <Button variant="ghost" class="nav-item">
              {#snippet render(props)}
                <a
                  {...props}
                  href={item.href}
                  aria-label={isExpanded ? null : item.label}
                  aria-current={page.url.pathname === item.href ? "page" : null}
                >
                  <item.icon />
                  <span class="nav-label" aria-hidden={!isExpanded || undefined}>{item.label}</span>
                </a>
              {/snippet}
            </Button>
          </li>
        {/each}
      </ul>
    </nav>

    <div class="aside-footer">
      <Button variant="ghost" class="nav-item">
        {#snippet render(props)}
          <a
            {...props}
            href="/settings"
            aria-label={isExpanded ? null : "Settings"}
            aria-current={page.url.pathname === "/settings" ? "page" : null}
          >
            <IconSettings />
            <span class="nav-label" aria-hidden={!isExpanded || undefined}>Settings</span>
          </a>
        {/snippet}
      </Button>

      <Button
        variant="ghost"
        class="nav-item"
        aria-label={isExpanded ? "Collapse sidebar" : "Expand sidebar"}
        aria-expanded={isExpanded}
        onclick={() => (isExpanded = !isExpanded)}
      >
        <IconPanelLeft />
        <span class="nav-label" aria-hidden={!isExpanded || undefined}>
          {isExpanded ? "Collapse" : "Expand"}
        </span>
      </Button>
    </div>
  </aside>

  <main>
    <div class="content">
      {@render children()}
    </div>
  </main>
</div>

<style>
  .root {
    --sidebar-collapsed: 53px;
    --sidebar-expanded: 220px;
    --sidebar-width: var(--sidebar-collapsed);

    display: grid;
    grid-template:
      "header header" var(--sidebar-collapsed)
      "aside main" minmax(0, 1fr)
      / var(--sidebar-width) 1fr;
    height: 100dvh;
    overflow: hidden;
    transition: grid-template-columns 0.18s ease;

    &[data-expanded] {
      --sidebar-width: var(--sidebar-expanded);

      .nav-label {
        opacity: 1;
      }
    }
  }

  header {
    display: flex;
    grid-area: header;
    align-items: center;
    justify-content: space-between;
    padding-inline-end: var(--spacing-sm);
    border-bottom: 1px solid var(--border);

    .logo {
      display: grid;
      flex-shrink: 0;
      place-items: center;
      width: var(--sidebar-collapsed);
      padding-inline-end: 1px;
    }

    .actions {
      display: flex;
      gap: var(--spacing-sm);
      align-items: center;
    }
  }

  aside {
    display: flex;
    flex-direction: column;
    grid-area: aside;
    justify-content: space-between;
    padding: var(--spacing-sm);
    overflow: hidden auto;
    border-inline-end: 1px solid var(--border);

    nav ul,
    .aside-footer {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
    }

    nav ul {
      list-style: none;
    }
  }

  .nav-label {
    overflow: hidden;
    line-height: 1.5;
    text-overflow: ellipsis;
    opacity: 0;
    transition: opacity 0.12s ease;
  }

  main {
    grid-area: main;
    min-width: 0;
    padding: var(--spacing-xl) var(--spacing-lg);
    overflow-y: auto;
  }

  .content {
    width: 100%;
    max-width: 75rem;
    margin-inline: auto;
  }

  :global(.nav-item) {
    justify-content: flex-start;
    padding-inline: 8px;
    overflow: hidden;

    :global([data-icon]) {
      flex-shrink: 0;
      font-size: var(--icon-md);
    }
  }

  :global(.menu-email) {
    font-weight: 500;
  }

  @media (prefers-reduced-motion: reduce) {
    .root,
    .nav-label {
      transition: none;
    }
  }
</style>
