<script lang="ts">
  import { Button, Popover } from "@nodero/ui"
  import { createQuery } from "@tanstack/svelte-query"
  import { untrack } from "svelte"

  import type { RuleGroupDTO, ScheduleDTO } from "#api"
  import { getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  import { refreshSchedules, saveRuleGroupPolicy } from "../lib/policy.ts"
  import PolicyTrigger from "./policy-trigger.svelte"
  import ScheduleSelect from "./schedule-select.svelte"

  interface Props {
    workspaceId: number
    group: RuleGroupDTO
    schedule?: ScheduleDTO
  }

  let { workspaceId, group, schedule }: Props = $props()

  const schedulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions({
      path: { workspace_id: workspaceId },
    }),
  )

  let open = $state(false)
  let mounted = $state(false)
  let openCount = $state(0)
  let popup = $state<HTMLDivElement | null>(null)
  let scheduleId = $state<number | undefined>(untrack(() => group.schedule_id))
  let clearSchedule = $state(untrack(() => group.clear_schedule === true))
  let isSaving = $state(false)
  let error = $state("")

  const closePopover = () => popup?.hidePopover()

  const handleToggle = (event: ToggleEvent) => {
    const nextOpen = event.newState === "open"
    open = nextOpen
    if (nextOpen) {
      openCount += 1
      scheduleId = group.schedule_id
      clearSchedule = group.clear_schedule === true
      error = ""
      mounted = true
    }
  }

  const handlePopupTransitionEnd = (event: TransitionEvent) => {
    if (!open && event.target === popup && event.propertyName === "opacity") {
      mounted = false
    }
  }

  const handleScheduleChange = (nextId: number | undefined, nextClear: boolean) => {
    scheduleId = nextId
    clearSchedule = nextClear
  }

  const save = async () => {
    if (isSaving) return
    isSaving = true
    error = ""
    const result = await toResult(
      saveRuleGroupPolicy(workspaceId, group.id, group.is_active, scheduleId, clearSchedule),
    )
    isSaving = false
    if (!result.ok) {
      error = formatApiError(result.error, "Failed to save policy.")
      return
    }
    closePopover()
    await refreshSchedules(workspaceId)
  }
</script>

{#snippet triggerControl(triggerProps: Record<string, unknown>)}
  <PolicyTrigger
    name={group.name}
    {schedule}
    isCleared={group.clear_schedule === true}
    hasActiveSchedule={Boolean(group.schedule_id) && !group.clear_schedule}
    {triggerProps}
  />
{/snippet}

<Popover.Root>
  <Popover.Trigger render={triggerControl} />
  <Popover.Popup align="end" class="policy-popup" ontoggle={handleToggle}>
    {#snippet render(props)}
      <div {...props} bind:this={popup} ontransitionend={handlePopupTransitionEnd}>
        {#if mounted}
          {#key openCount}
            <div class="root">
              <strong class="title">{group.name}</strong>
              <div class="body">
                {#if group.is_active}
                  <ScheduleSelect
                    {workspaceId}
                    schedules={schedulesQuery.data ?? []}
                    isPending={schedulesQuery.isPending}
                    isError={schedulesQuery.isError}
                    {scheduleId}
                    {clearSchedule}
                    onChange={handleScheduleChange}
                  />
                {:else}
                  <p class="caption">Enable this rule group to assign a schedule.</p>
                {/if}
                {#if error}
                  <p class="error" role="alert">{error}</p>
                {/if}
              </div>
              <div class="footer">
                <Popover.Close>
                  {#snippet render(closeProps)}
                    <Button {...closeProps} variant="ghost" size="sm">Cancel</Button>
                  {/snippet}
                </Popover.Close>
                <Button
                  variant="primary"
                  size="sm"
                  aria-disabled={isSaving}
                  aria-busy={isSaving}
                  onclick={save}
                >
                  Apply
                </Button>
              </div>
            </div>
          {/key}
        {/if}
      </div>
    {/snippet}
  </Popover.Popup>
</Popover.Root>

<style>
  :global(.nds-popover-popup.policy-popup) {
    gap: 0;
    max-block-size: calc(100% - var(--vessel-popover-offset) - var(--spacing-sm));
    padding: 0;
    position-try-order: most-block-size;
  }

  .root {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    inline-size: min(20rem, calc(100dvw - 2rem));
    font-size: var(--control-font);
    font-weight: 400;
    white-space: normal;
  }

  .title {
    box-sizing: border-box;
    inline-size: 100%;
    padding: 12px 16px;
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--foreground);
    overflow-wrap: anywhere;
    border-block-end: 1px solid var(--border);
  }

  .body {
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-inline-size: 0;
    padding: 14px 16px;

    :global(.picker) {
      justify-content: space-between;
      inline-size: 100%;
      max-inline-size: none;
    }

    :global(.chevron) {
      flex-shrink: 0;
      color: var(--muted-foreground);
    }
  }

  .caption {
    font-size: 0.75rem;
    line-height: 1.45;
    color: var(--muted-foreground);
  }

  .error {
    font-size: var(--typography-sm);
    color: var(--danger);
  }

  .footer {
    display: flex;
    flex-direction: row;
    gap: 8px;
    align-items: center;
    justify-content: flex-end;
    padding: 12px 16px;
    border-block-start: 1px solid var(--border);

    :global(.nds-button) {
      flex: none;
      inline-size: fit-content;
      width: auto;
    }
  }
</style>
