<script module lang="ts">
  const FULL_TICKS = [
    { label: "00:00", pos: "0%", align: "start", minor: false },
    { label: "06:00", pos: "25%", align: "center", minor: true },
    { label: "12:00", pos: "50%", align: "center", minor: false },
    { label: "18:00", pos: "75%", align: "center", minor: true },
    { label: "24:00", pos: "100%", align: "end", minor: false },
  ] as const

  const COMPACT_TICKS = [
    { label: "00:00", pos: "0%", align: "start", minor: false },
    { label: "12:00", pos: "50%", align: "center", minor: false },
    { label: "24:00", pos: "100%", align: "end", minor: false },
  ] as const

  const TICKS = {
    none: [],
    compact: COMPACT_TICKS,
    full: FULL_TICKS,
  } as const
</script>

<script lang="ts">
  import { Tooltip } from "@nodero/ui"

  import type { ScheduleWindow } from "#api"

  import { minutes } from "../lib/schedule.ts"

  interface Props {
    windows: ScheduleWindow[]
    scale?: "none" | "compact" | "full"
    scaleOnly?: boolean
  }

  let { windows, scale = "none", scaleOnly = false }: Props = $props()

  const ticks = $derived(TICKS[scale])
</script>

<div class="root">
  {#if !scaleOnly}
    <div class="track">
      <span class="tick" style:inset-inline-start="25%" aria-hidden="true"></span>
      <span class="tick" style:inset-inline-start="50%" aria-hidden="true"></span>
      <span class="tick" style:inset-inline-start="75%" aria-hidden="true"></span>
      {#each windows as slot}
        {#if slot.start && slot.end && slot.start < slot.end}
          <Tooltip.Trigger content={`${slot.start} – ${slot.end}`}>
            {#snippet render(tooltipProps)}
              <span
                {...tooltipProps}
                role="img"
                aria-label={`${slot.start} to ${slot.end}`}
                class="item"
                style:inset-inline-start={minutes(slot.start) / 14.4 + "%"}
                style:inline-size={(minutes(slot.end) - minutes(slot.start)) / 14.4 + "%"}
              >
                <span class="bar" aria-hidden="true"></span>
              </span>
            {/snippet}
          </Tooltip.Trigger>
        {/if}
      {/each}
    </div>
  {/if}
  {#if ticks.length > 0}
    <div class="scale" data-header={scaleOnly ? "" : undefined} aria-hidden="true">
      {#each ticks as tick (tick.label)}
        <span
          class="label"
          data-align={tick.align}
          data-minor={tick.minor ? "" : undefined}
          style:inset-inline-start={tick.align === "end" ? undefined : tick.pos}
          style:inset-inline-end={tick.align === "end" ? "0%" : undefined}
        >
          {tick.label}
        </span>
      {/each}
    </div>
  {/if}
</div>

<style>
  .root {
    flex: 1;
    min-inline-size: 4rem;
    container-type: inline-size;
  }

  .track {
    position: relative;
    block-size: 8px;
    background-color: var(--hover-item);
    border-radius: var(--radius-full);
  }

  .tick {
    position: absolute;
    inset-block: 0;
    inline-size: 1px;
    pointer-events: none;
    background-color: var(--border);
  }

  .bar {
    display: block;
    inline-size: 100%;
    block-size: 8px;
    background-color: color-mix(in oklab, var(--brand) 50%, transparent);
    border-radius: var(--radius-full);
    transition: background-color var(--transition-fast);
  }

  .item {
    position: absolute;
    inset-block: -6px;
    z-index: 1;
    display: flex;
    align-items: center;
    padding-block: 6px;
    cursor: default;

    &:hover .bar {
      background-color: color-mix(in oklab, var(--brand) 80%, transparent);
    }
  }

  .scale {
    position: relative;
    block-size: 14px;
    margin-block-start: 4px;
    font-size: 10px;
    font-weight: 400;
    font-variant-numeric: tabular-nums;
    line-height: 1.4;
    color: var(--subtle-foreground);
    text-transform: none;
    letter-spacing: 0;

    &[data-header] {
      margin-block-start: 0;
    }
  }

  .label {
    position: absolute;
    inset-block-start: 0;
    white-space: nowrap;

    &[data-align="center"] {
      translate: -50% 0;
    }
  }

  @container (width < 260px) {
    .label[data-minor] {
      display: none;
    }
  }
</style>
