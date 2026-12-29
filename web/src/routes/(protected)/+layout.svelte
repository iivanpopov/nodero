<script lang="ts">
  import { goto } from "$app/navigation"
  import { resolve } from "$app/paths"
  import { page } from "$app/state"
  import { Drawer, IconButton, Tooltip } from "@nodero/ui"
  import { createQuery } from "@tanstack/svelte-query"

  import IconMenu from "~icons/hugeicons/menu-01"

  import { getApiV1WorkspacesQueryOptions } from "#api"

  import type { LayoutProps } from "./$types"
  import CreateWorkspaceDialog from "./_/components/create-workspace-dialog.svelte"
  import NavDrawer from "./_/components/nav-drawer.svelte"
  import NavSidebar from "./_/components/nav-sidebar.svelte"
  import UserMenu from "./_/components/user-menu.svelte"
  import WorkspaceSwitcher from "./_/components/workspace-switcher.svelte"
  import { openCreatedWorkspace } from "./_/lib/navigation.ts"
  import { setWorkspaceContext } from "./_/lib/workspace-context.svelte.ts"

  let { children, data }: LayoutProps = $props()

  let createDialog = $state<ReturnType<typeof CreateWorkspaceDialog>>()

  const workspacesQuery = createQuery(() => getApiV1WorkspacesQueryOptions())
  let workspaces = $derived(workspacesQuery.data ?? [])
  let activeWorkspace = $derived(
    workspaces.find((workspace) => String(workspace.id) === page.params.workspaceId) ??
      workspaces[0],
  )
  let activeWorkspaceId = $derived(activeWorkspace ? String(activeWorkspace.id) : undefined)
  let activeWorkspaceHref = $derived(
    activeWorkspaceId
      ? resolve("/(protected)/[workspaceId]", { workspaceId: activeWorkspaceId })
      : resolve("/(protected)"),
  )

  const openCreateDialog = () => createDialog?.open()

  setWorkspaceContext({
    get workspaces() {
      return workspaces
    },
    get activeWorkspace() {
      return activeWorkspace
    },
    get activeWorkspaceId() {
      return activeWorkspaceId
    },
  })

  const handleWorkspaceSelect = (nextId: string) => {
    const currentId = page.params.workspaceId
    const suffix = currentId
      ? page.url.pathname.slice(
          resolve("/(protected)/[workspaceId]", { workspaceId: currentId }).length,
        )
      : ""
    void goto(`${resolve("/(protected)/[workspaceId]", { workspaceId: nextId })}${suffix}`)
  }
</script>

<Tooltip.Root id="app-tooltip">
  <Drawer.Root side="left">
    <div class="root">
      <header class="header">
        <div class="group">
          <Drawer.Trigger class="menu" aria-label="Open menu">
            {#snippet render(triggerProps)}
              <IconButton {...triggerProps} variant="ghost" size="sm">
                <IconMenu />
              </IconButton>
            {/snippet}
          </Drawer.Trigger>

          <a href={activeWorkspaceHref} class="logo">
            <img src="/logo.svg" alt="Nodero home" width="20" height="20" />
          </a>
          <WorkspaceSwitcher
            activeHref={activeWorkspaceHref}
            onSelect={handleWorkspaceSelect}
            onCreate={openCreateDialog}
          />
        </div>

        <div class="actions">
          <UserMenu email={data.user.email} />
        </div>
      </header>

      <NavSidebar />
      <NavDrawer />

      <main class="main">
        <div class="content">
          {@render children()}
        </div>
      </main>

      <CreateWorkspaceDialog bind:this={createDialog} onCreated={openCreatedWorkspace} />
    </div>
  </Drawer.Root>
  <Tooltip.Popup />
</Tooltip.Root>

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

    &:has(:global(aside[data-expanded])) {
      --sidebar-width: var(--sidebar-expanded);
    }
  }

  .header {
    display: flex;
    grid-area: header;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: space-between;
    padding-inline-end: var(--spacing-sm);
    border-bottom: 1px solid var(--border);

    .group {
      display: flex;
      gap: var(--spacing-md);
      align-items: center;
      min-width: 0;
    }

    .logo {
      display: grid;
      flex-shrink: 0;
      place-items: center;
      width: var(--sidebar-collapsed);
      padding-inline-end: 1px;
    }

    .actions {
      display: flex;
      flex-shrink: 0;
      gap: var(--spacing-sm);
      align-items: center;
    }

    :global(.menu) {
      display: none;
      color: var(--muted-foreground);
    }
  }

  .content {
    width: 100%;
    max-width: 75rem;
    margin-inline: auto;
  }

  .main {
    grid-area: main;
    min-width: 0;
    padding: var(--spacing-2xl) var(--spacing-lg);
    overflow-y: auto;

    &:has(:global([data-layout="split"])) {
      padding: 0;
      overflow: hidden;

      & .content {
        max-width: none;
        height: 100%;
      }
    }
  }

  @media (width < 48rem) {
    .root {
      grid-template:
        "header" var(--sidebar-collapsed)
        "main" minmax(0, 1fr)
        / minmax(0, 1fr);
    }

    .header {
      padding-inline: var(--spacing-sm);

      .logo {
        display: none;
      }

      :global(.menu) {
        display: inline-grid;
      }
    }

    .main {
      padding: var(--spacing-lg) var(--spacing-xl);
    }
  }

  @media (width < 40rem) {
    .main {
      padding: 20px 16px;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .root {
      transition: none;
    }
  }
</style>
