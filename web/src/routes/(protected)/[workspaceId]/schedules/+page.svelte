<script lang="ts">
  import { page } from "$app/state"
  import { Button, Typography } from "@nodero/ui"

  import IconPlus from "~icons/hugeicons/plus-sign"

  import SchedulesSection from "./_/components/schedules-section.svelte"

  const workspaceId = $derived(Number(page.params.workspaceId))

  let schedulesSection = $state<ReturnType<typeof SchedulesSection>>()
</script>

<svelte:head>
  <title>Schedules | Nodero</title>
</svelte:head>

<div class="root">
  <header class="header">
    <div class="title">
      <Typography variant="heading">
        {#snippet render(props)}
          <h1 {...props}>Schedules</h1>
        {/snippet}
      </Typography>
      <p class="subtitle">Define local time windows for rule groups and devices.</p>
    </div>

    <div class="actions">
      <Button variant="primary" size="sm" onclick={() => schedulesSection?.openCreate()}>
        <IconPlus aria-hidden="true" />
        Create schedule
      </Button>
    </div>
  </header>

  {#key workspaceId}
    <SchedulesSection bind:this={schedulesSection} {workspaceId} />
  {/key}
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xl);
  }

  .header {
    display: flex;
    flex-wrap: wrap;
    gap: var(--spacing-md);
    align-items: center;
    justify-content: space-between;
  }

  .title {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .subtitle {
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .actions {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }
</style>
