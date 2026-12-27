<script lang="ts">
  import { resolve } from "$app/paths"
  import { page } from "$app/state"
  import { Button, IconButton, Input } from "@nodero/ui"

  import IconAdd from "~icons/hugeicons/add-01"
  import IconSearch from "~icons/hugeicons/search-01"

  import type { DeviceGroupDTO } from "#api"

  interface Props {
    workspaceId: number
    groups: DeviceGroupDTO[]
    onCreate: () => void
  }

  let { workspaceId, groups, onCreate }: Props = $props()

  let query = $state("")

  const groupHref = (groupId: number) =>
    resolve("/(protected)/[workspaceId]/devices/[groupId]", {
      workspaceId: String(workspaceId),
      groupId: String(groupId),
    })

  let filteredGroups = $derived.by(() => {
    const normalized = query.trim().toLowerCase()
    if (!normalized) return groups
    return groups.filter((deviceGroup) => deviceGroup.name.toLowerCase().includes(normalized))
  })
</script>

<aside class="root" aria-label="Device groups">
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
    <IconButton variant="ghost" size="md" aria-label="New device group" onclick={onCreate}>
      <IconAdd />
    </IconButton>
  </div>

  <nav class="body" aria-label="Device group list">
    {#if filteredGroups.length === 0}
      <p class="empty">No matching groups</p>
    {:else}
      <ul class="list">
        {#each filteredGroups as deviceGroup (deviceGroup.id)}
          <li>
            <Button variant="ghost" class="item">
              {#snippet render(props)}
                <a
                  {...props}
                  href={groupHref(deviceGroup.id)}
                  aria-current={page.url.pathname === groupHref(deviceGroup.id) ? "page" : null}
                >
                  <span class="name">{deviceGroup.name}</span>
                </a>
              {/snippet}
            </Button>
          </li>
        {/each}
      </ul>
    {/if}
  </nav>
</aside>

<style>
  .root {
    display: flex;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
    border-inline-end: 1px solid var(--border);
  }

  .toolbar {
    display: flex;
    flex-shrink: 0;
    gap: var(--spacing-sm);
    align-items: center;
    padding: var(--spacing-sm);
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

  .body {
    flex: 1;
    padding: var(--spacing-sm);
    overflow-y: auto;
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    list-style: none;

    :global(.item) {
      justify-content: space-between;
      max-width: none;
      padding-inline: var(--spacing-sm);
    }
  }

  .name {
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .empty {
    padding: var(--spacing-md) var(--spacing-sm);
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    text-align: center;
  }

  @media (width < 48rem) {
    .root {
      display: none;
    }
  }
</style>
