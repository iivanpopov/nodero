<script lang="ts">
  import { Button, Typography } from "@nodero/ui"

  import IconGoogle from "~icons/logos/google-icon"

  const GOOGLE_OAUTH_URL = `${import.meta.env.VITE_BACKEND_URL}/api/v1/auth/google`
</script>

<svelte:head>
  <title>Sign in | Nodero</title>
</svelte:head>

<main class="root">
  <div class="content">
    <Typography variant="title">
      {#snippet render(props)}
        <h1 {...props}>Welcome back</h1>
      {/snippet}
    </Typography>
    <Typography muted variant="body" class="subtitle">Sign in to your account</Typography>
    <Button size="lg">
      {#snippet render(props)}
        <a href={GOOGLE_OAUTH_URL} {...props}>
          <IconGoogle />
          Continue with Google
        </a>
      {/snippet}
    </Button>
  </div>
  <img src="/favicon.svg" alt="Nodero logo" width="517" height="500" class="logo" />
</main>

<style>
  .root {
    display: grid;
    grid-template-columns: 3fr 5fr;
    gap: var(--spacing-xl);
    min-height: 100dvh;
    padding: var(--spacing-xl) var(--spacing-lg);

    :global(.subtitle) {
      margin-top: var(--spacing-sm);
      margin-bottom: var(--spacing-xl);
    }
  }

  .content,
  .logo {
    place-self: center;
  }

  .logo {
    max-width: 100%;
    height: auto;
  }

  @media (width < 48rem) {
    .root {
      grid-template-columns: 1fr;
      place-content: center;
      text-align: center;
    }

    .logo {
      order: -1;
      width: 56px;
    }

    .content {
      display: flex;
      flex-direction: column;
      align-items: center;
      width: 100%;
      max-width: 22rem;
    }
  }
</style>
