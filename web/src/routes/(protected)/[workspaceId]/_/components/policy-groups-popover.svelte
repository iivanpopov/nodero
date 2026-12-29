<script lang="ts">
  import { Button, IconButton, Popover, Tooltip } from "@nodero/ui"

  import IconCalendar from "~icons/hugeicons/calendar-03"

  import PolicyTree from "./policy-tree.svelte"

  interface Props {
    workspaceId: number
    scope: "device" | "device-group"
    id: number
    name: string
  }

  let { workspaceId, scope, id, name }: Props = $props()

  let open = $state(false)
  let mounted = $state(false)
  let openCount = $state(0)
  let popup = $state<HTMLDivElement | null>(null)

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
  {#if scope === "device-group"}
    <Button {...props} variant="secondary" size="sm" class="trigger">
      <IconCalendar data-icon />Manage rules
    </Button>
  {:else}
    <Tooltip.Trigger content="Manage rules">
      {#snippet render(tooltipProps)}
        <IconButton
          {...props}
          {...tooltipProps}
          variant="ghost"
          size="sm"
          aria-label={`Policy for ${name}`}
        >
          <IconCalendar />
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
              <div class="body">
                <PolicyTree {workspaceId} {scope} {id} showRules={scope === "device"} hideHeading />
              </div>
              <div class="footer">
                <Popover.Close>
                  {#snippet render(closeProps)}
                    <Button {...closeProps} variant="ghost" size="sm">Done</Button>
                  {/snippet}
                </Popover.Close>
              </div>
            </div>
          {/key}
        {/if}
      </div>
    {/snippet}
  </Popover.Popup>
</Popover.Root>

<style>
  :global(.trigger) {
    flex: none;
    inline-size: fit-content;
  }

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
    min-inline-size: 0;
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

  .body {
    max-block-size: min(24rem, 60dvh);
    padding: 12px 16px;
    overflow-y: auto;
  }

  .footer {
    display: flex;
    gap: 8px;
    align-items: center;
    justify-content: flex-end;
    padding: 10px 16px;
    border-block-start: 1px solid var(--border);

    :global(.nds-button) {
      flex: none;
      inline-size: fit-content;
      width: auto;
    }
  }
</style>
