<script module lang="ts">
  const ZONES = [
    ...new Set(["UTC", "Europe/Kyiv", ...Intl.supportedValuesOf("timeZone")]),
  ].toSorted()
</script>

<script lang="ts">
  import {
    AlertDialog,
    Button,
    Combobox,
    Dialog,
    IconButton,
    Input,
    TimeInput,
    Tooltip,
  } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"
  import { tick } from "svelte"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type { ScheduleDTO, ScheduleWindow } from "#api"
  import {
    postApiV1WorkspacesWorkspaceIdSchedulesMutationOptions,
    putApiV1WorkspacesWorkspaceIdSchedulesIdMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import ScheduleTimeline from "#routes/(protected)/[workspaceId]/_/components/schedule-timeline.svelte"
  import {
    DAY_FULL,
    DAY_SHORT,
    WEEKDAYS,
  } from "#routes/(protected)/[workspaceId]/_/constants/schedule.ts"
  import {
    dayLabel,
    describeDays,
    generateSlots,
    validateSlots,
  } from "#routes/(protected)/[workspaceId]/_/lib/schedule.ts"
  import { refreshSchedules } from "#routes/(protected)/[workspaceId]/_/modules/policy/index.ts"

  interface Props {
    workspaceId: number
  }

  let { workspaceId }: Props = $props()

  const createScheduleMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdSchedulesMutationOptions(),
  )
  const updateScheduleMutation = createMutation(() =>
    putApiV1WorkspacesWorkspaceIdSchedulesIdMutationOptions(),
  )

  const pending = $derived(createScheduleMutation.isPending || updateScheduleMutation.isPending)

  const localZone = Intl.DateTimeFormat().resolvedOptions().timeZone

  let dialog: HTMLDialogElement
  let id = $state<number>()
  let name = $state("")
  let timezone = $state(localZone)

  let windows = $state<ScheduleWindow[]>([])
  let days = $state<string[]>([])
  let start = $state("10:00")
  let duration = $state(110)
  let gap = $state(10)
  let count = $state(4)
  let error = $state("")

  let confirmation: HTMLDialogElement

  const generated = $derived(generateSlots(start, duration, gap, count, days))
  const affected = $derived(windows.filter((slot) => slot.days?.some((day) => days.includes(day))))

  const applySlots = () => {
    const remaining = windows.flatMap((slot) => {
      if (!affected.includes(slot)) return [slot]

      const rest = slot.days?.filter((day) => !days.includes(day)) ?? []
      return rest.length > 0 ? [{ ...slot, days: rest }] : []
    })

    windows = [...remaining, ...generated]
    if (confirmation.open) confirmation.close()
  }

  const generate = () => {
    if (generated.length === 0) {
      error = "Select days and make sure all slots fit within one day."
      return
    }

    error = ""
    if (affected.length > 0) confirmation.showModal()
    else applySlots()
  }

  const addSlot = async () => {
    const previous = windows.at(-1)
    const nextDays = previous?.days?.length ? [...previous.days] : WEEKDAYS.slice(0, 5)
    const next = generateSlots(previous?.end || "09:00", 60, 0, 1, nextDays)
    windows.push(next[0] ?? { days: nextDays, start: "", end: "" })

    await tick()
    dialog.querySelector<HTMLInputElement>(".item:last-child [data-slot-start]")?.focus()
  }

  const toggleDay = (selected: string[], day: string) =>
    WEEKDAYS.filter((value) =>
      value === day ? !selected.includes(value) : selected.includes(value),
    )

  const submit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (pending) return
    error = name.trim() ? validateSlots(windows) : "Enter a name."
    if (error) return
    const path = { workspace_id: workspaceId }
    const body = { name: name.trim(), timezone, windows: $state.snapshot(windows) }
    const result = await toResult(
      id
        ? updateScheduleMutation.mutateAsync({ path: { ...path, id }, body })
        : createScheduleMutation.mutateAsync({ path, body }),
    )
    if (!result.ok) {
      error = formatApiError(result.error, "Failed to save schedule.")
      return
    }
    dialog.close()
    await refreshSchedules(path.workspace_id)
  }

  export const open = (schedule?: ScheduleDTO) => {
    id = schedule?.id
    name = schedule?.name ?? ""
    timezone = schedule?.timezone ?? localZone
    days = [...(schedule?.windows?.[0]?.days ?? WEEKDAYS.slice(0, 5))]
    start = "10:00"
    duration = 110
    gap = 10
    count = 4
    error = ""
    windows = schedule?.windows?.map((slot) => ({ ...slot, days: [...(slot.days ?? [])] })) ?? []
    dialog.showModal()
  }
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

{#snippet dayPicker(selected: string[], change: (next: string[]) => void, label: string)}
  <div class="days" role="group" aria-label={label}>
    {#each WEEKDAYS as day}
      <button
        type="button"
        class="day"
        aria-pressed={selected.includes(day)}
        onclick={() => change(toggleDay(selected, day))}
      >
        {dayLabel(day)}
      </button>
    {/each}
  </div>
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

<Dialog.Root>
  <Dialog.Popup aria-label={id ? "Edit schedule" : "Create schedule"}>
    {#snippet render(props)}
      <dialog {...props} class={[props.class, "root"]} bind:this={dialog}>
        <form onsubmit={submit} class="form">
          <div class="header">
            <Dialog.Title>{id ? "Edit schedule" : "Create schedule"}</Dialog.Title>
            <Tooltip.Trigger content="Close">
              {#snippet render(tooltipProps)}
                <IconButton
                  {...tooltipProps}
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label="Close"
                  onclick={() => dialog.close()}
                >
                  <IconCancel aria-hidden="true" />
                </IconButton>
              {/snippet}
            </Tooltip.Trigger>
          </div>

          <div class="body">
            <div class="grid">
              <label class="field">
                <span class="label">Name</span>
                <Input
                  bind:value={name}
                  maxlength={128}
                  required
                  placeholder="School hours"
                  autofocus
                />
              </label>
              <div class="field">
                <span class="label">Time zone</span>
                <Combobox.Root bind:value={timezone}>
                  <Combobox.Trigger>
                    {#snippet render(triggerProps)}
                      <Button
                        {...triggerProps}
                        type="button"
                        aria-label="Time zone"
                        variant="secondary"
                        class="picker"
                      >
                        <span class="value">{timezone}</span>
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

            <fieldset class="generator">
              <legend class="section">Generate time slots</legend>
              <div class="field">
                <span class="label">Repeat on</span>
                {@render dayPicker(days, (next) => (days = next), "Generator days")}
              </div>

              <div class="fields">
                <label class="field">
                  <span class="label">Start</span>
                  <TimeInput.Root bind:value={start}>
                    <TimeInput.Group>
                      <TimeInput.Input />
                      <TimeInput.Trigger />
                    </TimeInput.Group>
                    {@render timePopup()}
                  </TimeInput.Root>
                </label>
                <label class="field">
                  <span class="label">Slot (min)</span>
                  <Input
                    type="number"
                    class="tabular"
                    value={String(duration)}
                    oninput={(event) => (duration = event.currentTarget.valueAsNumber)}
                  />
                </label>
                <label class="field">
                  <span class="label">Break (min)</span>
                  <Input
                    type="number"
                    class="tabular"
                    value={String(gap)}
                    oninput={(event) => (gap = event.currentTarget.valueAsNumber)}
                  />
                </label>
                <label class="field">
                  <span class="label">Count</span>
                  <Input
                    type="number"
                    class="tabular"
                    value={String(count)}
                    oninput={(event) => (count = event.currentTarget.valueAsNumber)}
                  />
                </label>
              </div>

              <div class="actions">
                <span class="caption">
                  {#if generated.length}
                    {describeDays(days)}, {generated[0].start} –
                    {generated[generated.length - 1].end}
                  {:else}
                    Check days and times
                  {/if}
                </span>
                <Button variant="secondary" size="sm" type="button" onclick={generate}>
                  Generate slots
                </Button>
              </div>
            </fieldset>

            <section class="list" aria-label="Time slots">
              <div class="actions">
                <h2 class="section">Time slots</h2>
                <Button variant="secondary" size="sm" type="button" onclick={addSlot}>
                  Add slot
                </Button>
              </div>
              {#if windows.length}
                <div class="timeline">
                  <ScheduleTimeline {windows} scale="full" />
                </div>
                <div class="slots">
                  {#each windows as slot, index}
                    <div class="item">
                      <div class="range">
                        <TimeInput.Root bind:value={slot.start}>
                          <TimeInput.Group>
                            <TimeInput.Input
                              data-slot-start
                              aria-label={`Start of slot ${index + 1}`}
                              required
                            />
                            <TimeInput.Trigger />
                          </TimeInput.Group>
                          {@render timePopup()}
                        </TimeInput.Root>
                        <span class="dash">–</span>
                        <TimeInput.Root
                          value={slot.end === "24:00" ? "00:00" : slot.end}
                          onValueChange={(next) => (slot.end = next === "00:00" ? "24:00" : next)}
                        >
                          <TimeInput.Group>
                            <TimeInput.Input
                              aria-label={`End of slot ${index + 1}, midnight ends the day`}
                              required
                            />
                            <TimeInput.Trigger />
                          </TimeInput.Group>
                          {@render timePopup()}
                        </TimeInput.Root>
                      </div>
                      {@render compactDayPicker(
                        slot.days ?? [],
                        (next) => (slot.days = next),
                        `Days for slot ${index + 1}`,
                      )}
                      <Tooltip.Trigger content="Remove slot">
                        {#snippet render(tooltipProps)}
                          <IconButton
                            {...tooltipProps}
                            type="button"
                            variant="ghost"
                            size="sm"
                            aria-label={`Remove slot ${index + 1}`}
                            onclick={() => windows.splice(index, 1)}
                          >
                            <IconCancel />
                          </IconButton>
                        {/snippet}
                      </Tooltip.Trigger>
                    </div>
                  {/each}
                </div>
              {:else}
                <p class="caption">Generate slots above or add a single slot.</p>
              {/if}
            </section>

            {#if error}<p class="error" role="alert">{error}</p>{/if}
          </div>

          <div class="footer">
            <Button type="button" variant="ghost" onclick={() => dialog.close()}>Cancel</Button>
            <Button variant="primary" type="submit" aria-disabled={pending} aria-busy={pending}>
              {id ? "Save" : "Create"}
            </Button>
          </div>
        </form>
      </dialog>
    {/snippet}
  </Dialog.Popup>
</Dialog.Root>

<AlertDialog.Root>
  <AlertDialog.Popup aria-label="Replace time slots">
    {#snippet render(props)}
      <dialog {...props} bind:this={confirmation}>
        <AlertDialog.Title>Replace time slots?</AlertDialog.Title>
        <AlertDialog.Description>
          On {describeDays(days)}, replace the times below with {generated.length} new
          {generated.length === 1 ? "slot" : "slots"}. Other days stay unchanged.
        </AlertDialog.Description>
        <ul class="changes">
          {#each affected as slot}
            <li>
              {describeDays(slot.days?.filter((day) => days.includes(day)) ?? [])}
              {slot.start || "…"} – {slot.end || "…"}
            </li>
          {/each}
        </ul>
        <div class="confirm">
          <Button variant="ghost" onclick={() => confirmation.close()}>Cancel</Button>
          <Button variant="danger" onclick={applySlots}>Replace</Button>
        </div>
      </dialog>
    {/snippet}
  </AlertDialog.Popup>
</AlertDialog.Root>

<style>
  .root {
    gap: 0;
    inline-size: min(38rem, calc(100% - var(--spacing-xl)));
    padding: 0;
    overflow: hidden;
  }

  .form {
    display: flex;
    flex-direction: column;
    max-block-size: calc(100dvh - var(--spacing-2xl));
  }

  .header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-end: 1px solid var(--border);
  }

  .body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--spacing-xl);
    min-inline-size: 0;
    padding: var(--spacing-lg);
    overflow-y: auto;
  }

  .section {
    padding: 0;
    font-size: var(--typography-md);
    font-weight: 500;
    color: var(--foreground);
  }

  .generator {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
    min-inline-size: 0;
    padding: 0;
    margin: 0;
    border: 0;
  }

  legend.section {
    margin-block-end: var(--spacing-xs);
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
    min-inline-size: 0;
    padding-block-start: var(--spacing-lg);
    border-block-start: 1px solid var(--border);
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

    :global(.tabular) {
      font-variant-numeric: tabular-nums;
    }
  }

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    line-height: 1.4;
    color: var(--label-foreground);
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

  .fields {
    display: grid;
    grid-template-columns: 1.4fr 1fr 1fr 0.8fr;
    gap: var(--spacing-md);
    align-items: end;
  }

  .days {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    gap: var(--spacing-xs);
  }

  .day {
    min-block-size: var(--control-sm);
    padding-inline: 0;
    font-size: var(--typography-sm);
    font-weight: 500;
    color: var(--muted-foreground);
    cursor: pointer;
    background-color: var(--control);
    border: 1px solid var(--border-control);
    border-radius: var(--radius-md);
    transition:
      color var(--transition-fast),
      background-color var(--transition-fast),
      border-color var(--transition-fast);

    &:hover {
      color: var(--foreground);
      border-color: var(--border-highlight);
    }

    &:focus-visible {
      outline: var(--focus-outline);
      outline-offset: 2px;
    }

    &[aria-pressed="true"] {
      color: var(--brand);
      background-color: var(--brand-tint);
      border-color: var(--brand-tint-border);
    }
  }

  .timeline {
    margin-block-end: 4px;
  }

  .slots {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-block-size: 232px;
    padding-inline-end: 2px;
    overflow: hidden auto;
    overscroll-behavior: contain;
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
    min-inline-size: 26px;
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
      background-color: var(--hover-item);
    }

    &:focus-visible {
      outline: var(--focus-outline);
      outline-offset: -2px;
    }

    &[aria-pressed="true"] {
      color: var(--brand);
      background-color: var(--brand-tint);
    }
  }

  .dash {
    color: var(--muted-foreground);
  }

  .changes {
    max-block-size: 12rem;
    overflow: auto;
    font-size: var(--control-font);
  }

  .actions,
  .footer,
  .confirm {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: space-between;

    :global(.nds-button) {
      flex: none;
      inline-size: fit-content;
    }
  }

  .footer {
    flex-shrink: 0;
    justify-content: flex-end;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-start: 1px solid var(--border);
  }

  .confirm {
    justify-content: flex-end;
  }

  .error {
    font-size: var(--control-font);
    color: var(--danger);
  }

  @media (width < 40rem) {
    .header {
      padding: var(--spacing-md);
    }

    .body {
      padding: var(--spacing-md);
    }

    .footer {
      padding: var(--spacing-sm) var(--spacing-md);
    }

    .grid {
      grid-template-columns: minmax(0, 1fr);
    }

    .fields {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 10px;
    }

    .days {
      gap: 4px;
    }

    .day {
      font-size: var(--typography-xs);
    }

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
</style>
