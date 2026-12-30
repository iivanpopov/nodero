<script lang="ts">
  import { Button, Dialog, Field, IconButton, Spinner, Tooltip } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"
  import { tick } from "svelte"
  import { MediaQuery } from "svelte/reactivity"

  import IconCancel from "~icons/hugeicons/cancel-01"

  import type { VariableDTO } from "#api"
  import {
    patchApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions,
    postApiV1WorkspacesWorkspaceIdVariablesMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  interface Props {
    workspaceId: number
    onSaved: () => Promise<void> | void
  }

  let { workspaceId, onSaved }: Props = $props()

  const finePointer = new MediaQuery("(pointer: fine)")

  let dialog = $state<HTMLDialogElement | null>(null)
  let editingVariable = $state<VariableDTO | null>(null)
  let name = $state("")
  let valuesText = $state("")
  let formError = $state("")

  const createVariableMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdVariablesMutationOptions(),
  )
  const updateVariableMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions(),
  )

  const isSubmitting = $derived(
    createVariableMutation.isPending || updateVariableMutation.isPending,
  )

  const parseValues = (raw: string) =>
    raw
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => line.length > 0)

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (isSubmitting) return
    formError = ""

    const values = parseValues(valuesText)
    if (values.length === 0) {
      formError = "Enter at least one value (one per line)."
      return
    }

    const savedVariable = editingVariable
      ? await toResult(
          updateVariableMutation.mutateAsync({
            path: { workspace_id: workspaceId, id: editingVariable.id },
            body: { values },
          }),
        )
      : await toResult(
          createVariableMutation.mutateAsync({
            path: { workspace_id: workspaceId },
            body: { name: name.trim(), values },
          }),
        )

    if (!savedVariable.ok) {
      formError = formatApiError(savedVariable.error, "Failed to save variable.")
      return
    }

    dialog?.close()
    await onSaved()
  }

  export const open = async (variable: VariableDTO | null) => {
    editingVariable = variable
    name = variable?.name ?? ""
    valuesText = variable?.values?.join("\n") ?? ""
    formError = ""
    await tick()
    dialog?.showModal()
  }
</script>

<Dialog.Root>
  <Dialog.Popup aria-label={editingVariable ? "Edit variable" : "Create variable"}>
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} class={[dialogProps.class, "dialog"]} bind:this={dialog}>
        <form class="form" onsubmit={handleSubmit}>
          <div class="header">
            <Dialog.Title>{editingVariable ? "Edit variable" : "Create variable"}</Dialog.Title>
            <Tooltip.Trigger content="Close">
              {#snippet render(tooltipProps)}
                <IconButton
                  {...tooltipProps}
                  type="button"
                  variant="ghost"
                  size="sm"
                  aria-label="Close"
                  onclick={() => dialog?.close()}
                >
                  <IconCancel aria-hidden="true" />
                </IconButton>
              {/snippet}
            </Tooltip.Trigger>
          </div>

          {#key editingVariable}
            <div class="body">
              <Field.Root>
                <Field.Label>Name</Field.Label>
                <Field.Control
                  bind:value={name}
                  placeholder="browser_dirs"
                  disabled={editingVariable !== null}
                  maxlength={64}
                  required
                  autofocus={finePointer.current && editingVariable === null}
                />
                <Field.Description>
                  Lowercase letters, digits, underscores. Used as {`{{name}}`}.
                </Field.Description>
              </Field.Root>

              <Field.Root>
                <Field.Label>Values (one per line)</Field.Label>
                <Field.Control
                  autofocus={finePointer.current && editingVariable !== null}
                  placeholder={
                    "Google\\Chrome\\Application\\chrome.exe\nBraveSoftware\\Brave-Browser\\Application\\brave.exe"
                  }
                >
                  {#snippet render({ type: _type, ...controlProps })}
                    <textarea
                      {...controlProps}
                      class={[controlProps.class, "textarea"]}
                      rows={4}
                      bind:value={valuesText}
                    ></textarea>
                  {/snippet}
                </Field.Control>
              </Field.Root>

              {#if formError}
                <p class="error" role="alert">{formError}</p>
              {/if}
            </div>
          {/key}

          <div class="footer">
            <Button variant="ghost" onclick={() => dialog?.close()}>Cancel</Button>
            <Button
              variant="primary"
              type="submit"
              aria-disabled={isSubmitting ? "true" : undefined}
              aria-busy={isSubmitting ? "true" : undefined}
            >
              {#if isSubmitting}
                <Spinner size="sm" />
              {/if}
              {editingVariable ? "Save" : "Create"}
            </Button>
          </div>
        </form>
      </dialog>
    {/snippet}
  </Dialog.Popup>
</Dialog.Root>

<style>
  .dialog {
    gap: 0;
    padding: 0;
  }

  .form {
    display: flex;
    flex-direction: column;
  }

  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-end: 1px solid var(--border);
  }

  .body {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
    padding: var(--spacing-lg);
  }

  .textarea {
    padding-block: var(--spacing-sm);
    font-family: var(--font-mono);
    resize: none;
  }

  .error {
    font-size: var(--typography-sm);
    color: var(--danger);
  }

  .footer {
    display: flex;
    gap: var(--spacing-sm);
    justify-content: flex-end;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-start: 1px solid var(--border);

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }
</style>
