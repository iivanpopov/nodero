<script lang="ts">
  import { createField } from "@iivanpopov/arcana"
  import { Button, Dialog, Field, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import { postApiV1WorkspacesWorkspaceIdDeviceGroupsMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  import { deviceGroupNameSchema } from "../lib/device-group-schema.ts"

  interface Props {
    workspaceId: number
    onCreated: (groupId: string) => Promise<void> | void
  }

  let { workspaceId, onCreated }: Props = $props()

  const titleId = $props.id()

  let dialog = $state<HTMLDialogElement>()
  const nameField = createField({ schema: deviceGroupNameSchema })
  const createGroupMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdDeviceGroupsMutationOptions(),
  )

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (createGroupMutation.isPending) return
    const result = await nameField.validate({ focus: true })
    if (!result.valid) return

    const created = await toResult(
      createGroupMutation.mutateAsync({
        path: { workspace_id: workspaceId },
        body: { name: result.value },
      }),
    )
    if (!created.ok) {
      nameField.setError(formatApiError(created.error, "Failed to create device group."), {
        focus: true,
      })
      return
    }

    dialog?.close()
    await onCreated(String(created.data.id))
  }

  export const open = () => {
    nameField.reset("")
    dialog?.showModal()
    if (window.matchMedia("(pointer: fine)").matches) {
      nameField.focus()
    }
  }
</script>

<Dialog.Root>
  <Dialog.Popup aria-labelledby={titleId} closedby={createGroupMutation.isPending ? "none" : "any"}>
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={dialog}>
        <Dialog.Title id={titleId}>Create device group</Dialog.Title>

        <form class="form" onsubmit={handleSubmit} novalidate>
          <Field.Root invalid={nameField.isInvalid}>
            <Field.Label>Name</Field.Label>
            <Field.Control name="name" placeholder="Home lab" maxlength={128}>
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
                  aria-disabled={createGroupMutation.isPending ? "true" : undefined}
                >
                  Cancel
                </Button>
              {/snippet}
            </Dialog.Close>
            <Button
              type="submit"
              variant="primary"
              class="action"
              aria-disabled={createGroupMutation.isPending ? "true" : undefined}
              aria-busy={createGroupMutation.isPending ? "true" : undefined}
            >
              {#if createGroupMutation.isPending}
                <Spinner size="sm" />
              {/if}
              Create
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
