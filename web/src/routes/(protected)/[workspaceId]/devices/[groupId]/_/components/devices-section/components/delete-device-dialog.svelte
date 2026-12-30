<script lang="ts">
  import { AlertDialog, Button, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import type { DeviceDTO } from "#api"
  import { deleteApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  import { formatShortUuid } from "../lib/format-device.ts"

  interface Props {
    workspaceId: number
    device: DeviceDTO
    onDeleted: (workspaceId: number, groupId: number, deletedId: number) => Promise<void> | void
  }

  let { workspaceId, device, onDeleted }: Props = $props()

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`

  let deleteError = $state("")
  const deleteDeviceMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdDevicesIdMutationOptions(),
  )

  const displayName = $derived(device.note || formatShortUuid(device.device_id))

  const handleConfirm = async (event: MouseEvent & { currentTarget: HTMLButtonElement }) => {
    if (deleteDeviceMutation.isPending) return
    const dialog = event.currentTarget.closest("dialog")
    deleteError = ""

    const targetWorkspaceId = workspaceId
    const targetGroupId = device.device_group_id
    const targetId = device.id
    const deleted = await toResult(
      deleteDeviceMutation.mutateAsync({
        path: {
          workspace_id: targetWorkspaceId,
          group_id: targetGroupId,
          id: targetId,
        },
      }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to delete device.")
      return
    }

    dialog?.close()
    await onDeleted(targetWorkspaceId, targetGroupId, targetId)
  }
</script>

<div class="root">
  <AlertDialog.Root id={`delete-device-${device.id}`}>
    <AlertDialog.Trigger class="action" onclick={() => (deleteError = "")}>
      {#snippet render(triggerProps)}
        <Button {...triggerProps} variant="danger" size="sm">Delete device</Button>
      {/snippet}
    </AlertDialog.Trigger>

    <AlertDialog.Popup
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
      closedby={deleteDeviceMutation.isPending ? "none" : "closerequest"}
    >
      <AlertDialog.Title id={titleId}>Delete device?</AlertDialog.Title>
      <AlertDialog.Description id={descriptionId}>
        <strong>{displayName}</strong> will be removed from this group. If the device reports online
        again, it will be added back as a new record.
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
              aria-disabled={deleteDeviceMutation.isPending ? "true" : undefined}
            >
              Cancel
            </Button>
          {/snippet}
        </AlertDialog.Close>
        <Button
          variant="danger"
          class="action"
          aria-disabled={deleteDeviceMutation.isPending ? "true" : undefined}
          aria-busy={deleteDeviceMutation.isPending ? "true" : undefined}
          onclick={handleConfirm}
        >
          {#if deleteDeviceMutation.isPending}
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
