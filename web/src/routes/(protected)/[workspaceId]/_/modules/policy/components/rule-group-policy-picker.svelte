<script lang="ts">
  import { Button, Popover, Spinner } from "@nodero/ui"

  import type { RuleGroupDTO, ScheduleDTO } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import { invalidatePolicyData } from "#routes/(protected)/[workspaceId]/_/lib/policy-cache.ts"
  import {
    ScheduleAssignment,
    SchedulePicker,
  } from "#routes/(protected)/[workspaceId]/_/modules/schedules/index.ts"

  import { saveRuleGroupPolicy } from "../lib/policy.ts"
  import PolicyTrigger from "./policy-trigger.svelte"

  interface Props {
    workspaceId: number
    group: RuleGroupDTO
    schedule?: ScheduleDTO
  }

  let { workspaceId, group, schedule }: Props = $props()

  let open = $state(false)
  let mounted = $state(false)
  let openCount = $state(0)
  let popup = $state<HTMLDivElement | null>(null)
  let assignment = $state.raw(new ScheduleAssignment())
  let isSaving = $state(false)
  let error = $state("")

  const closePopover = () => popup?.hidePopover()

  const handleToggle = (event: ToggleEvent) => {
    const nextOpen = event.newState === "open"
    open = nextOpen
    if (nextOpen) {
      openCount += 1
      assignment = new ScheduleAssignment(group)
      error = ""
      mounted = true
    }
  }

  const handlePopupTransitionEnd = (event: TransitionEvent) => {
    if (!open && event.target === popup && event.propertyName === "opacity") {
      mounted = false
    }
  }

  const save = async () => {
    if (isSaving) return
    error = assignment.validate()
    if (error) return
    const change = assignment.payload()
    if (Object.keys(change).length === 0) {
      closePopover()
      return
    }
    isSaving = true
    const result = await toResult(saveRuleGroupPolicy(workspaceId, group.id, change))
    isSaving = false
    if (!result.ok) {
      error = formatApiError(result.error, "Failed to save policy.")
      return
    }
    closePopover()
    await invalidatePolicyData(workspaceId, {
      rules: false,
      schedules: Boolean(change.schedule),
    })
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
                <SchedulePicker {workspaceId} {assignment} />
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
                  {#if isSaving}<Spinner size="sm" />{/if}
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
    min-block-size: min(12rem, calc(100dvh - var(--spacing-lg)));
    max-block-size: calc(100% - var(--vessel-popover-offset) - var(--spacing-sm));
    padding: 0;
    position-try-order: most-block-size;
  }

  .root {
    box-sizing: border-box;
    display: flex;
    flex-direction: column;
    inline-size: min(20rem, calc(100dvw - 2rem));
    font-size: var(--typography-sm);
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
