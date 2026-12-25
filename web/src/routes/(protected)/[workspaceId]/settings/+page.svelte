<script lang="ts">
  import { goto, invalidate } from "$app/navigation"
  import { resolve } from "$app/paths"
  import { Typography } from "@nodero/ui"

  import { WORKSPACES_DEPENDENCY } from "#routes/(protected)/_/constants/workspaces.ts"
  import { getWorkspaceContext } from "#routes/(protected)/_/lib/workspace-context.svelte.ts"

  import type { PageProps } from "./$types"
  import DeleteWorkspaceDialog from "./_/components/delete-workspace-dialog.svelte"
  import RenameWorkspaceForm from "./_/components/rename-workspace-form.svelte"

  let { data }: PageProps = $props()

  const workspaceCtx = getWorkspaceContext()

  let activeWorkspace = $derived(data.activeWorkspace)

  const handleDeleted = () => {
    const fallback = workspaceCtx.workspaces.find(
      (workspace) => workspace.id !== activeWorkspace.id,
    )
    return goto(
      fallback
        ? resolve("/(protected)/[workspaceId]", { workspaceId: String(fallback.id) })
        : resolve("/(protected)"),
      { invalidate: [WORKSPACES_DEPENDENCY] },
    )
  }
</script>

<svelte:head>
  <title>Workspace settings | Nodero</title>
</svelte:head>

<div class="root">
  <section class="section">
    <Typography variant="body">
      {#snippet render(props)}
        <h2 {...props}>Workspace</h2>
      {/snippet}
    </Typography>

    <RenameWorkspaceForm
      workspace={activeWorkspace}
      onRenamed={() => invalidate(WORKSPACES_DEPENDENCY)}
    />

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
      flex-direction: column;
      gap: var(--spacing-sm);
      align-items: flex-start;
    }
  }
</style>
