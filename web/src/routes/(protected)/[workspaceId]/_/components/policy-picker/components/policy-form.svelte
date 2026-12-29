<script lang="ts">
  import { resolve } from "$app/paths"
  import { Button, Combobox, Popover } from "@nodero/ui"
  import { createMutation, createQuery } from "@tanstack/svelte-query"
  import { untrack } from "svelte"

  import IconSettings from "~icons/hugeicons/settings-01"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type { BindingDTO, PutApiV1WorkspacesWorkspaceIdPoliciesScopeIdPath } from "#api"
  import {
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions,
    putApiV1WorkspacesWorkspaceIdPoliciesScopeIdMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import ScheduleTimeline from "#routes/(protected)/[workspaceId]/_/components/schedule-timeline.svelte"
  import {
    refreshPolicies,
    refreshSchedules,
  } from "#routes/(protected)/[workspaceId]/_/lib/policy.ts"
  import {
    describeDays,
    describeSlotSummary,
    groupSlotsByDays,
  } from "#routes/(protected)/[workspaceId]/_/lib/schedule.ts"

  interface Props {
    path: PutApiV1WorkspacesWorkspaceIdPoliciesScopeIdPath
    targetId: number
    target: "group" | "rule"
    binding: BindingDTO
    effectiveScheduleId?: number
    inheritedOn?: boolean
    hasParent?: boolean
    onSaved: () => void
  }

  let {
    path,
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
      path: { workspace_id: path.workspace_id },
    }),
  )

  const saveMutation = createMutation(() =>
    putApiV1WorkspacesWorkspaceIdPoliciesScopeIdMutationOptions(),
  )

  // WHY: Remounted via {#key openCount} in PolicyPicker so draft resets on each popover open.
  let draft = $state(untrack(() => ({ ...binding })))
  let error = $state("")

  const selected = $derived(
    schedulesQuery.data?.find((schedule) => schedule.id === draft.schedule_id),
  )
  const effective = $derived(
    schedulesQuery.data?.find((schedule) => schedule.id === effectiveScheduleId),
  )

  const inheritLabel = $derived.by(() => {
    if (path.scope === "device") return "Use group settings"
    return hasParent ? "Inherit from parent group" : "Use default"
  })

  const modes = $derived([
    {
      value: "inherit",
      label: inheritLabel,
    },
    {
      value: "on",
      label: path.scope === "device" ? "Apply to this device" : "Apply to this group",
    },
    {
      value: "off",
      label: path.scope === "device" ? "Turn off on this device" : "Turn off for this group",
    },
  ])

  const schedules = $derived([
    { id: 0, name: "Use default schedule" },
    ...(schedulesQuery.data ?? []),
  ])

  const changeMode = (value: string) => {
    if (value === "on" || value === "inherit" || value === "off") draft.override = value
  }

  const save = async () => {
    if (saveMutation.isPending) return
    const owner = path
    const result = await toResult(
      saveMutation.mutateAsync({
        path: owner,
        body: {
          target,
          target_id: targetId,
          binding: draft.override === "inherit" ? { override: "inherit" } : { ...draft },
        },
      }),
    )
    if (!result.ok) {
      error = formatApiError(result.error, "Failed to save policy.")
      return
    }
    onSaved()
    if (owner.scope === "rule-group") await refreshSchedules(owner.workspace_id)
    else await refreshPolicies(owner.workspace_id)
  }
</script>

<div class="root">
  <div class="body">
    {#if path.scope !== "rule-group"}
      <div class="field">
        <span class="caption">
          {path.scope === "device" ? "This device" : "All devices in this group"}
        </span>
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
    {/if}

    {#if draft.override === "on" || path.scope === "rule-group"}
      <div class="field">
        <div class="item">
          <span class="label">Schedule</span>
          <a
            class="link"
            href={resolve("/(protected)/[workspaceId]/schedules", {
              workspaceId: String(path.workspace_id),
            })}
          >
            <IconSettings class="icon" aria-hidden="true" />
            Manage schedules
          </a>
        </div>

        <Combobox.Root
          value={String(draft.schedule_id ?? 0)}
          onValueChange={(value) => (draft.schedule_id = Number(value) || undefined)}
        >
          <Combobox.Trigger>
            {#snippet render(triggerProps)}
              <Button
                {...triggerProps}
                type="button"
                aria-label="Schedule"
                variant="secondary"
                class="picker"
              >
                <span class="value">{selected?.name ?? "Use default schedule"}</span>
                <IconUnfoldMore class="chevron" aria-hidden="true" />
              </Button>
            {/snippet}
          </Combobox.Trigger>
          <Combobox.Popup side="bottom" align="start">
            <Combobox.Input aria-label="Search schedule" placeholder="Search…" />
            <Combobox.List aria-label="Schedule">
              {#each schedules as option (option.id)}
                <Combobox.Item value={String(option.id)} label={option.name}>
                  <span>{option.name}</span>
                  <Combobox.ItemIndicator>
                    <IconCheck />
                  </Combobox.ItemIndicator>
                </Combobox.Item>
              {/each}
            </Combobox.List>
            <Combobox.Empty>No matches</Combobox.Empty>
          </Combobox.Popup>
        </Combobox.Root>
      </div>

      {#if schedulesQuery.isError}
        <p class="error" role="alert">Failed to load schedules.</p>
      {:else if schedulesQuery.isPending}
        <p class="caption" role="status">Loading…</p>
      {:else if selected}
        <div class="preview">
          {#each groupSlotsByDays(selected.windows ?? []) as slots, index (index)}
            <div class="group">
              <div class="item">
                <span class="days">{describeDays(slots[0].days ?? [])}</span>
                {#if index === 0}
                  <span class="zone">{selected.timezone}</span>
                {/if}
              </div>
              <ScheduleTimeline windows={slots} scale="compact" />
              <span class="summary">{describeSlotSummary(slots)}</span>
            </div>
          {/each}
        </div>
      {/if}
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
      aria-disabled={saveMutation.isPending}
      aria-busy={saveMutation.isPending}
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

  .item {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: space-between;
  }

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    color: var(--label-foreground);
  }

  .preview {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding-block-start: 2px;
  }

  .group {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .days {
    font-size: 0.75rem;
    font-weight: 500;
    color: var(--label-foreground);
  }

  .zone {
    font-size: 0.75rem;
    color: var(--subtle-foreground);
  }

  .summary {
    font-size: 0.75rem;
    font-variant-numeric: tabular-nums;
    color: var(--muted-foreground);
  }

  .caption {
    font-size: 0.75rem;
    line-height: 1.45;
    color: var(--muted-foreground);
  }

  .link {
    display: inline-flex;
    gap: var(--spacing-xs);
    align-items: center;
    font-size: 0.75rem;
    color: var(--muted-foreground);
    text-decoration: none;
    border-radius: var(--radius-sm);
    transition: color var(--transition-fast);

    :global(.icon) {
      flex-shrink: 0;
      font-size: var(--icon-sm);
    }

    &:hover {
      color: var(--foreground);
    }

    &:focus-visible {
      color: var(--foreground);
      outline: var(--focus-outline);
      outline-offset: 2px;
    }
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

  .value {
    flex: 1;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    text-align: start;
    white-space: nowrap;
  }

  .error {
    font-size: var(--typography-sm);
    color: var(--danger);
  }
</style>
