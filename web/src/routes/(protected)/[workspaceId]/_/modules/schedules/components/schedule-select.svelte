<script lang="ts">
  import { resolve } from "$app/paths"
  import { Button, Combobox } from "@nodero/ui"

  import IconSettings from "~icons/hugeicons/settings-01"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type { ScheduleDTO } from "#api"

  import type { ScheduleChoice } from "../lib/schedule.ts"
  import { describeDays, describeIntervalSummary, groupIntervalsByDays } from "../lib/schedule.ts"
  import ScheduleTimeline from "./schedule-timeline.svelte"

  interface Props {
    workspaceId: number
    schedules: readonly ScheduleDTO[]
    isPending: boolean
    isError: boolean
    choice: ScheduleChoice | "new"
    onCreate?: () => void
    onChange: (choice: ScheduleChoice) => void
  }

  let { workspaceId, schedules, isPending, isError, choice, onCreate, onChange }: Props = $props()

  const selected = $derived(schedules.find((schedule) => schedule.id === choice))

  const options = $derived([
    { value: "inherit", label: "Use inherited schedule" },
    { value: "always", label: "Always on (24/7)" },
    ...(onCreate ? [{ value: "new", label: "Create schedule" }] : []),
    ...schedules.map((schedule) => ({
      value: String(schedule.id),
      label: schedule.name,
    })),
  ])

  const value = $derived(String(choice))
  const label = $derived(
    options.find((option) => option.value === value)?.label ??
      (isPending ? "Loading…" : "Schedule unavailable"),
  )

  const handleChange = (next: string) => {
    if (next === "new") {
      onCreate?.()
      return
    }
    if (next === "always" || next === "inherit") {
      onChange(next)
      return
    }
    const id = Number(next)
    if (schedules.some((schedule) => schedule.id === id)) onChange(id)
  }
</script>

<div class="field">
  <div class="item">
    <span class="label">Schedule</span>
    {#if !onCreate}
      <a
        class="link"
        href={resolve("/(protected)/[workspaceId]/schedules", {
          workspaceId: String(workspaceId),
        })}
      >
        <IconSettings class="icon" aria-hidden="true" />
        Manage schedules
      </a>
    {/if}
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

{#if choice !== "new"}
  {#if choice === "always"}
    <p class="caption">Runs 24/7 (ignores inherited schedule).</p>
  {:else if isError}
    <p class="error" role="alert">Failed to load schedules.</p>
  {:else if isPending}
    <p class="caption" role="status">Loading…</p>
  {:else if selected}
    <div class="preview">
      {#each groupIntervalsByDays(selected.windows ?? []) as intervals, index (index)}
        <div class="group">
          <div class="item">
            <span class="days">{describeDays(intervals[0].days ?? [])}</span>
            {#if index === 0}
              <span class="zone">{selected.timezone}</span>
            {/if}
          </div>
          <ScheduleTimeline windows={intervals} scale="compact" />
          <span class="summary">{describeIntervalSummary(intervals)}</span>
        </div>
      {/each}
    </div>
  {/if}
{/if}

<style>
  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-inline-size: 0;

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
