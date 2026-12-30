<script lang="ts">
  import { createField } from "@iivanpopov/arcana"
  import { Button, CopyButton, Dialog, Field, InputGroup, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import { postApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import { apiKeyNoteSchema } from "#routes/(protected)/[workspaceId]/devices/_/lib/device-group-schema.ts"

  interface Props {
    workspaceId: number
    groupId: number
    onCreated: (workspaceId: number, groupId: number) => Promise<void> | void
  }

  let { workspaceId, groupId, onCreated }: Props = $props()

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`

  let dialog = $state<HTMLDialogElement>()
  let createdKey = $state<string | null>(null)
  const noteField = createField({ schema: apiKeyNoteSchema })
  const createApiKeyMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdDeviceGroupsGroupIdApiKeysMutationOptions(),
  )

  const handleClose = () => {
    createdKey = null
    noteField.reset("")
  }

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (createApiKeyMutation.isPending) return
    const result = await noteField.validate({ focus: true })
    if (!result.valid) return

    const targetWorkspaceId = workspaceId
    const targetGroupId = groupId
    const created = await toResult(
      createApiKeyMutation.mutateAsync({
        path: { workspace_id: targetWorkspaceId, group_id: targetGroupId },
        body: result.value ? { note: result.value } : {},
      }),
    )
    if (!created.ok) {
      noteField.setError(formatApiError(created.error, "Failed to create API key."), {
        focus: true,
      })
      return
    }

    noteField.el?.blur()
    createdKey = created.data.api_key
    if (dialog && !dialog.open) {
      dialog.showModal()
    }
    await onCreated(targetWorkspaceId, targetGroupId)
  }

  const focusOnMount = (element: HTMLElement) => {
    element.focus()
  }

  export const open = () => {
    createdKey = null
    noteField.reset("")
    dialog?.showModal()
    if (window.matchMedia("(pointer: fine)").matches) {
      noteField.focus()
    }
  }
</script>

<Dialog.Root>
  <Dialog.Popup
    aria-labelledby={titleId}
    aria-describedby={createdKey ? descriptionId : undefined}
    closedby={createApiKeyMutation.isPending ? "none" : createdKey ? "closerequest" : "any"}
  >
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={dialog} onclose={handleClose}>
        {#if createdKey}
          <Dialog.Title id={titleId}>API key created</Dialog.Title>
          <Dialog.Description id={descriptionId}>
            Copy this key now — it won't be shown again.
          </Dialog.Description>

          <div class="body">
            <InputGroup.Root aria-label="API key">
              <InputGroup.Text>
                {#snippet render(props)}
                  <code {...props}>{createdKey}</code>
                {/snippet}
              </InputGroup.Text>
              <InputGroup.Addon align="end">
                <CopyButton value={createdKey} variant="ghost" size="sm" label="Copy API key" />
              </InputGroup.Addon>
            </InputGroup.Root>

            <div class="footer">
              <Dialog.Close>
                {#snippet render(closeProps)}
                  <Button {...closeProps} variant="primary" class="action" {@attach focusOnMount}>
                    Done
                  </Button>
                {/snippet}
              </Dialog.Close>
            </div>
          </div>
        {:else}
          <Dialog.Title id={titleId}>Create API key</Dialog.Title>

          <form class="form" onsubmit={handleSubmit} novalidate>
            <Field.Root invalid={noteField.isInvalid}>
              <Field.Label>Note (optional)</Field.Label>
              <Field.Control name="note" placeholder="Main router master agent" maxlength={255}>
                {#snippet render(inputProps)}
                  <input {...inputProps} bind:value={noteField.value} {@attach noteField.attach} />
                {/snippet}
              </Field.Control>
              <Field.Error errors={noteField.errors} />
            </Field.Root>

            <div class="footer">
              <Dialog.Close>
                {#snippet render(closeProps)}
                  <Button
                    {...closeProps}
                    variant="ghost"
                    class="action"
                    aria-disabled={createApiKeyMutation.isPending ? "true" : undefined}
                  >
                    Cancel
                  </Button>
                {/snippet}
              </Dialog.Close>
              <Button
                type="submit"
                variant="primary"
                class="action"
                aria-disabled={createApiKeyMutation.isPending ? "true" : undefined}
                aria-busy={createApiKeyMutation.isPending ? "true" : undefined}
              >
                {#if createApiKeyMutation.isPending}
                  <Spinner size="sm" />
                {/if}
                Create
              </Button>
            </div>
          </form>
        {/if}
      </dialog>
    {/snippet}
  </Dialog.Popup>
</Dialog.Root>

<style>
  .form,
  .body {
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
