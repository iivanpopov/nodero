<script lang="ts">
  import { AlertDialog, Button, Empty, IconButton, Spinner, Table, Tooltip } from "@nodero/ui"
  import { createMutation, createQuery } from "@tanstack/svelte-query"

  import IconDelete from "~icons/hugeicons/delete-02"
  import IconEdit from "~icons/hugeicons/edit-02"

  import type { ScheduleDTO } from "#api"
  import {
    deleteApiV1WorkspacesWorkspaceIdSchedulesIdMutationOptions,
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import ScheduleTimeline from "#routes/(protected)/[workspaceId]/_/components/schedule-timeline.svelte"
  import {
    describeDays,
    describeSlotSummary,
    groupSlotsByDays,
  } from "#routes/(protected)/[workspaceId]/_/lib/schedule.ts"
  import { refreshSchedules } from "#routes/(protected)/[workspaceId]/_/modules/policy/index.ts"

  import ScheduleEditor from "./schedule-editor.svelte"

  interface Props {
    workspaceId: number
  }

  let { workspaceId }: Props = $props()

  const schedulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions({ path: { workspace_id: workspaceId } }),
  )

  const removeMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdSchedulesIdMutationOptions(),
  )

  let editor: ReturnType<typeof ScheduleEditor>
  let dialog: HTMLDialogElement
  let deleting = $state<ScheduleDTO>()
  let error = $state("")

  const confirmDelete = async () => {
    if (!deleting || removeMutation.isPending) return
    const path = { workspace_id: workspaceId, id: deleting.id }
    const result = await toResult(removeMutation.mutateAsync({ path }))
    if (!result.ok) {
      error = formatApiError(result.error, "Failed to delete schedule.")
      return
    }
    dialog.close()
    await refreshSchedules(path.workspace_id)
  }

  export const openCreate = () => editor.open()
</script>

{#if schedulesQuery.isPending}
  <div class="status" role="status">
    <Spinner size="sm" />
    Loading schedules…
  </div>
{:else if schedulesQuery.isError}
  <p class="error" role="alert">Failed to load schedules.</p>
{:else if !schedulesQuery.data?.length}
  <Empty.Root variant="dashed">
    <Empty.Description>Create a schedule to limit when rules are active.</Empty.Description>
  </Empty.Root>
{:else}
  <Table.Root label="Schedules" class="schedules">
    <Table.Content>
      <Table.Header>
        <Table.Row>
          <Table.Head class="name">Name</Table.Head>
          <Table.Head class="days">Days</Table.Head>
          <Table.Head class="timeline">
            <ScheduleTimeline windows={[]} scale="full" scaleOnly />
          </Table.Head>
          <Table.Head class="controls" align="end">Actions</Table.Head>
        </Table.Row>
      </Table.Header>
      <Table.Body>
        {#each schedulesQuery.data as schedule (schedule.id)}
          <Table.Row class="row">
            <Table.Cell class="cell cell-name">
              <div class="meta">
                <span>{schedule.name}</span>
                <span class="caption">{schedule.timezone}</span>
              </div>
            </Table.Cell>
            <Table.Cell class="cell cell-days">
              <div class="stack">
                {#each groupSlotsByDays(schedule.windows ?? []) as slots}
                  <div class="meta">
                    <span class="day">{describeDays(slots[0].days ?? [])}</span>
                    <span class="summary">{describeSlotSummary(slots)}</span>
                  </div>
                {/each}
              </div>
            </Table.Cell>
            <Table.Cell class="cell cell-timeline">
              <div class="stack">
                {#each groupSlotsByDays(schedule.windows ?? []) as slots}
                  <div class="bar">
                    <ScheduleTimeline windows={slots} scale="compact" />
                  </div>
                {/each}
              </div>
            </Table.Cell>
            <Table.Cell class="cell cell-actions" align="end">
              <div class="actions">
                <Tooltip.Trigger content="Edit schedule">
                  {#snippet render(tooltipProps)}
                    <IconButton
                      {...tooltipProps}
                      size="sm"
                      variant="ghost"
                      aria-label={`Edit ${schedule.name}`}
                      onclick={() => editor.open(schedule)}
                    >
                      <IconEdit />
                    </IconButton>
                  {/snippet}
                </Tooltip.Trigger>
                <Tooltip.Trigger content="Delete schedule">
                  {#snippet render(tooltipProps)}
                    <IconButton
                      {...tooltipProps}
                      size="sm"
                      variant="ghost"
                      aria-label={`Delete ${schedule.name}`}
                      onclick={() => {
                        deleting = schedule
                        error = ""
                        dialog.showModal()
                      }}
                    >
                      <IconDelete />
                    </IconButton>
                  {/snippet}
                </Tooltip.Trigger>
              </div>
            </Table.Cell>
          </Table.Row>
        {/each}
      </Table.Body>
    </Table.Content>
  </Table.Root>
{/if}
<ScheduleEditor bind:this={editor} {workspaceId} />
<AlertDialog.Root>
  <AlertDialog.Popup aria-label="Delete schedule">
    {#snippet render(props)}
      <dialog {...props} bind:this={dialog}>
        <AlertDialog.Title>Delete {deleting?.name}?</AlertDialog.Title>
        <AlertDialog.Description>
          This removes the schedule from all groups and devices. Rules may become active
          immediately.
        </AlertDialog.Description>
        {#if error}<p class="error" role="alert">{error}</p>{/if}
        <div class="confirm">
          <Button variant="ghost" onclick={() => dialog.close()}>Cancel</Button>
          <Button variant="danger" aria-disabled={removeMutation.isPending} onclick={confirmDelete}>
            Delete
          </Button>
        </div>
      </dialog>
    {/snippet}
  </AlertDialog.Popup>
</AlertDialog.Root>

<style>
  :global(.schedules .name) {
    inline-size: 13rem;
    white-space: nowrap;
  }

  :global(.schedules .days) {
    inline-size: 11rem;
    white-space: nowrap;
  }

  :global(.schedules .timeline) {
    min-inline-size: 14rem;
  }

  :global(.schedules .controls) {
    inline-size: 1%;
    white-space: nowrap;
  }

  :global(.schedules .cell) {
    vertical-align: middle;
  }

  .meta {
    display: flex;
    flex-direction: column;
    gap: 4px;
    justify-content: center;
    min-block-size: 38px;
  }

  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
  }

  .bar {
    display: flex;
    align-items: center;
    min-block-size: 38px;
  }

  @media (width >= 40rem) {
    :global(.schedules .cell-timeline .scale) {
      display: none;
    }
  }

  .day {
    color: var(--label-foreground);
  }

  .summary {
    font-size: 0.75rem;
    font-variant-numeric: tabular-nums;
    color: var(--muted-foreground);
    white-space: nowrap;
  }

  .actions {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    justify-content: flex-end;
    margin-inline-end: calc((var(--control-sm) - var(--icon-sm)) / -2);
  }

  .confirm {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: flex-end;

    :global(.nds-button) {
      flex: none;
      inline-size: fit-content;
    }
  }

  .caption {
    font-size: 0.75rem;
    color: var(--muted-foreground);
    white-space: normal;
  }

  .status {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    padding: var(--spacing-lg) 0;
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .error {
    padding: var(--spacing-lg) 0;
    font-size: var(--control-font);
    color: var(--danger);
  }

  @media (width < 40rem) {
    :global(.schedules table),
    :global(.schedules tbody) {
      display: block;
      inline-size: 100%;
    }

    :global(.schedules thead) {
      display: none;
    }

    :global(.schedules .row) {
      display: grid;
      grid-template-areas:
        "name actions"
        "days days"
        "timeline timeline";
      grid-template-columns: minmax(0, 1fr) auto;
      gap: 8px;
      align-items: start;
      padding: 12px 14px;
      border-block-end: 1px solid var(--border);

      &:last-child {
        border-block-end: 0;
      }
    }

    :global(.schedules .cell) {
      display: block;
      min-inline-size: 0;
      padding: 0;
      border: 0;
    }

    :global(.schedules .cell-name) {
      grid-area: name;
    }

    :global(.schedules .cell-actions) {
      grid-area: actions;
    }

    :global(.schedules .cell-days) {
      grid-area: days;
    }

    :global(.schedules .cell-timeline) {
      grid-area: timeline;
    }

    .meta {
      min-block-size: 0;
    }

    :global(.schedules .cell-days .meta) {
      flex-direction: row;
      align-items: center;
      justify-content: space-between;
    }

    .bar {
      min-block-size: 20px;
    }

    .actions {
      margin-inline-end: 0;
    }
  }
</style>
