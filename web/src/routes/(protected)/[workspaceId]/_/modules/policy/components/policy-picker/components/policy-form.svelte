<script lang="ts">
  import { Button, Combobox, Popover } from "@nodero/ui"
  import { createQuery } from "@tanstack/svelte-query"
  import { untrack } from "svelte"

  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type { BindingDTO } from "#api"
  import { getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  import type { PolicyAdapter } from "../../../lib/policy.ts"
  import ScheduleSelect from "../../schedule-select.svelte"

  interface Props {
    policy: PolicyAdapter
    targetId: number
    target: "group" | "rule"
    binding: BindingDTO
    effectiveScheduleId?: number
    inheritedOn?: boolean
    hasParent?: boolean
    onSaved: () => void
  }

  let {
    policy,
    targetId,
    target,
    binding,
    effectiveScheduleId,
    inheritedOn = false,
    hasParent = false,
    onSaved,
  }: Props = $props()

  const schedulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions({
      path: { workspace_id: policy.workspaceId },
    }),
  )

  let isSaving = $state(false)

  // WHY: Remounted via {#key openCount} in PolicyPicker so draft resets on each popover open.
  let draft = $state(untrack(() => ({ ...binding })))
  let error = $state("")

  const effective = $derived(
    schedulesQuery.data?.find((schedule) => schedule.id === effectiveScheduleId),
  )

  const modes = $derived([
    {
      value: "inherit",
      label: policy.labels.inherit(hasParent),
    },
    {
      value: "on",
      label: policy.labels.apply,
    },
    {
      value: "off",
      label: policy.labels.turnOff,
    },
  ])

  const changeMode = (value: string) => {
    if (value !== "on" && value !== "inherit" && value !== "off") return
    draft.override = value
    if (value !== "on") {
      draft.schedule_id = undefined
      draft.clear_schedule = false
    }
  }

  const changeSchedule = (scheduleId: number | undefined, clearSchedule: boolean) => {
    draft.schedule_id = scheduleId
    draft.clear_schedule = clearSchedule
  }

  const save = async () => {
    if (isSaving) return
    isSaving = true
    error = ""
    const currentPolicy = policy
    const result = await toResult(currentPolicy.save(target, targetId, draft))
    isSaving = false
    if (!result.ok) {
      error = formatApiError(result.error, "Failed to save policy.")
      return
    }
    onSaved()
    await currentPolicy.refresh()
  }
</script>

<div class="root">
  <div class="body">
    <div class="field">
      <span class="caption">{policy.labels.owner}</span>
      <Combobox.Root value={draft.override} onValueChange={changeMode}>
        <Combobox.Trigger>
          {#snippet render(triggerProps)}
            <Button
              {...triggerProps}
              type="button"
              aria-label="How to apply rules"
              variant="secondary"
              class="picker"
            >
              <span class="value">
                {modes.find((mode) => mode.value === draft.override)?.label}
              </span>
              <IconUnfoldMore class="chevron" aria-hidden="true" />
            </Button>
          {/snippet}
        </Combobox.Trigger>
        <Combobox.Popup side="bottom" align="start">
          <Combobox.List aria-label="How to apply rules">
            {#each modes as option (option.value)}
              <Combobox.Item value={option.value} label={option.label}>
                <span>{option.label}</span>
                <Combobox.ItemIndicator>
                  <IconCheck />
                </Combobox.ItemIndicator>
              </Combobox.Item>
            {/each}
          </Combobox.List>
          <Combobox.Empty>No matches</Combobox.Empty>
        </Combobox.Popup>
      </Combobox.Root>
      {#if draft.override === "inherit"}
        <span class="caption">
          {inheritedOn ? "Inherited setting: on" : "Inherited setting: off"}
        </span>
        {#if effective && binding.override === "inherit"}
          <span class="caption">Inherited schedule: {effective.name} ({effective.timezone})</span>
        {/if}
      {/if}
    </div>

    {#if draft.override === "on"}
      <ScheduleSelect
        workspaceId={policy.workspaceId}
        schedules={schedulesQuery.data ?? []}
        isPending={schedulesQuery.isPending}
        isError={schedulesQuery.isError}
        scheduleId={draft.schedule_id}
        clearSchedule={draft.clear_schedule === true}
        onChange={changeSchedule}
      />
    {/if}

    {#if error}
      <p class="error" role="alert">{error}</p>
    {/if}
  </div>

  <div class="footer">
    <Popover.Close>
      {#snippet render(props)}
        <Button {...props} variant="ghost" size="sm">Cancel</Button>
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

<style>
  .root {
    display: flex;
    flex-direction: column;
    min-inline-size: 0;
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

  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-inline-size: 0;
  }

  .caption {
    font-size: 0.75rem;
    line-height: 1.45;
    color: var(--muted-foreground);
  }

  .value {
    flex: 1;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    text-align: start;
    white-space: nowrap;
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

  .error {
    font-size: var(--typography-sm);
    color: var(--danger);
  }
</style>
