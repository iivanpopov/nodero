<script lang="ts">
  import { goto } from "$app/navigation"
  import { resolve } from "$app/paths"
  import { Button, Empty } from "@nodero/ui"
  import { createQuery } from "@tanstack/svelte-query"

  import IconAdd from "~icons/hugeicons/add-01"
  import IconLaptop from "~icons/hugeicons/laptop"

  import {
    getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryKey,
    getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryOptions,
  } from "#api"
  import { queryClient } from "#common/lib/query-client.ts"

  import type { LayoutProps } from "./$types"
  import CreateDeviceGroupDialog from "./_/components/create-device-group-dialog.svelte"
  import DeviceGroupsSidebar from "./_/components/device-groups-sidebar.svelte"
  import { setDeviceGroupsContext } from "./_/lib/device-groups-context.svelte.ts"

  let { children, data }: LayoutProps = $props()

  let createDialog = $state<ReturnType<typeof CreateDeviceGroupDialog>>()

  const groupsQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryOptions({
      path: { workspace_id: data.workspaceId },
    }),
  )

  let groups = $derived(groupsQuery.data ?? data.deviceGroups)

  const openCreateDialog = () => createDialog?.open()

  const handleCreated = async (groupId: string) => {
    await queryClient.invalidateQueries({
      queryKey: getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryKey({
        path: { workspace_id: data.workspaceId },
      }),
    })
    await goto(
      resolve("/(protected)/[workspaceId]/devices/[groupId]", {
        workspaceId: String(data.workspaceId),
        groupId,
      }),
    )
  }

  setDeviceGroupsContext({
    get groups() {
      return groups
    },
    get workspaceId() {
      return data.workspaceId
    },
    openCreateDialog,
  })
</script>

<svelte:head>
  <title>Device groups | Nodero</title>
</svelte:head>

{#if groups.length === 0}
  <div class="empty">
    <Empty.Root>
      <Empty.Icon>
        <IconLaptop />
      </Empty.Icon>
      <Empty.Title>No device groups</Empty.Title>
      <Empty.Description>Create a group to organize devices and API keys.</Empty.Description>
      <Empty.Actions>
        <Button variant="brand" class="action" onclick={openCreateDialog}>
          <IconAdd data-icon />
          New group
        </Button>
      </Empty.Actions>
    </Empty.Root>
  </div>
{:else}
  <div class="root" data-layout="split">
    <DeviceGroupsSidebar workspaceId={data.workspaceId} {groups} onCreate={openCreateDialog} />
    <div class="panel">
      <div class="inner">
        {@render children()}
      </div>
    </div>
  </div>
{/if}

<CreateDeviceGroupDialog
  bind:this={createDialog}
  workspaceId={data.workspaceId}
  onCreated={handleCreated}
/>

<style>
  .root {
    display: grid;
    grid-template-columns: 240px minmax(0, 1fr);
    height: 100%;
    overflow: hidden;
  }

  .panel {
    min-width: 0;
    padding: var(--spacing-xl) var(--spacing-lg);
    overflow-y: auto;
  }

  .inner {
    width: 100%;
    max-width: 75rem;
    margin-inline: auto;
  }

  .empty {
    :global(.action) {
      width: auto;
    }
  }

  @media (width < 48rem) {
    .root {
      grid-template-columns: minmax(0, 1fr);
    }

    .panel {
      padding: var(--spacing-lg) var(--spacing-xl);
    }
  }
</style>
