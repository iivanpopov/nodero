<script lang="ts">
  import { resolve } from "$app/paths"
  import { Button, Combobox } from "@nodero/ui"

  import IconSettings from "~icons/hugeicons/settings-01"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type { ScheduleDTO } from "#api"
  import ScheduleTimeline from "#routes/(protected)/[workspaceId]/_/components/schedule-timeline.svelte"
  import {
    describeDays,
    describeSlotSummary,
    groupSlotsByDays,
  } from "#routes/(protected)/[workspaceId]/_/lib/schedule.ts"

  interface Props {
    workspaceId: number
    schedules: readonly ScheduleDTO[]
    isPending: boolean
    isError: boolean
    scheduleId?: number
    clearSchedule: boolean
    onChange: (scheduleId: number | undefined, clearSchedule: boolean) => void
  }

  let { workspaceId, schedules, isPending, isError, scheduleId, clearSchedule, onChange }: Props =
    $props()

  const selected = $derived(schedules.find((schedule) => schedule.id === scheduleId))

  const options = $derived([
    { value: "0", label: "Use default schedule" },
    { value: "always", label: "Always on (24/7)" },
    ...schedules.map((schedule) => ({
      value: String(schedule.id),
      label: schedule.name,
    })),
  ])

  const value = $derived(clearSchedule ? "always" : String(scheduleId ?? 0))
  const label = $derived(
    clearSchedule ? "Always on (24/7)" : (selected?.name ?? "Use default schedule"),
  )

  const handleChange = (next: string) => {
    if (next === "always") {
      onChange(undefined, true)
      return
    }
    onChange(Number(next) || undefined, false)
  }
</script>

<div class="field">
  <div class="item">
    <span class="label">Schedule</span>
    <a
      class="link"
      href={resolve("/(protected)/[workspaceId]/schedules", {
        workspaceId: String(workspaceId),
      })}
    >
      <IconSettings class="icon" aria-hidden="true" />
      Manage schedules
    </a>
  </div>

  <Combobox.Root {value} onValueChange={handleChange}>
    <Combobox.Trigger>
      {#snippet render(triggerProps)}
        <Button
          {...triggerProps}
          type="button"
          aria-label="Schedule"
          variant="secondary"
          class="picker"
        >
          <span class="value">{label}</span>
          <IconUnfoldMore class="chevron" aria-hidden="true" />
        </Button>
      {/snippet}
    </Combobox.Trigger>
    <Combobox.Popup side="bottom" align="start">
      <Combobox.Input aria-label="Search schedule" placeholder="Search…" />
      <Combobox.List aria-label="Schedule">
        {#each options as option (option.value)}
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
</div>

{#if clearSchedule}
  <p class="caption">Runs 24/7 (ignores inherited schedule).</p>
{:else if isError}
  <p class="error" role="alert">Failed to load schedules.</p>
{:else if isPending}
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

<style>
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

  .value {
    flex: 1;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    text-align: start;
    white-space: nowrap;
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

  .error {
    font-size: var(--typography-sm);
    color: var(--danger);
  }
</style>
