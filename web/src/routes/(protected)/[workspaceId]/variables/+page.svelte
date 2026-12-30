<script lang="ts">
  import { page } from "$app/state"
  import { Button, Spinner, Typography } from "@nodero/ui"
  import { createQuery } from "@tanstack/svelte-query"

  import IconPlus from "~icons/hugeicons/plus-sign"

  import {
    getApiV1WorkspacesWorkspaceIdVariablesQueryKey,
    getApiV1WorkspacesWorkspaceIdVariablesQueryOptions,
  } from "#api"
  import { queryClient } from "#common/lib/query-client.ts"

  import { VariablesSection } from "./_/components/variables-section/index.ts"

  const workspaceId = $derived(Number(page.params.workspaceId))

  let variablesSection = $state<{
    openCreate: () => void
  } | null>(null)

  const variablesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdVariablesQueryOptions({ path: { workspace_id: workspaceId } }),
  )

  const builtins = $derived(variablesQuery.data?.builtins ?? [])
  const variables = $derived(variablesQuery.data?.variables ?? [])

  const refreshVariables = () =>
    queryClient.invalidateQueries({
      queryKey: getApiV1WorkspacesWorkspaceIdVariablesQueryKey({
        path: { workspace_id: workspaceId },
      }),
    })
</script>

<svelte:head>
  <title>Variables | Nodero</title>
</svelte:head>

<div class="root">
  <header class="header">
    <div class="title">
      <Typography variant="heading">
        {#snippet render(props)}
          <h1 {...props}>Variables</h1>
        {/snippet}
      </Typography>
      <p class="subtitle">Reusable path variables expanded when compiling rules.</p>
    </div>

    {#if !variablesQuery.isPending && !variablesQuery.isError}
      <div class="actions">
        <Button variant="primary" size="sm" onclick={() => variablesSection?.openCreate()}>
          <IconPlus aria-hidden="true" />
          Create variable
        </Button>
      </div>
    {/if}
  </header>

  {#if variablesQuery.isPending}
    <div class="status" role="status">
      <Spinner size="sm" />
      Loading…
    </div>
  {:else if variablesQuery.isError}
    <p class="error" role="alert">
      Failed to load variables. Check that the API server is running and up to date.
    </p>
  {:else}
    <VariablesSection
      bind:this={variablesSection}
      {workspaceId}
      {builtins}
      {variables}
      onSaved={refreshVariables}
    />
  {/if}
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

  .status {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    padding: var(--spacing-lg) 0;
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .error {
    padding: var(--spacing-lg) 0;
    font-size: var(--typography-sm);
    color: var(--danger);
  }
</style>
