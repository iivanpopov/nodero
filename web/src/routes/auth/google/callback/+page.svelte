<script lang="ts">
  import { createGetApiV1AuthGoogleCallback } from '#api'

  const url = new URL(window.location.href)
  const query = Object.fromEntries(url.searchParams.entries())

  const authQuery = createGetApiV1AuthGoogleCallback(
    () => ({ query }),
    () => ({ query: { retry: false, staleTime: Infinity, refetchOnWindowFocus: false } }),
  )
</script>

{#if authQuery.isLoading}
  Loading
{:else if authQuery.isSuccess}
  Success
{:else}
  Error
{/if}
