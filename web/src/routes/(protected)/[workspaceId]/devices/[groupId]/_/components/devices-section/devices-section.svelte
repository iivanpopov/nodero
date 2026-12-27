<script lang="ts">
  import { Badge, Drawer, Table, Typography } from "@nodero/ui"

  import type { DeviceDTO } from "#api"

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

  $effect(() => {
    const interval = setInterval(() => {
      nowMs = Date.now()
    }, 30_000)
    return () => clearInterval(interval)
  })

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
</script>

<section class="root">
  <div class="header">
    <Typography variant="body">
      {#snippet render(props)}
        <h3 {...props}>Devices</h3>
      {/snippet}
    </Typography>
  </div>

  {#if devices.length === 0}
    <p class="empty">No devices connected yet.</p>
  {:else}
    <div class="layout" data-selected={selectedDevice ? "" : undefined}>
      <div class="content">
        <Table.Root label="Devices">
          <Table.Content>
            <Table.Header>
              <Table.Row>
                <Table.Head>Device</Table.Head>
                <Table.Head>Status</Table.Head>
                <Table.Head>ID</Table.Head>
                <Table.Head align="end">Last heartbeat</Table.Head>
              </Table.Row>
            </Table.Header>
            <Table.Body>
              {#each devices as device (device.id)}
                <Table.Row data-selected={selectedDevice?.id === device.id ? "" : undefined}>
                  <Table.Cell>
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
                  <Table.Cell>
                    <Badge variant={device.status === "online" ? "brand" : "neutral"}>
                      {device.status === "online" ? "Online" : "Offline"}
                    </Badge>
                  </Table.Cell>
                  <Table.Cell>
                    <code class="id">{formatShortUuid(device.device_id)}</code>
                  </Table.Cell>
                  <Table.Cell align="end">
                    {#if device.last_heartbeat_at}
                      <time class="date" datetime={device.last_heartbeat_at}>
                        {formatRelativeTime(device.last_heartbeat_at, nowMs)}
                      </time>
                    {:else}
                      <span class="muted">Never</span>
                    {/if}
                  </Table.Cell>
                </Table.Row>
              {/each}
            </Table.Body>
          </Table.Content>
        </Table.Root>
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
  {/if}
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
    border-radius: var(--rounded-md);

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
  }

  .empty {
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .id {
    font-family: var(--font-mono);
    font-size: var(--typography-sm);
    color: var(--foreground);
    white-space: nowrap;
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
</style>
