<script lang="ts">
  import { Button, Typography } from "@nodero/ui"

  import IconGoogle from "~icons/logos/google-icon"

  import { GOOGLE_OAUTH_URL } from "./_/lib/oauth.ts"
</script>

<svelte:head>
  <title>Sign in | Nodero</title>
</svelte:head>

<main class="root">
  <div>
    <Typography variant="title">
      {#snippet render(props)}
        <h1 {...props}>Welcome back</h1>
      {/snippet}
    </Typography>
    <Typography muted variant="body">Sign in to your account</Typography>
    <Button size="lg">
      {#snippet render(props)}
        <a href={GOOGLE_OAUTH_URL} {...props}>
          <IconGoogle />
          Continue with Google
        </a>
      {/snippet}
    </Button>
  </div>
  <img src="/favicon.svg" alt="Nodero logo" width="517" height="500" />
</main>

<style>
  .root {
    display: grid;
    grid-template-columns: 3fr 5fr;
    min-height: 100dvh;

    > div,
    img {
      place-self: center;
    }

    :global {
      [data-variant="body"] {
        margin-top: var(--spacing-sm);
        margin-bottom: var(--spacing-xl);
      }
    }
  }
</style>
