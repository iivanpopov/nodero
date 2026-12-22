<script lang="ts">
  import { Button, Typography } from "@nodero/ui"

  import IconGoogle from "~icons/logos/google-icon"

  import { GOOGLE_OAUTH_URL } from "./_constants/index.ts"
</script>

<div class="root">
  <div>
    <Typography variant="title">Welcome back</Typography>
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
  <img src="/favicon.svg" alt="Nodero logo" height="500" />
</div>

<style>
  .root {
    display: grid;
    height: 100%;
    grid-template-columns: 3fr 5fr;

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
