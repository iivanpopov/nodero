<script lang="ts">
  import * as a from "@iivanpopov/arcana"
  import { Button, Dialog, Field, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import { postApiV1WorkspacesMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  import { workspaceNameSchema } from "../lib/workspace-schema.ts"

  interface Props {
    onCreated: (workspaceId: string) => Promise<void> | void
  }

  let { onCreated }: Props = $props()

  let dialog = $state<HTMLDialogElement>()
  const nameField = new a.Field({ schema: workspaceNameSchema })
  const createWorkspace = createMutation(() => postApiV1WorkspacesMutationOptions())

  export const open = () => {
    nameField.reset("")
    dialog?.showModal()
    nameField.focus()
  }

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    const result = await nameField.validate({ focus: true })
    if (!result.valid) return

    const created = await toResult(createWorkspace.mutateAsync({ body: { name: result.value } }))
    if (!created.ok) {
      nameField.setError(formatApiError(created.error, "Failed to create workspace."), {
        focus: true,
      })
      return
    }

    dialog?.close()
    await onCreated(String(created.data.id))
  }

  const titleId = $props.id()
  const descriptionId = `${titleId}-description`
</script>

<Dialog.Root>
  <Dialog.Popup aria-labelledby={titleId} aria-describedby={descriptionId}>
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={dialog}>
        <Dialog.Title id={titleId}>Create workspace</Dialog.Title>
        <Dialog.Description id={descriptionId}>
          Group your devices and API keys inside a workspace.
        </Dialog.Description>

        <form class="form" onsubmit={handleSubmit} novalidate>
          <Field.Root invalid={nameField.isInvalid}>
            <Field.Label>Name</Field.Label>
            <Field.Control name="name" placeholder="My Team" maxlength={128}>
              {#snippet render(inputProps)}
                <input {...inputProps} bind:value={nameField.value} {@attach nameField.attach} />
              {/snippet}
            </Field.Control>
            <Field.Error errors={nameField.errors} />
          </Field.Root>

          <div class="footer">
            <Dialog.Close>
              {#snippet render(closeProps)}
                <Button {...closeProps} variant="ghost" class="action">Cancel</Button>
              {/snippet}
            </Dialog.Close>
            <Button
              type="submit"
              class="action"
              disabled={createWorkspace.isPending}
              aria-busy={createWorkspace.isPending ? "true" : undefined}
            >
              {#if createWorkspace.isPending}
                <Spinner size="sm" />
              {/if}
              Create workspace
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
