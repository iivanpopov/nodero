<script module lang="ts">
  import { dayLabel, normalizeTimezone } from "../lib/schedule.ts"

  const ZONES = [
    ...new Set([
      "UTC",
      "Europe/Kyiv",
      ...Intl.supportedValuesOf("timeZone").map(normalizeTimezone),
    ]),
  ].toSorted()
</script>

<script lang="ts">
  import { Button, Combobox, IconButton, Input, TimeInput, Tooltip } from "@nodero/ui"
  import { tick } from "svelte"
  import { MediaQuery } from "svelte/reactivity"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type { ScheduleDraft } from "../lib/draft.svelte.ts"
  import { DAY_FULL, DAY_SHORT, WEEKDAYS } from "../constants/schedule.ts"
  import ScheduleTimeline from "./schedule-timeline.svelte"

  interface Props {
    draft: ScheduleDraft
    standalone?: boolean
  }

  let { draft, standalone = false }: Props = $props()

  const finePointer = new MediaQuery("(pointer: fine)")

  let list = $state<HTMLDivElement>()

  const addInterval = async () => {
    draft.addInterval()
    await tick()
    list?.querySelector<HTMLInputElement>(".item:last-child [data-interval-start]")?.focus()
  }

  const toggleDay = (selected: string[], day: string) =>
    WEEKDAYS.filter((value) =>
      value === day ? !selected.includes(value) : selected.includes(value),
    )
</script>

{#snippet timePopup()}
  <TimeInput.Popup>
    <TimeInput.List part="hour">
      {#each TimeInput.HOURS as hour (hour)}
        <TimeInput.Option value={hour} />
      {/each}
    </TimeInput.List>
    <TimeInput.List part="minute">
      {#each TimeInput.MINUTES as minute (minute)}
        <TimeInput.Option value={minute} />
      {/each}
    </TimeInput.List>
  </TimeInput.Popup>
{/snippet}

{#snippet compactDayPicker(selected: string[], change: (next: string[]) => void, label: string)}
  <div class="segments" role="group" aria-label={label}>
    {#each WEEKDAYS as day}
      <Tooltip.Trigger content={DAY_FULL[day] ?? dayLabel(day)}>
        {#snippet render(tooltipProps)}
          <button
            {...tooltipProps}
            type="button"
            class="segment"
            aria-label={dayLabel(day)}
            aria-pressed={selected.includes(day)}
            onclick={() => change(toggleDay(selected, day))}
          >
            {DAY_SHORT[day] ?? dayLabel(day)}
          </button>
        {/snippet}
      </Tooltip.Trigger>
    {/each}
  </div>
{/snippet}

<div class="root">
  <div class="grid">
    <label class="field">
      <span class="label">{standalone ? "Name" : "Schedule name"}</span>
      <Input
        bind:value={draft.name}
        maxlength={128}
        required
        placeholder="School hours"
        autofocus={standalone && finePointer.current}
      />
    </label>
    <div class="field">
      <span class="label">Time zone</span>
      <Combobox.Root bind:value={draft.timezone}>
        <Combobox.Trigger>
          {#snippet render(triggerProps)}
            <Button
              {...triggerProps}
              type="button"
              aria-label="Time zone"
              variant="secondary"
              class="picker"
            >
              <span class="value">{draft.timezone}</span>
              <IconUnfoldMore class="chevron" aria-hidden="true" />
            </Button>
          {/snippet}
        </Combobox.Trigger>
        <Combobox.Popup side="bottom" align="start">
          <Combobox.Input aria-label="Search time zone" placeholder="Search…" />
          <Combobox.List aria-label="Time zone">
            {#each ZONES as option (option)}
              <Combobox.Item value={option} label={option}>
                <span>{option}</span>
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
  </div>

  <section class="list" aria-label="Time intervals">
    <div class="actions">
      <h2 class="section">Time intervals</h2>
      <Button variant="secondary" size="sm" type="button" onclick={addInterval}>
        Add interval
      </Button>
    </div>
    {#if draft.windows.length}
      <div class="timeline">
        <ScheduleTimeline windows={draft.windows} scale="full" />
      </div>
      <div class="intervals" bind:this={list}>
        {#each draft.windows as interval, index}
          <div class="item">
            <div class="range">
              <TimeInput.Root bind:value={interval.start}>
                <TimeInput.Group>
                  <TimeInput.Input
                    data-interval-start
                    aria-label={`Start of interval ${index + 1}`}
                    required
                  />
                  <TimeInput.Trigger />
                </TimeInput.Group>
                {@render timePopup()}
              </TimeInput.Root>
              <span class="dash">–</span>
              <TimeInput.Root
                value={interval.end === "24:00" ? "00:00" : interval.end}
                onValueChange={(next) => (interval.end = next === "00:00" ? "24:00" : next)}
              >
                <TimeInput.Group>
                  <TimeInput.Input
                    aria-label={`End of interval ${index + 1}, midnight ends the day`}
                    required
                  />
                  <TimeInput.Trigger />
                </TimeInput.Group>
                {@render timePopup()}
              </TimeInput.Root>
            </div>
            {@render compactDayPicker(
              interval.days ?? [],
              (next) => (interval.days = next),
              `Days for interval ${index + 1}`,
            )}
            <Tooltip.Trigger content="Remove interval">
              {#snippet render(tooltipProps)}
                <IconButton
                  {...tooltipProps}
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label={`Remove interval ${index + 1}`}
                  onclick={() => draft.windows.splice(index, 1)}
                >
                  <IconCancel />
                </IconButton>
              {/snippet}
            </Tooltip.Trigger>
          </div>
        {/each}
      </div>
    {:else}
      <p class="caption">Add at least one interval.</p>
    {/if}
  </section>
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
    min-inline-size: 0;
    container-type: inline-size;
  }

  .section {
    margin: 0;
    font-size: var(--typography-md);
    font-weight: 500;
    color: var(--foreground);
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
    min-inline-size: 0;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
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

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    line-height: 1.4;
    color: var(--foreground);
  }

  .caption {
    font-size: var(--typography-sm);
    font-weight: 400;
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

  .grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--spacing-md);
  }

  .timeline {
    margin-block-end: 4px;
  }

  .intervals {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
  }

  .item {
    display: grid;
    grid-template-columns: auto minmax(0, 1fr) auto;
    gap: var(--spacing-sm);
    align-items: center;
  }

  .range {
    display: grid;
    grid-template-columns: 108px auto 108px;
    gap: 6px;
    align-items: center;
  }

  .segments {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    gap: 2px;
    padding: 2px;
    background-color: var(--control);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);
  }

  .segment {
    min-inline-size: 0;
    min-block-size: 28px;
    padding-inline: 0;
    font-size: var(--typography-xs);
    font-weight: 500;
    color: var(--muted-foreground);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--radius-sm);
    transition:
      color var(--transition-fast),
      background-color var(--transition-fast);

    &:hover {
      color: var(--foreground);
      background-color: var(--hover);
    }

    &:focus-visible {
      outline: 2px solid transparent;
      box-shadow: var(--focus-ring);
    }

    &[aria-pressed="true"] {
      color: var(--brand);
      background-color: var(--brand-tint);
    }
  }

  .dash {
    color: var(--muted-foreground);
  }

  .actions {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: space-between;

    :global(.nds-button) {
      flex: none;
      inline-size: fit-content;
    }
  }

  @container (width < 31rem) {
    .item {
      grid-template-areas:
        "range remove"
        "segments segments";
      grid-template-columns: minmax(0, 1fr) auto;
      row-gap: 6px;
    }

    .range {
      grid-area: range;
      grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
    }

    .segments {
      grid-area: segments;
    }

    .actions {
      flex-wrap: wrap;
    }
  }

  @container (width < 24rem) {
    .grid {
      grid-template-columns: minmax(0, 1fr);
    }
  }
</style>
