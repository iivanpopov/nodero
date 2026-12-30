<script lang="ts">
  import { goto } from "$app/navigation"
  import { resolve } from "$app/paths"
  import { Typography } from "@nodero/ui"

  import { getApiV1WorkspacesQueryKey } from "#api"
  import { queryClient } from "#common/lib/query-client.ts"
  import { getWorkspaceContext } from "#routes/(protected)/_/lib/workspace-context.svelte.ts"

  import type { PageProps } from "./$types"
  import DeleteWorkspaceDialog from "./_/components/delete-workspace-dialog.svelte"
  import RenameWorkspaceForm from "./_/components/rename-workspace-form.svelte"

  let { data }: PageProps = $props()

  const workspaceCtx = getWorkspaceContext()

  let activeWorkspace = $derived(workspaceCtx.activeWorkspace ?? data.activeWorkspace)

  const handleRenamed = () =>
    queryClient.invalidateQueries({ queryKey: getApiV1WorkspacesQueryKey() })

  const handleDeleted = async () => {
    const fallback = workspaceCtx.workspaces.find(
      (workspace) => workspace.id !== activeWorkspace.id,
    )
    await queryClient.invalidateQueries({ queryKey: getApiV1WorkspacesQueryKey() })
    await goto(
      fallback
        ? resolve("/(protected)/[workspaceId]", { workspaceId: String(fallback.id) })
        : resolve("/(protected)"),
    )
  }
</script>

<svelte:head>
  <title>Workspace settings | Nodero</title>
</svelte:head>

<div class="root">
  <header class="header">
    <Typography variant="heading">
      {#snippet render(props)}
        <h1 {...props}>Workspace</h1>
      {/snippet}
    </Typography>
    <p class="subtitle">Manage workspace identity and lifecycle settings.</p>
  </header>

  <section class="section">
    <Typography variant="body">
      {#snippet render(props)}
        <h2 {...props}>Workspace details</h2>
      {/snippet}
    </Typography>

    {#key activeWorkspace.id}
      <RenameWorkspaceForm workspace={activeWorkspace} onRenamed={handleRenamed} />
    {/key}
  </section>

  <section class="section" data-divider>
    <Typography variant="body">
      {#snippet render(props)}
        <h2 {...props}>Danger zone</h2>
      {/snippet}
    </Typography>

    <div class="item">
      <div class="heading">
        <span class="label">Delete workspace</span>
        <p class="description">
          Permanently remove this workspace along with its device groups, devices, and API keys.
        </p>
      </div>

      <DeleteWorkspaceDialog workspace={activeWorkspace} onDeleted={handleDeleted} />
    </div>
  </section>
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xl);
  }

  .header {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .subtitle {
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);

    &[data-divider] {
      padding-block-start: var(--spacing-xl);
      border-block-start: 1px solid var(--border);
    }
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
    font-size: var(--typography-sm);
    font-weight: 500;
    line-height: 1.4;
    color: var(--label-foreground);
  }

  .description {
    max-width: 60ch;
    font-size: var(--typography-sm);
    font-weight: 400;
    line-height: 1.5;
    color: var(--muted-foreground);
    text-wrap: pretty;
  }

  @media (width < 40rem) {
    .item {
      flex-direction: column;
      gap: var(--spacing-sm);
      align-items: flex-start;
    }
  }
</style>
