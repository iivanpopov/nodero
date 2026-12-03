<script lang="ts">
  import { Button, Typography } from '@nodero/ui'

  import { GOOGLE_OAUTH_URL } from '#lib'
</script>

<div class="root">
  <Typography variant="title">Log in to Nodero</Typography>
  <Button>
    {#snippet render(props)}
      <a href={GOOGLE_OAUTH_URL} {...props}>
        <span class="i-logos:google-icon"></span>
        Continue with Google
      </a>
    {/snippet}
  </Button>
</div>

<style>
  .root {
    position: absolute;
    inset: 0;
    display: flex;
    justify-content: center;
    align-items: center;
    gap: var(--spacing-2xl);
  }
</style>
