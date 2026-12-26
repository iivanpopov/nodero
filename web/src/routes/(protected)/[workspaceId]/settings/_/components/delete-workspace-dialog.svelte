<script lang="ts">
  import { AlertDialog, Button, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import type { WorkspaceDTO } from "#api"
  import { deleteApiV1WorkspacesIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  interface Props {
    workspace: WorkspaceDTO
    onDeleted: () => Promise<void> | void
  }

  let { workspace, onDeleted }: Props = $props()

  let deleteError = $state("")
  const deleteWorkspaceMutation = createMutation(() => deleteApiV1WorkspacesIdMutationOptions())

  const handleConfirm = async (event: MouseEvent & { currentTarget: HTMLButtonElement }) => {
    // WHY: event.currentTarget is reset to null after awaiting the mutation.
    const dialog = event.currentTarget.closest("dialog")
    deleteError = ""

    const deleted = await toResult(
      deleteWorkspaceMutation.mutateAsync({ path: { id: workspace.id } }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to delete workspace.")
      return
    }

    dialog?.close()
    await onDeleted()
  }

  const titleId = $props.id()
  const descriptionId = `${titleId}-description`
</script>

<div class="root">
  <AlertDialog.Root id={`delete-workspace-${workspace.id}`}>
    <AlertDialog.Trigger class="action" onclick={() => (deleteError = "")}>
      {#snippet render(triggerProps)}
        <Button {...triggerProps} variant="danger">Delete workspace</Button>
      {/snippet}
    </AlertDialog.Trigger>

    <AlertDialog.Popup aria-labelledby={titleId} aria-describedby={descriptionId}>
      <AlertDialog.Title id={titleId}>Delete workspace?</AlertDialog.Title>
      <AlertDialog.Description id={descriptionId}>
        <strong>{workspace.name}</strong> and all associated data will be permanently removed.
      </AlertDialog.Description>

      {#if deleteError}
        <p class="notice" data-tone="error" role="status">{deleteError}</p>
      {/if}

      <div class="footer">
        <AlertDialog.Close>
          {#snippet render(closeProps)}
            <Button {...closeProps} variant="ghost" class="action" autofocus>Cancel</Button>
          {/snippet}
        </AlertDialog.Close>
        <Button
          variant="danger"
          class="action"
          disabled={deleteWorkspaceMutation.isPending}
          aria-busy={deleteWorkspaceMutation.isPending ? "true" : undefined}
          onclick={handleConfirm}
        >
          {#if deleteWorkspaceMutation.isPending}
            <Spinner size="sm" />
          {/if}
          Delete
        </Button>
      </div>
    </AlertDialog.Popup>
  </AlertDialog.Root>
</div>

<style>
  .root {
    :global(.action) {
      width: auto;
    }
  }

  .notice {
    font-size: var(--typography-sm);
    text-align: end;

    &[data-tone="error"] {
      color: var(--danger);
    }
  }

  .footer {
    display: flex;
    gap: var(--spacing-sm);
    justify-content: flex-end;
  }
</style>
