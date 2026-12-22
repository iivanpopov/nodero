<script lang="ts">
  import { page } from "$app/state"
  import { Button, IconButton, Typography } from "@nodero/ui"

  import IconBan from "~icons/hugeicons/ban"
  import IconHome from "~icons/hugeicons/home-09"
  import IconLaptop from "~icons/hugeicons/laptop"
  import IconPanelLeft from "~icons/hugeicons/panel-left"

  import { maskEmail } from "#lib/utils"

  import type { LayoutProps } from "./$types"

  let { children, data }: LayoutProps = $props()

  const navItems = [
    { href: "/", label: "Home", icon: IconHome },
    { href: "/devices", label: "Device groups", icon: IconLaptop },
    { href: "/rules", label: "Rule groups", icon: IconBan },
  ] as const

  let shouldShowEmail = $state(false)
  let maskedEmail = $derived(maskEmail(data.user.email))
  let timeout: ReturnType<typeof setTimeout> | undefined

  const handleShowEmail = () => {
    shouldShowEmail = !shouldShowEmail
    clearTimeout(timeout)

    timeout = setTimeout(() => {
      shouldShowEmail = false
    }, 1000)
  }
</script>

<div class="layout">
  <header>
    <a href="/" class="logo" aria-label="Nodero Home">
      <img src="/favicon.svg" alt="Nodero logo" width="20" height="20" />
    </a>

    <div class="right">
      <Button variant="ghost" onclick={handleShowEmail} title="Toggle email visibility">
        <Typography muted variant="caption">
          {shouldShowEmail ? data.user.email : maskedEmail}
        </Typography>
      </Button>
    </div>
  </header>

  <aside>
    <nav>
      {#each navItems as item (item.href)}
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
  .layout {
    --sidebar-width: 53px;

    display: grid;
    grid-template-columns: var(--sidebar-width) 1fr;
    grid-template-rows: var(--sidebar-width) minmax(0, 1fr);
    grid-template-areas:
      "header header"
      "aside main";
    height: 100dvh;
    overflow: hidden;
  }

  header {
    grid-area: header;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border);
    padding-right: var(--spacing-sm);

    .logo {
      width: var(--sidebar-width);
      padding-right: 1px;
      display: grid;
      place-items: center;
      flex-shrink: 0;
    }

    .right {
      display: flex;
      align-items: center;
      gap: var(--spacing-sm);
    }
  }

  aside {
    grid-area: aside;
    border-right: 1px solid var(--border);
    padding-block: var(--spacing-sm);
    overflow-y: auto;
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-direction: column;

    nav {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--spacing-xs);
    }
  }

  main {
    grid-area: main;
    padding: var(--spacing-lg);
    overflow-y: auto;
    min-width: 0;
  }
</style>
