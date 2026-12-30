<script lang="ts">
  import { IconButton, Tooltip } from "@nodero/ui"

  import IconCalendar from "~icons/hugeicons/calendar-03"

  import type { ScheduleDTO } from "#api"
  import { describeSchedule } from "#routes/(protected)/[workspaceId]/_/modules/schedules/index.ts"

  interface Props {
    name: string
    schedule?: ScheduleDTO
    isCleared?: boolean
    hasActiveSchedule?: boolean
    triggerProps: Record<string, unknown>
  }

  let {
    name,
    schedule,
    isCleared = false,
    hasActiveSchedule = false,
    triggerProps,
  }: Props = $props()
</script>

{#if schedule}
  <Tooltip.Trigger content={describeSchedule(schedule)}>
    {#snippet render(tooltipProps)}
      <button
        {...triggerProps}
        {...tooltipProps}
        type="button"
        class="chip"
        data-pinned=""
        aria-label={`Policy for ${name}`}
      >
        <IconCalendar class="icon" aria-hidden="true" />
        <span class="label">{schedule.name}</span>
      </button>
    {/snippet}
  </Tooltip.Trigger>
{:else if isCleared}
  <Tooltip.Trigger content="Always on (24/7)">
    {#snippet render(tooltipProps)}
      <button
        {...triggerProps}
        {...tooltipProps}
        type="button"
        class="chip"
        data-pinned=""
        aria-label={`Policy for ${name}`}
      >
        <IconCalendar class="icon" aria-hidden="true" />
        <span class="label">24/7</span>
      </button>
    {/snippet}
  </Tooltip.Trigger>
{:else}
  <Tooltip.Trigger content="Assign schedule">
    {#snippet render(tooltipProps)}
      <IconButton
        {...triggerProps}
        {...tooltipProps}
        variant="ghost"
        size="sm"
        aria-label={`Policy for ${name}`}
      >
        <span class="indicator" data-active={hasActiveSchedule || undefined}>
          <IconCalendar />
        </span>
      </IconButton>
    {/snippet}
  </Tooltip.Trigger>
{/if}

<style>
  .chip {
    display: inline-flex;
    flex-shrink: 0;
    gap: 4px;
    align-items: center;
    block-size: 22px;
    padding: 0 6px;
    font-size: 0.6875rem;
    font-weight: 500;
    line-height: 1;
    color: var(--label-foreground);
    cursor: pointer;
    background-color: var(--code-surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-sm);
    transition:
      background-color var(--transition-fast),
      border-color var(--transition-fast),
      color var(--transition-fast);

    :global(.icon) {
      flex-shrink: 0;
      font-size: 12px;
      color: var(--muted-foreground);
    }

    &:hover {
      color: var(--foreground);
      background-color: var(--hover-item);
      border-color: var(--border-control);
    }

    &:focus-visible {
      outline: var(--focus-outline);
      outline-offset: 2px;
    }
  }

  .label {
    max-inline-size: var(--policy-chip-max-inline-size, 9rem);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;

    @media (width < 40rem) {
      max-inline-size: 5.75rem;
    }
  }

  .indicator {
    display: inline-flex;
  }

  .indicator[data-active] {
    color: var(--brand);
  }
</style>
