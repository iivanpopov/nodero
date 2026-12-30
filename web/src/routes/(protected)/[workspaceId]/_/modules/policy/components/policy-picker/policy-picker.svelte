<script lang="ts">
  import { Popover } from "@nodero/ui"

  import type { BindingDTO, ScheduleDTO } from "#api"

  import type { PolicyAdapter } from "../../lib/policy.ts"
  import PolicyTrigger from "../policy-trigger.svelte"
  import PolicyForm from "./components/policy-form.svelte"

  interface Props {
    policy: PolicyAdapter
    name: string
    schedule?: ScheduleDTO
    target: "group" | "rule"
    targetId: number
    binding: BindingDTO
    effectiveScheduleId?: number
    inheritedOn?: boolean
    hasParent?: boolean
    hasChildren?: boolean
  }

  let {
    policy,
    name,
    schedule,
    target,
    targetId,
    binding,
    effectiveScheduleId,
    inheritedOn = false,
    hasParent = false,
    hasChildren = false,
  }: Props = $props()

  let open = $state(false)
  let mounted = $state(false)
  let openCount = $state(0)
  let popup = $state<HTMLDivElement | null>(null)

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

{#snippet triggerControl(triggerProps: Record<string, unknown>)}
  <PolicyTrigger
    {name}
    {schedule}
    isCleared={binding.clear_schedule === true}
    hasActiveSchedule={Boolean(effectiveScheduleId) && !binding.clear_schedule}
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
              <strong class="title">{name}</strong>
              <PolicyForm
                {policy}
                {target}
                {targetId}
                {binding}
                {effectiveScheduleId}
                {inheritedOn}
                {hasParent}
                {hasChildren}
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
</style>
