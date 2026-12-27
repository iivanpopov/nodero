<script lang="ts">
  import { goto } from "$app/navigation"
  import { resolve } from "$app/paths"
  import { Button, Input } from "@nodero/ui"

  import IconAdd from "~icons/hugeicons/add-01"
  import IconSearch from "~icons/hugeicons/search-01"

  import { getDeviceGroupsContext } from "./_/lib/device-groups-context.svelte.ts"

  const deviceGroupsCtx = getDeviceGroupsContext()

  let query = $state("")

  const groupHref = (groupId: number) =>
    resolve("/(protected)/[workspaceId]/devices/[groupId]", {
      workspaceId: String(deviceGroupsCtx.workspaceId),
      groupId: String(groupId),
    })

  $effect(() => {
    const firstGroup = deviceGroupsCtx.groups[0]
    if (!firstGroup) return

    const desktopQuery = matchMedia("(width >= 48rem)")
    const redirectToFirst = () => {
      if (desktopQuery.matches) {
        void goto(groupHref(firstGroup.id), { replaceState: true })
      }
    }

    redirectToFirst()
    desktopQuery.addEventListener("change", redirectToFirst)
    return () => desktopQuery.removeEventListener("change", redirectToFirst)
  })

  let filteredGroups = $derived.by(() => {
    const normalized = query.trim().toLowerCase()
    if (!normalized) return deviceGroupsCtx.groups
    return deviceGroupsCtx.groups.filter((deviceGroup) =>
      deviceGroup.name.toLowerCase().includes(normalized),
    )
  })
</script>

<svelte:head>
  <title>Device groups | Nodero</title>
</svelte:head>

<div class="root">
  <div class="toolbar">
    <div class="search">
      <IconSearch class="icon" aria-hidden="true" />
      <Input
        type="search"
        placeholder="Search groups"
        aria-label="Search device groups"
        class="input"
        bind:value={query}
      />
    </div>
    <Button variant="brand" class="action" onclick={deviceGroupsCtx.openCreateDialog}>
      <IconAdd data-icon />
      New group
    </Button>
  </div>

  {#if filteredGroups.length === 0}
    <p class="empty">No matching groups</p>
  {:else}
    <ul class="list">
      {#each filteredGroups as deviceGroup (deviceGroup.id)}
        <li>
          <Button variant="outline" class="item">
            {#snippet render(props)}
              <a {...props} href={groupHref(deviceGroup.id)}>
                <span class="name">{deviceGroup.name}</span>
              </a>
            {/snippet}
          </Button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-lg);
  }

  .toolbar {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;

    :global(.action) {
      flex-shrink: 0;
      width: auto;
    }
  }

  .search {
    position: relative;
    flex: 1;
    min-width: 0;

    :global(.icon) {
      position: absolute;
      inset-block-start: 50%;
      inset-inline-start: var(--spacing-sm);
      font-size: var(--icon-sm);
      color: var(--muted-foreground);
      pointer-events: none;
      translate: 0 -50%;
    }

    :global(.input) {
      padding-inline-start: calc(var(--spacing-sm) + var(--icon-sm) + var(--spacing-xs));
    }
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
    list-style: none;

    :global(.item) {
      justify-content: space-between;
      max-width: none;
      min-block-size: var(--control-lg);
    }
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .empty {
    padding: var(--spacing-xl) 0;
    font-size: var(--control-font);
    color: var(--muted-foreground);
    text-align: center;
  }

  @media (width >= 48rem) {
    .root {
      display: none;
    }
  }
</style>
