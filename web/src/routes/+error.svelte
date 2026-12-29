<script lang="ts">
  import { resolve } from "$app/paths"
  import { page } from "$app/state"
  import { Typography } from "@nodero/ui"
</script>

<svelte:head>
  <title>{page.status} | Nodero</title>
</svelte:head>

<main class="root">
  <div>
    {#if page.status === 404}
      <Typography variant="title">
        {#snippet render(props)}
          <h1 {...props}>404</h1>
        {/snippet}
      </Typography>
      <Typography variant="description">The page you're looking for doesn't exist.</Typography>
      <a href="/">Go back home</a>
    {:else}
      <h1>{page.status}: {page.error?.message}</h1>
    {/if}
  </div>
</main>

<style>
  .root {
    display: grid;
    place-items: center;
    min-height: 100dvh;
    padding: var(--spacing-lg);
  }
</style>
