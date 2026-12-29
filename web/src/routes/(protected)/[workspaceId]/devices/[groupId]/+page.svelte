<script lang="ts">
  import { goto } from "$app/navigation"
  import { resolve } from "$app/paths"
  import { Button, IconButton, Menu, Popover, Tooltip, Typography } from "@nodero/ui"
  import { createQuery } from "@tanstack/svelte-query"

  import IconArrowLeft from "~icons/hugeicons/arrow-left-01"
  import IconDelete from "~icons/hugeicons/delete-02"
  import IconEdit from "~icons/hugeicons/edit-02"
  import IconMore from "~icons/hugeicons/more-horizontal"

  import {
    getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysQueryKey,
    getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysQueryOptions,
    getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesQueryKey,
    getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesQueryOptions,
    getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryKey,
  } from "#api"
  import { queryClient } from "#common/lib/query-client.ts"
  import { getDeviceGroupsContext } from "#routes/(protected)/[workspaceId]/devices/_/lib/device-groups-context.svelte.ts"

  import type { PageProps } from "./$types"
  import { ApiKeysSection } from "./_/components/api-keys-section/index.ts"
  import DeleteDeviceGroupDialog from "./_/components/delete-device-group-dialog.svelte"
  import { DevicesSection } from "./_/components/devices-section/index.ts"
  import RenameDeviceGroupDialog from "./_/components/rename-device-group-dialog.svelte"

  let { data }: PageProps = $props()

  const deviceGroupsCtx = getDeviceGroupsContext()

  let renameDialog = $state<ReturnType<typeof RenameDeviceGroupDialog>>()
  let deleteDialog = $state<ReturnType<typeof DeleteDeviceGroupDialog>>()

  let activeGroup = $derived(
    deviceGroupsCtx.groups.find((deviceGroup) => deviceGroup.id === data.activeGroup.id) ??
      data.activeGroup,
  )

  const apiKeysQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysQueryOptions({
      path: { workspace_id: data.workspaceId, group_id: activeGroup.id },
    }),
  )

  const devicesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesQueryOptions({
      path: { workspace_id: data.workspaceId, group_id: activeGroup.id },
    }),
  )

  let apiKeys = $derived(apiKeysQuery.data ?? data.apiKeys)
  let devices = $derived(devicesQuery.data ?? data.devices)

  const groupsHref = $derived(
    resolve("/(protected)/[workspaceId]/devices", {
      workspaceId: String(data.workspaceId),
    }),
  )

  const refreshGroupData = async (workspaceId: number, groupId: number) => {
    await Promise.all([
      queryClient.invalidateQueries({
        queryKey: getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryKey({
          path: { workspace_id: workspaceId },
        }),
      }),
      queryClient.invalidateQueries({
        queryKey: getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysQueryKey({
          path: { workspace_id: workspaceId, group_id: groupId },
        }),
      }),
      queryClient.invalidateQueries({
        queryKey: getApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesQueryKey({
          path: { workspace_id: workspaceId, group_id: groupId },
        }),
      }),
    ])
  }

  const handleRenamed = async (workspaceId: number) => {
    await queryClient.invalidateQueries({
      queryKey: getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryKey({
        path: { workspace_id: workspaceId },
      }),
    })
  }

  const handleDeleted = async (workspaceId: number, deletedGroupId: number) => {
    const fallback = deviceGroupsCtx.groups.find((deviceGroup) => deviceGroup.id !== deletedGroupId)
    await queryClient.invalidateQueries({
      queryKey: getApiV1WorkspacesWorkspaceIdDeviceGroupsQueryKey({
        path: { workspace_id: workspaceId },
      }),
    })
    await goto(
      fallback
        ? resolve("/(protected)/[workspaceId]/devices/[groupId]", {
            workspaceId: String(workspaceId),
            groupId: String(fallback.id),
          })
        : resolve("/(protected)/[workspaceId]/devices", {
            workspaceId: String(workspaceId),
          }),
    )
  }
</script>

<svelte:head>
  <title>{activeGroup.name} | Device groups | Nodero</title>
</svelte:head>

<div class="root">
  <Button variant="ghost" size="sm" class="back">
    {#snippet render(props)}
      <a {...props} href={groupsHref}>
        <IconArrowLeft data-icon />
        All device groups
      </a>
    {/snippet}
  </Button>

  <header class="header">
    <div class="heading">
      <Typography variant="heading">
        {#snippet render(props)}
          <h1 {...props} class={[props.class, "title"]}>{activeGroup.name}</h1>
        {/snippet}
      </Typography>
      <p class="subtitle">Manage API keys and connected devices for this group.</p>
    </div>

    <Popover.Root id={`group-actions-${activeGroup.id}`}>
      <Tooltip.Trigger content="Device group actions">
        {#snippet render(tooltipProps)}
          <Menu.Trigger {...tooltipProps} aria-label="Device group actions">
            {#snippet render(triggerProps)}
              <IconButton {...triggerProps} variant="ghost" size="sm">
                <IconMore />
              </IconButton>
            {/snippet}
          </Menu.Trigger>
        {/snippet}
      </Tooltip.Trigger>

      <Menu.Popup align="end" class="menu">
        <Menu.Item onclick={() => renameDialog?.open()}>
          <IconEdit />
          Rename group
        </Menu.Item>
        <Menu.Separator />
        <Menu.Item variant="danger" onclick={() => deleteDialog?.open()}>
          <IconDelete />
          Delete group
        </Menu.Item>
      </Menu.Popup>
    </Popover.Root>
  </header>

  <ApiKeysSection
    workspaceId={data.workspaceId}
    groupId={activeGroup.id}
    {apiKeys}
    onChange={refreshGroupData}
  />

  {#key activeGroup.id}
    <DevicesSection
      workspaceId={data.workspaceId}
      groupId={activeGroup.id}
      {devices}
      onChange={refreshGroupData}
    />
  {/key}
</div>

<RenameDeviceGroupDialog bind:this={renameDialog} group={activeGroup} onRenamed={handleRenamed} />
<DeleteDeviceGroupDialog bind:this={deleteDialog} group={activeGroup} onDeleted={handleDeleted} />

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xl);

    :global(.back) {
      display: none;
      align-self: flex-start;
      width: auto;
      margin-inline-start: calc((var(--spacing-sm) + 1px) * -1);
    }
  }

  .header {
    display: flex;
    gap: var(--spacing-lg);
    align-items: center;
    justify-content: space-between;

    :global(.menu) {
      min-inline-size: 10rem;
      margin-block-start: var(--spacing-xs);
    }
  }

  .heading {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-width: 0;
  }

  .subtitle {
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .title {
    min-width: 0;
    overflow-wrap: anywhere;
  }

  @media (width < 48rem) {
    .root :global(.back) {
      display: flex;
    }
  }
</style>
