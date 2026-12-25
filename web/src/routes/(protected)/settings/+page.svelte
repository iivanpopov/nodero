<script lang="ts">
  import { Switch, Typography } from "@nodero/ui"

  import { getReduceMotion, setReduceMotion } from "./_/lib/motion.ts"

  let reduceMotion = $state(getReduceMotion())
</script>

<svelte:head>
  <title>Preferences | Nodero</title>
</svelte:head>

<div class="root">
  <section class="section">
    <Typography variant="body">
      {#snippet render(props)}
        <h2 {...props}>Motion</h2>
      {/snippet}
    </Typography>

    <div class="item">
      <div class="heading">
        <label for="reduce-motion" class="label">Disable animations</label>
        <p id="reduce-motion-description" class="description">
          Turn off transitions and animations across the app, even when your system allows motion.
        </p>
      </div>

      <Switch
        id="reduce-motion"
        bind:checked={reduceMotion}
        aria-describedby="reduce-motion-description"
        onchange={(event) => setReduceMotion(event.currentTarget)}
      />
    </div>
  </section>
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xl);
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-lg);
  }

  .item {
    display: flex;
    gap: var(--spacing-xl);
    align-items: center;
    justify-content: space-between;
  }

  .heading {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-width: 0;
  }

  .label {
    font-size: 0.875rem;
    font-weight: 500;
    line-height: 1.4;
    color: var(--foreground);
    cursor: pointer;
  }

  .description {
    max-width: 60ch;
    font-size: var(--typography-sm);
    line-height: 1.5;
    color: var(--muted-foreground);
    letter-spacing: 0.01em;
    text-wrap: pretty;
  }

  @media (width < 40rem) {
    .item {
      gap: var(--spacing-md);
    }
  }
</style>
