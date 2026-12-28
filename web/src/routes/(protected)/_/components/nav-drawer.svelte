<script lang="ts">
  import { resolve } from "$app/paths"
  import { page } from "$app/state"
  import { Button, Drawer, IconButton } from "@nodero/ui"

  import IconCancel from "~icons/hugeicons/cancel-01"

  import { getWorkspaceNavItems, isNavItemActive } from "../lib/navigation.ts"
  import { getWorkspaceContext } from "../lib/workspace-context.svelte.ts"

  const workspaceCtx = getWorkspaceContext()

  const homeHref = $derived(
    workspaceCtx.activeWorkspaceId
      ? resolve("/(protected)/[workspaceId]", { workspaceId: workspaceCtx.activeWorkspaceId })
      : resolve("/(protected)"),
  )
  const navItems = $derived(getWorkspaceNavItems(workspaceCtx.activeWorkspaceId))
</script>

<Drawer.Popup aria-label="Navigation" class="root" data-sveltekit-reset={false}>
  <div class="header">
    <Drawer.Close>
      {#snippet render(closeProps)}
        <a {...closeProps} href={homeHref} class="logo">
          <img src="/logo.svg" alt="" width="20" height="20" />
          <span>Nodero</span>
        </a>
      {/snippet}
    </Drawer.Close>

    <Drawer.Close aria-label="Close menu" autofocus>
      {#snippet render(closeProps)}
        <IconButton {...closeProps} variant="ghost" size="sm">
          <IconCancel />
        </IconButton>
      {/snippet}
    </Drawer.Close>
  </div>

  <nav class="body" aria-label="Mobile navigation">
    <ul class="list">
      {#each navItems as item (item.href)}
        <li>
          <Drawer.Close class="item">
            {#snippet render(closeProps)}
              <Button {...closeProps} variant="ghost">
                {#snippet render(linkProps)}
                  <a
                    {...linkProps}
                    href={item.href}
                    aria-current={
                      isNavItemActive(page.url.pathname, item.href, item.isHome) ? "page" : null
                    }
                  >
                    <item.icon class="icon" />
                    <span>{item.label}</span>
                  </a>
                {/snippet}
              </Button>
            {/snippet}
          </Drawer.Close>
        </li>
      {/each}
    </ul>
  </nav>
</Drawer.Popup>

<style>
  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    min-block-size: 53px;
    padding-inline: var(--spacing-lg) var(--spacing-sm);
    border-bottom: 1px solid var(--border);
  }

  .logo {
    display: inline-flex;
    gap: var(--spacing-sm);
    align-items: center;
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--foreground);
    text-decoration: none;
    border-radius: var(--rounded-md);

    &:focus-visible {
      text-decoration: underline;
      text-decoration-color: var(--foreground);
      text-underline-offset: 4px;
      outline: 2px solid transparent;
    }
  }

  .body {
    padding: var(--spacing-sm);

    :global(.item) {
      justify-content: flex-start;
      max-width: none;
      min-block-size: var(--control-lg);
      padding-inline: var(--spacing-sm);

      :global(.icon) {
        flex-shrink: 0;
        font-size: var(--icon-md);
      }
    }
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    list-style: none;
  }
</style>
