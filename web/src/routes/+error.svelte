<script>
  import { page } from "$app/state"
  import { Typography } from "@nodero/ui"
</script>

<div>
  {#if page.status === 404}
    <Typography variant="title">404</Typography>
    <Typography muted variant="body">The page you're looking for doesn't exist.</Typography>
    <a href="/">Go back home</a>
  {:else}
    <h1>{page.status}: {page.error?.message}</h1>
  {/if}
</div>

<style>
  div {
    top: 50%;
    left: 50%;
    position: absolute;
    transform: translate(-50%, -50%);
  }
</style>
