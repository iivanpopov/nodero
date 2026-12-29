<script lang="ts">
  import { AlertDialog, Button, IconButton, Spinner, Tooltip } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import IconDelete from "~icons/hugeicons/delete-02"

  import type { APIKeyDTO } from "#api"
  import { deleteApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysKeyIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  interface Props {
    workspaceId: number
    apiKey: APIKeyDTO
    onDeleted: (workspaceId: number, groupId: number) => Promise<void> | void
  }

  let { workspaceId, apiKey, onDeleted }: Props = $props()

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`

  let deleteError = $state("")
  const deleteApiKeyMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysKeyIdMutationOptions(),
  )

  const handleConfirm = async (event: MouseEvent & { currentTarget: HTMLButtonElement }) => {
    if (deleteApiKeyMutation.isPending) return
    const dialog = event.currentTarget.closest("dialog")
    deleteError = ""

    const targetWorkspaceId = workspaceId
    const targetGroupId = apiKey.device_group_id
    const deleted = await toResult(
      deleteApiKeyMutation.mutateAsync({
        path: {
          workspace_id: targetWorkspaceId,
          group_id: targetGroupId,
          key_id: apiKey.id,
        },
      }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to revoke API key.")
      return
    }

    dialog?.close()
    await onDeleted(targetWorkspaceId, targetGroupId)
  }
</script>

<div class="root">
  <AlertDialog.Root id={`delete-api-key-${apiKey.id}`}>
    <Tooltip.Trigger content="Revoke API key">
      {#snippet render(tooltipProps)}
        <AlertDialog.Trigger {...tooltipProps} class="action" onclick={() => (deleteError = "")}>
          {#snippet render(triggerProps)}
            <IconButton {...triggerProps} variant="ghost" size="sm" aria-label="Revoke API key">
              <IconDelete aria-hidden="true" />
            </IconButton>
          {/snippet}
        </AlertDialog.Trigger>
      {/snippet}
    </Tooltip.Trigger>

    <AlertDialog.Popup
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
      closedby={deleteApiKeyMutation.isPending ? "none" : "closerequest"}
    >
      <AlertDialog.Title id={titleId}>Revoke API key?</AlertDialog.Title>
      <AlertDialog.Description id={descriptionId}>
        Any master agent using <strong>{apiKey.key_prefix}…</strong> will immediately lose access.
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
              aria-disabled={deleteApiKeyMutation.isPending ? "true" : undefined}
            >
              Cancel
            </Button>
          {/snippet}
        </AlertDialog.Close>
        <Button
          variant="danger"
          class="action"
          aria-disabled={deleteApiKeyMutation.isPending ? "true" : undefined}
          aria-busy={deleteApiKeyMutation.isPending ? "true" : undefined}
          onclick={handleConfirm}
        >
          {#if deleteApiKeyMutation.isPending}
            <Spinner size="sm" />
          {/if}
          Revoke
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
