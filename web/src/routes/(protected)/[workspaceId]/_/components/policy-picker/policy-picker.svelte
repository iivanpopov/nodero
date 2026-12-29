<script lang="ts">
  import { IconButton, Popover, Tooltip } from "@nodero/ui"

  import IconCalendar from "~icons/hugeicons/calendar-03"

  import type { BindingDTO } from "#api"

  import PolicyForm from "./components/policy-form.svelte"

  interface Props {
    workspaceId: number
    scope: "device" | "device-group" | "rule-group"
    id: number
    name: string
    scheduleName?: string
    scheduleSummary?: string
    target: "group" | "rule"
    targetId: number
    binding: BindingDTO
    effectiveScheduleId?: number
    inheritedOn?: boolean
    hasParent?: boolean
  }

  let {
    workspaceId,
    scope,
    id,
    name,
    scheduleName,
    scheduleSummary,
    target,
    targetId,
    binding,
    effectiveScheduleId,
    inheritedOn = false,
    hasParent = false,
  }: Props = $props()

  let open = $state(false)
  let mounted = $state(false)
  let openCount = $state(0)
  let popup = $state<HTMLDivElement | null>(null)

  const path = $derived({ workspace_id: workspaceId, scope, id })

  const closePopover = () => popup?.hidePopover()

  const handleToggle = (event: ToggleEvent) => {
    const nextOpen = event.newState === "open"
    open = nextOpen
    if (nextOpen) {
      openCount += 1
      mounted = true
    }
  }

  const handlePopupTransitionEnd = (event: TransitionEvent) => {
    if (!open && event.target === popup && event.propertyName === "opacity") {
      mounted = false
    }
  }
</script>

{#snippet triggerControl(props: Record<string, unknown>)}
  {#if scheduleName}
    <Tooltip.Trigger content={scheduleSummary ?? scheduleName}>
      {#snippet render(tooltipProps)}
        <button
          {...props}
          {...tooltipProps}
          type="button"
          class="chip"
          aria-label={`Policy for ${name}`}
        >
          <IconCalendar class="icon" aria-hidden="true" />
          <span class="label">{scheduleName}</span>
        </button>
      {/snippet}
    </Tooltip.Trigger>
  {:else}
    <Tooltip.Trigger content="Assign schedule">
      {#snippet render(tooltipProps)}
        <IconButton
          {...props}
          {...tooltipProps}
          variant="ghost"
          size="sm"
          aria-label={`Policy for ${name}`}
        >
          <span
            class="indicator"
            data-active={effectiveScheduleId || binding.schedule_id ? "" : undefined}
          >
            <IconCalendar />
          </span>
        </IconButton>
      {/snippet}
    </Tooltip.Trigger>
  {/if}
{/snippet}

<Popover.Root>
  <Popover.Trigger render={triggerControl} />
  <Popover.Popup align="end" class="policy-popup" ontoggle={handleToggle}>
    {#snippet render(props)}
      <div {...props} bind:this={popup} ontransitionend={handlePopupTransitionEnd}>
        {#if mounted}
          {#key openCount}
            <div class="root">
              <strong class="title">{name}</strong>
              <PolicyForm
                {path}
                {target}
                {targetId}
                {binding}
                {effectiveScheduleId}
                {inheritedOn}
                {hasParent}
                onSaved={closePopover}
              />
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
