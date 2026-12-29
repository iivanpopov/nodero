<script lang="ts">
  import { AlertDialog, Button, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import type { DeviceGroupDTO } from "#api"
  import { deleteApiV1WorkspacesWorkspaceIdDeviceGroupsIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  interface Props {
    group: DeviceGroupDTO
    onDeleted: (workspaceId: number, groupId: number) => Promise<void> | void
  }

  let { group, onDeleted }: Props = $props()

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`

  let dialog = $state<HTMLDialogElement>()
  let deleteError = $state("")
  const deleteGroupMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdDeviceGroupsIdMutationOptions(),
  )

  const handleConfirm = async () => {
    if (deleteGroupMutation.isPending) return
    deleteError = ""
    const targetWorkspaceId = group.workspace_id
    const targetGroupId = group.id
    const deleted = await toResult(
      deleteGroupMutation.mutateAsync({
        path: { workspace_id: targetWorkspaceId, id: targetGroupId },
      }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to delete device group.")
      return
    }

    dialog?.close()
    await onDeleted(targetWorkspaceId, targetGroupId)
  }

  export const open = () => {
    deleteError = ""
    dialog?.showModal()
  }
</script>

<AlertDialog.Root id={`delete-device-group-${group.id}`}>
  <AlertDialog.Popup
    aria-labelledby={titleId}
    aria-describedby={descriptionId}
    closedby={deleteGroupMutation.isPending ? "none" : "closerequest"}
  >
    {#snippet render(popupProps)}
      <dialog {...popupProps} bind:this={dialog}>
        <AlertDialog.Title id={titleId}>Delete device group?</AlertDialog.Title>
        <AlertDialog.Description id={descriptionId}>
          <strong class="name">{group.name}</strong> along with all its devices and API keys will be
          permanently removed.
        </AlertDialog.Description>

        {#if deleteError}
          <p class="notice" data-tone="error" role="status">{deleteError}</p>
        {/if}

        <div class="footer">
          <AlertDialog.Close>
            {#snippet render(closeProps)}
              <Button
                {...closeProps}
                variant="ghost"
                class="action"
                autofocus
                aria-disabled={deleteGroupMutation.isPending ? "true" : undefined}
              >
                Cancel
              </Button>
            {/snippet}
          </AlertDialog.Close>
          <Button
            variant="danger"
            class="action"
            aria-disabled={deleteGroupMutation.isPending ? "true" : undefined}
            aria-busy={deleteGroupMutation.isPending ? "true" : undefined}
            onclick={handleConfirm}
          >
            {#if deleteGroupMutation.isPending}
              <Spinner size="sm" />
            {/if}
            Delete
          </Button>
        </div>
      </dialog>
    {/snippet}
  </AlertDialog.Popup>
</AlertDialog.Root>

<style>
  .name {
    overflow-wrap: anywhere;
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

    :global(.action) {
      width: auto;
    }
  }
</style>
