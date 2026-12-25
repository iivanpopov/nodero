<script lang="ts">
  import { Switch, Typography } from "@nodero/ui"

  import { getReduceMotion, setReduceMotion } from "#common/lib/motion.ts"

  let reduceMotion = $state(getReduceMotion())

  const handleReduceMotionChange = (event: Event & { currentTarget: HTMLInputElement }) => {
    void setReduceMotion(event.currentTarget.checked, event.currentTarget)
  }
</script>

<svelte:head>
  <title>Settings | Nodero</title>
</svelte:head>

<div class="page">
  <section class="section" aria-labelledby="motion-heading">
    <Typography variant="body">
      {#snippet render(props)}
        <h2 {...props} id="motion-heading">Motion</h2>
      {/snippet}
    </Typography>

    <div class="row">
      <div class="row-text">
        <label for="reduce-motion" class="row-label">Disable animations</label>
        <p id="reduce-motion-description" class="row-description">
          Turn off transitions and animations across the app, even when your system allows motion.
        </p>
      </div>

      <Switch
        id="reduce-motion"
        bind:checked={reduceMotion}
        aria-describedby="reduce-motion-description"
        onchange={handleReduceMotionChange}
      />
    </div>
  </section>
</div>

<style>
  .page {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xl);
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
  }

  .row {
    display: flex;
    gap: var(--spacing-xl);
    align-items: center;
    justify-content: space-between;
  }

  .row-text {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-width: 0;
  }

  .row-label {
    font-size: 0.875rem;
    font-weight: 500;
    line-height: 1.4;
    color: var(--foreground);
    cursor: pointer;
  }

  .row-description {
    max-width: 60ch;
    font-size: var(--typography-sm);
    line-height: 1.5;
    letter-spacing: 0.01em;
    color: var(--muted-foreground);
    text-wrap: pretty;
  }
</style>
