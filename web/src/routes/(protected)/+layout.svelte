<script lang="ts">
  import { page } from "$app/state"
  import { Button, IconButton, Typography } from "@nodero/ui"

  import IconBan from "~icons/hugeicons/ban"
  import IconHome from "~icons/hugeicons/home-09"
  import IconLaptop from "~icons/hugeicons/laptop"
  import IconPanelLeft from "~icons/hugeicons/panel-left"

  import { maskEmail } from "#common/lib/email.ts"

  import type { LayoutProps } from "./$types"

  let { children, data }: LayoutProps = $props()

  const NAV_ITEMS = [
    { href: "/", label: "Home", icon: IconHome },
    { href: "/devices", label: "Device groups", icon: IconLaptop },
    { href: "/rules", label: "Rule groups", icon: IconBan },
  ] as const

  let email = $derived(maskEmail(data.user.email))
</script>

<div class="root">
  <header>
    <a href="/" class="logo" aria-label="Nodero Home">
      <img src="/favicon.svg" alt="Nodero logo" width="20" height="20" />
    </a>

    <div class="actions">
      <Button variant="ghost" title="Toggle email visibility">
        <Typography muted variant="caption">
          {email}
        </Typography>
      </Button>
    </div>
  </header>

  <aside>
    <nav>
      {#each NAV_ITEMS as item (item.href)}
        <IconButton>
          {#snippet render(props)}
            <a
              {...props}
              href={item.href}
              title={item.label}
              aria-label={item.label}
              aria-current={page.url.pathname === item.href ? "page" : null}
            >
              <item.icon />
            </a>
          {/snippet}
        </IconButton>
      {/each}
    </nav>

    <IconButton variant="ghost" title="Toggle sidebar">
      <IconPanelLeft />
    </IconButton>
  </aside>

  <main>
    {@render children()}
  </main>
</div>

<style>
  .root {
    --sidebar-width: 53px;

    display: grid;
    grid-template:
      "header header" var(--sidebar-width)
      "aside main" minmax(0, 1fr)
      / var(--sidebar-width) 1fr;
    height: 100dvh;
    overflow: hidden;
  }

  header {
    display: flex;
    grid-area: header;
    align-items: center;
    justify-content: space-between;
    padding-right: var(--spacing-sm);
    border-bottom: 1px solid var(--border);

    .logo {
      display: grid;
      flex-shrink: 0;
      place-items: center;
      width: var(--sidebar-width);
      padding-right: 1px;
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
    align-items: center;
    justify-content: space-between;
    padding-block: var(--spacing-sm);
    overflow-y: auto;
    border-right: 1px solid var(--border);

    nav {
      display: flex;
      flex-direction: column;
      gap: var(--spacing-xs);
      align-items: center;
    }
  }

  main {
    grid-area: main;
    min-width: 0;
    padding: var(--spacing-lg);
    overflow-y: auto;
  }
</style>
