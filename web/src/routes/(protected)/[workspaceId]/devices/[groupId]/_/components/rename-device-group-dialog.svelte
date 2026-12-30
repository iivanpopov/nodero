<script lang="ts">
  import { createField } from "@iivanpopov/arcana"
  import { Button, Dialog, Field, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import type { DeviceGroupDTO } from "#api"
  import { patchApiV1WorkspacesWorkspaceIdDeviceGroupsIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import { deviceGroupNameSchema } from "#routes/(protected)/[workspaceId]/devices/_/lib/device-group-schema.ts"

  interface Props {
    group: DeviceGroupDTO
    onRenamed: (workspaceId: number) => Promise<void> | void
  }

  let { group, onRenamed }: Props = $props()

  const titleId = $props.id()

  let dialog = $state<HTMLDialogElement>()
  const nameField = createField({ schema: deviceGroupNameSchema })
  const updateGroupMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdDeviceGroupsIdMutationOptions(),
  )

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (updateGroupMutation.isPending || !nameField.isDirty) return
    const result = await nameField.validate({ focus: true })
    if (!result.valid) return

    const targetWorkspaceId = group.workspace_id
    const updated = await toResult(
      updateGroupMutation.mutateAsync({
        path: { workspace_id: targetWorkspaceId, id: group.id },
        body: { name: result.value },
      }),
    )
    if (!updated.ok) {
      nameField.setError(formatApiError(updated.error, "Failed to rename device group."), {
        focus: true,
      })
      return
    }

    dialog?.close()
    await onRenamed(targetWorkspaceId)
  }

  export const open = () => {
    nameField.reset(group.name)
    dialog?.showModal()
    if (window.matchMedia("(pointer: fine)").matches) {
      nameField.focus()
    }
  }
</script>

<Dialog.Root>
  <Dialog.Popup aria-labelledby={titleId} closedby={updateGroupMutation.isPending ? "none" : "any"}>
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={dialog}>
        <Dialog.Title id={titleId}>Rename device group</Dialog.Title>

        <form class="form" onsubmit={handleSubmit} novalidate>
          <Field.Root invalid={nameField.isInvalid}>
            <Field.Label>Name</Field.Label>
            <Field.Control name="name" maxlength={128}>
              {#snippet render(inputProps)}
                <input {...inputProps} bind:value={nameField.value} {@attach nameField.attach} />
              {/snippet}
            </Field.Control>
            <Field.Error errors={nameField.errors} />
          </Field.Root>

          <div class="footer">
            <Dialog.Close>
              {#snippet render(closeProps)}
                <Button
                  {...closeProps}
                  variant="ghost"
                  class="action"
                  aria-disabled={updateGroupMutation.isPending ? "true" : undefined}
                >
                  Cancel
                </Button>
              {/snippet}
            </Dialog.Close>
            <Button
              type="submit"
              variant="primary"
              class="action"
              aria-disabled={
                !nameField.isDirty || updateGroupMutation.isPending ? "true" : undefined
              }
              aria-busy={updateGroupMutation.isPending ? "true" : undefined}
            >
              {#if updateGroupMutation.isPending}
                <Spinner size="sm" />
              {/if}
              Save
            </Button>
          </div>
        </form>
      </dialog>
    {/snippet}
  </Dialog.Popup>
</Dialog.Root>

<style>
  .form {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-lg);
    width: 100%;
    text-align: start;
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
