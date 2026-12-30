<script lang="ts">
  import {
    Badge,
    Button,
    Code,
    Drawer,
    Empty,
    IconButton,
    Table,
    Tooltip,
    Typography,
  } from "@nodero/ui"

  import IconCalendar from "~icons/hugeicons/calendar-03"

  import type { DeviceDTO } from "#api"
  import {
    PolicyPopover,
    PolicyTree,
    deviceGroupPolicy,
    devicePolicy,
  } from "#routes/(protected)/[workspaceId]/_/modules/policy/index.ts"

  import DeviceDetailPanel from "./components/device-detail-panel.svelte"
  import { formatRelativeTime, formatShortUuid } from "./lib/format-device.ts"

  interface Props {
    workspaceId: number
    groupId: number
    devices: DeviceDTO[]
    onChange: (workspaceId: number, groupId: number) => Promise<void> | void
  }

  let { workspaceId, groupId, devices, onChange }: Props = $props()

  let selectedDeviceId = $state<number | null>(null)
  let drawerOpen = $state(false)
  let nowMs = $state(Date.now())

  let selectedDevice = $derived(
    selectedDeviceId === null
      ? null
      : (devices.find((device) => device.id === selectedDeviceId) ?? null),
  )

  const selectDevice = (deviceId: number) => {
    selectedDeviceId = deviceId
    if (matchMedia("(width < 48rem)").matches) {
      drawerOpen = true
    }
  }

  const closeDetails = () => {
    drawerOpen = false
    selectedDeviceId = null
  }

  const handleDeleted = async (
    targetWorkspaceId: number,
    targetGroupId: number,
    deletedId: number,
  ) => {
    if (selectedDevice?.id === deletedId) {
      closeDetails()
    }
    await onChange(targetWorkspaceId, targetGroupId)
  }

  const handleDrawerOpenChange = (open: boolean) => {
    drawerOpen = open
    if (!open) {
      selectedDeviceId = null
    }
  }

  $effect(() => {
    const interval = setInterval(() => {
      nowMs = Date.now()
    }, 30_000)
    return () => clearInterval(interval)
  })
</script>

<section class="root">
  <div class="layout" data-selected={selectedDevice ? "" : undefined}>
    <div class="content">
      <div class="header">
        <Typography variant="body">
          {#snippet render(props)}
            <h2 {...props}>Devices</h2>
          {/snippet}
        </Typography>
        <PolicyPopover title="Group rules">
          {#snippet trigger(props)}
            <Button {...props} variant="secondary" size="sm" class="trigger">
              <IconCalendar data-icon />Manage rules
            </Button>
          {/snippet}
          <PolicyTree.Root policy={deviceGroupPolicy(workspaceId, groupId)}>
            <PolicyTree.List />
          </PolicyTree.Root>
        </PolicyPopover>
      </div>

      {#if devices.length === 0}
        <Empty.Root variant="dashed">
          <Empty.Description>No devices connected yet.</Empty.Description>
        </Empty.Root>
      {:else}
        <Table.Root label="Devices" class="devices">
          <Table.Content>
            <Table.Header>
              <Table.Row>
                <Table.Head>Device</Table.Head>
                <Table.Head>Status</Table.Head>
                <Table.Head>ID</Table.Head>
                <Table.Head align="end">Last heartbeat</Table.Head><Table.Head align="end">
                  Policy
                </Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each devices as device (device.id)}
                <Table.Row
                  class="row"
                  data-selected={selectedDevice?.id === device.id ? "" : undefined}
                >
                  <Table.Cell class="cell-name">
                    <button
                      type="button"
                      class="option"
                      aria-pressed={selectedDevice?.id === device.id}
                      onclick={() => selectDevice(device.id)}
                    >
                      {#if device.note}
                        <span class="value">{device.note}</span>
                      {:else}
                        <span class="muted">Unnamed device</span>
                      {/if}
                    </button>
                  </Table.Cell>
                  <Table.Cell class="cell-status">
                    <Badge variant={device.status === "online" ? "primary" : "default"}>
                      {device.status === "online" ? "Online" : "Offline"}
                    </Badge>
                  </Table.Cell>
                  <Table.Cell class="cell-id">
                    <Code>{formatShortUuid(device.device_id)}</Code>
                  </Table.Cell>
                  <Table.Cell align="end" class="cell-date">
                    {#if device.last_heartbeat_at}
                      <time class="date" datetime={device.last_heartbeat_at}>
                        {formatRelativeTime(device.last_heartbeat_at, nowMs)}
                      </time>
                    {:else}
                      <span class="muted">Never</span>
                    {/if}
                  </Table.Cell>
                  <Table.Cell align="end" class="cell-policy">
                    <PolicyPopover title={device.note || formatShortUuid(device.device_id)}>
                      {#snippet trigger(props)}
                        <Tooltip.Trigger content="Manage rules">
                          {#snippet render(tooltipProps)}
                            <IconButton
                              {...props}
                              {...tooltipProps}
                              variant="ghost"
                              size="sm"
                              aria-label={`Policy for ${device.note || formatShortUuid(device.device_id)}`}
                            >
                              <IconCalendar />
                            </IconButton>
                          {/snippet}
                        </Tooltip.Trigger>
                      {/snippet}
                      <PolicyTree.Root policy={devicePolicy(workspaceId, device.id)}>
                        <PolicyTree.List />
                      </PolicyTree.Root>
                    </PolicyPopover>
                  </Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Content>
        </Table.Root>
      {/if}
    </div>

    {#if selectedDevice}
      <aside class="panel" aria-label="Device details">
        {#key selectedDevice.id}
          <DeviceDetailPanel
            {workspaceId}
            device={selectedDevice}
            {nowMs}
            onClose={closeDetails}
            onUpdated={onChange}
            onDeleted={handleDeleted}
          />
        {/key}
      </aside>
    {/if}
  </div>
</section>

<Drawer.Root
  id={`device-details-${groupId}`}
  side="right"
  open={drawerOpen && selectedDevice !== null}
  onOpenChange={handleDrawerOpenChange}
>
  <Drawer.Popup aria-label="Device details" class="drawer">
    {#if selectedDevice}
      <div class="inner">
        {#key selectedDevice.id}
          <DeviceDetailPanel
            {workspaceId}
            device={selectedDevice}
            {nowMs}
            onClose={closeDetails}
            onUpdated={onChange}
            onDeleted={handleDeleted}
          />
        {/key}
      </div>
    {/if}
  </Drawer.Popup>
</Drawer.Root>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
  }

  .header {
    display: flex;
    gap: var(--spacing-lg);
    align-items: center;
    justify-content: space-between;

    :global(.trigger) {
      flex: none;
      inline-size: fit-content;
    }
  }

  .layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: var(--spacing-xl);
    align-items: start;

    &[data-selected] {
      grid-template-columns: minmax(0, 1fr) 25rem;
    }
  }

  .content {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
    min-width: 0;

    :global(tr[data-selected]) {
      background-color: color-mix(in oklab, var(--foreground) 5%, transparent);
    }
  }

  .value {
    color: var(--foreground);
  }

  .muted {
    color: var(--muted-foreground);
  }

  .option {
    padding: 0;
    font: inherit;
    color: inherit;
    text-align: start;
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--radius-md);

    &:hover .value,
    &:hover .muted {
      text-decoration: underline;
      text-underline-offset: 3px;
    }

    &:focus-visible {
      text-decoration: underline;
      text-decoration-color: var(--foreground);
      text-underline-offset: 3px;
      outline: 2px solid transparent;
    }
  }

  .panel {
    min-width: 0;
    padding: var(--spacing-lg);
    background-color: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
  }

  .date {
    color: var(--muted-foreground);
    white-space: nowrap;
  }

  :global(.drawer) {
    --vessel-drawer-width: min(26rem, 94dvw, 100dvw - 24px);
  }

  .inner {
    padding: var(--spacing-lg);
  }

  @media (width < 48rem) {
    .layout[data-selected] {
      grid-template-columns: minmax(0, 1fr);
    }

    .panel {
      display: none;
    }
  }

  @media (width < 40rem) {
    :global(.drawer) {
      --vessel-drawer-width: 100dvw;
    }

    :global(.drawer [data-slot="sheet"]) {
      inline-size: 100%;
      block-size: 100dvh;
      border-inline-start: 0;
    }

    .inner {
      padding: var(--spacing-md) var(--spacing-md)
        max(var(--spacing-lg), env(safe-area-inset-bottom));
    }

    .content :global(.devices table),
    .content :global(.devices tbody) {
      display: block;
      inline-size: 100%;
    }

    .content :global(.devices thead) {
      display: none;
    }

    .content :global(.devices .row) {
      display: grid;
      grid-template-areas:
        "name name status"
        "id date policy";
      grid-template-columns: auto minmax(0, 1fr) auto;
      gap: 8px;
      align-items: center;
      padding: 12px 14px;
      border-block-end: 1px solid var(--border);

      &:last-child {
        border-block-end: 0;
      }
    }

    .content :global(.devices td) {
      display: flex;
      align-items: center;
      min-inline-size: 0;
      padding: 0;
      border: 0;
    }

    .content :global(.devices .cell-name) {
      grid-area: name;
    }

    .content :global(.devices .cell-status) {
      grid-area: status;
      justify-content: flex-end;
    }

    .content :global(.devices .cell-id) {
      grid-area: id;
    }

    .content :global(.devices .cell-date) {
      grid-area: date;
      justify-content: flex-start;
      font-size: 0.75rem;
    }

    .content :global(.devices .cell-policy) {
      grid-area: policy;
      justify-content: flex-end;
    }
  }
</style>
