<script lang="ts">
  import {
    AlertDialog,
    Button,
    Dialog,
    Field,
    IconButton,
    Input,
    Spinner,
    Table,
    Typography,
  } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import IconArrowRight from "~icons/hugeicons/arrow-right-01"
  import IconDelete from "~icons/hugeicons/delete-02"
  import IconEdit from "~icons/hugeicons/edit-02"

  import type { BuiltinVariableDTO, VariableDTO } from "#api"
  import {
    deleteApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions,
    patchApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions,
    postApiV1WorkspacesWorkspaceIdVariablesMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  interface Props {
    workspaceId: number
    builtins: BuiltinVariableDTO[]
    variables: VariableDTO[]
    onSaved: () => Promise<void> | void
  }

  let { workspaceId, builtins, variables, onSaved }: Props = $props()

  let dialog = $state<HTMLDialogElement | null>(null)
  let deleteDialog = $state<HTMLDialogElement | null>(null)
  let editingVariable = $state<VariableDTO | null>(null)
  let deletingVariable = $state<VariableDTO | null>(null)
  let name = $state("")
  let valuesText = $state("")
  let formError = $state("")
  let deleteError = $state("")

  const createVariableMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdVariablesMutationOptions(),
  )
  const updateVariableMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions(),
  )
  const deleteVariableMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions(),
  )

  const isSubmitting = $derived(
    createVariableMutation.isPending || updateVariableMutation.isPending,
  )

  export const openCreate = () => {
    editingVariable = null
    name = ""
    valuesText = ""
    formError = ""
    dialog?.showModal()
  }

  const openEdit = (variable: VariableDTO) => {
    editingVariable = variable
    name = variable.name
    valuesText = (variable.values ?? []).join("\n")
    formError = ""
    dialog?.showModal()
  }

  const openDelete = (variable: VariableDTO) => {
    deletingVariable = variable
    deleteError = ""
    deleteDialog?.showModal()
  }

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (isSubmitting) return
    formError = ""

    const values = valuesText
      .split("\n")
      .map((line) => line.trim())
      .filter((line) => line.length > 0)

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

  const handleDelete = async () => {
    if (!deletingVariable || deleteVariableMutation.isPending) return
    deleteError = ""
    const deleted = await toResult(
      deleteVariableMutation.mutateAsync({
        path: { workspace_id: workspaceId, id: deletingVariable.id },
      }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to delete variable.")
      return
    }
    deleteDialog?.close()
    await onSaved()
  }
</script>

<div class="root">
  <section class="section">
    <Typography variant="body">
      {#snippet render(props)}
        <h3 {...props}>Workspace variables</h3>
      {/snippet}
    </Typography>

    {#if variables.length === 0}
      <p class="empty">No custom variables yet. Multiple values expand into separate rules.</p>
    {:else}
      <Table.Root label="Workspace variables">
        <Table.Content>
          <Table.Header>
            <Table.Row>
              <Table.Head class="key">Variable</Table.Head>
              <Table.Head>Value</Table.Head>
              <Table.Head class="usage">Usage</Table.Head>
              <Table.Head class="controls" align="end">Actions</Table.Head>
            </Table.Row>
          </Table.Header>
          <Table.Body>
            {#each variables as variable (variable.id)}
              <Table.Row>
                <Table.Cell>
                  <code class="name">{`{{${variable.name}}}`}</code>
                </Table.Cell>
                <Table.Cell>
                  <div class="values">
                    {#each variable.values as entry, index (index)}
                      <code class="value">{entry}</code>
                    {/each}
                  </div>
                </Table.Cell>
                <Table.Cell>
                  {#if variable.ref_count > 0}
                    <a
                      class="link"
                      href={`?tab=rules&var=${encodeURIComponent(variable.name)}`}
                      aria-label={`Show rules using ${variable.name}`}
                    >
                      {variable.ref_count}
                      {variable.ref_count === 1 ? "rule" : "rules"}
                      <IconArrowRight aria-hidden="true" />
                    </a>
                  {:else}
                    <span class="caption">Unused</span>
                  {/if}
                </Table.Cell>
                <Table.Cell align="end">
                  <div class="actions">
                    <IconButton
                      variant="ghost"
                      size="sm"
                      aria-label={`Edit ${variable.name}`}
                      onclick={() => openEdit(variable)}
                    >
                      <IconEdit aria-hidden="true" />
                    </IconButton>
                    <IconButton
                      variant="ghost"
                      size="sm"
                      aria-label={`Delete ${variable.name}`}
                      onclick={() => openDelete(variable)}
                    >
                      <IconDelete aria-hidden="true" />
                    </IconButton>
                  </div>
                </Table.Cell>
              </Table.Row>
            {/each}
          </Table.Body>
        </Table.Content>
      </Table.Root>
    {/if}
  </section>

  <section class="section">
    <Typography variant="body">
      {#snippet render(props)}
        <h3 {...props}>Built-in AppLocker variables</h3>
      {/snippet}
    </Typography>

    <Table.Root label="Built-in AppLocker variables">
      <Table.Content>
        <Table.Header>
          <Table.Row>
            <Table.Head class="key">Variable</Table.Head>
            <Table.Head>Value</Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#each builtins as builtin (builtin.name)}
            <Table.Row>
              <Table.Cell>
                <code class="name" data-kind="builtin">{`{{${builtin.name}}}`}</code>
              </Table.Cell>
              <Table.Cell>
                <div class="values">
                  <code class="value">{builtin.value}</code>
                </div>
              </Table.Cell>
            </Table.Row>
          {/each}
        </Table.Body>
      </Table.Content>
    </Table.Root>
  </section>
</div>

<Dialog.Root>
  <Dialog.Popup aria-label={editingVariable ? "Edit variable" : "Create variable"}>
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={dialog}>
        <form class="form" onsubmit={handleSubmit}>
          <Dialog.Title>{editingVariable ? "Edit variable" : "Create variable"}</Dialog.Title>

          <div class="body">
            <Field.Root>
              <Field.Label>Name</Field.Label>
              <Input
                bind:value={name}
                placeholder="browser_dirs"
                disabled={editingVariable !== null}
                maxlength={64}
                required
              />
              <Field.Description>
                Lowercase letters, digits, underscores. Used as {`{{name}}`}.
              </Field.Description>
            </Field.Root>

            <Field.Root>
              <Field.Label>Values (one per line)</Field.Label>
              <textarea
                class="textarea"
                rows={4}
                bind:value={valuesText}
                placeholder={
                  "Google\\Chrome\\Application\\chrome.exe\nBraveSoftware\\Brave-Browser\\Application\\brave.exe"
                }
              ></textarea>
            </Field.Root>

            {#if formError}
              <p class="error" role="alert">{formError}</p>
            {/if}
          </div>

          <div class="footer">
            <Button variant="ghost" onclick={() => dialog?.close()}>Cancel</Button>
            <Button
              variant="brand"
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

<AlertDialog.Root>
  <AlertDialog.Popup aria-label="Delete variable">
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={deleteDialog}>
        <AlertDialog.Title>
          Delete {deletingVariable ? `{{${deletingVariable.name}}}` : "variable"}?
        </AlertDialog.Title>
        <AlertDialog.Description>
          Deletion is blocked while any active rule references this variable.
        </AlertDialog.Description>
        {#if deleteError}
          <p class="error" role="alert">{deleteError}</p>
        {/if}
        <div class="footer">
          <Button variant="ghost" onclick={() => deleteDialog?.close()}>Cancel</Button>
          <Button
            variant="danger"
            onclick={handleDelete}
            aria-busy={deleteVariableMutation.isPending ? "true" : undefined}
          >
            {#if deleteVariableMutation.isPending}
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
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xl);
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
  }

  .empty {
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .root :global(.key) {
    inline-size: 16rem;
    white-space: nowrap;
  }

  .root :global(.usage),
  .root :global(.controls) {
    inline-size: 1%;
    white-space: nowrap;
  }

  .link {
    display: inline-flex;
    gap: var(--spacing-xs);
    align-items: center;
    font-size: var(--typography-sm);
    color: var(--foreground);
    white-space: nowrap;
    text-decoration: underline;
    text-decoration-color: var(--border-highlight);
    text-underline-offset: 3px;
    border-radius: var(--rounded-md);
    transition:
      color var(--transition-fast) ease,
      text-decoration-color var(--transition-fast) ease;

    &:hover {
      text-decoration-color: var(--foreground);
    }

    &:focus-visible {
      outline: 2px solid var(--foreground);
      outline-offset: 2px;
    }
  }

  .caption {
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    white-space: nowrap;
  }

  .name {
    font-family: var(--font-mono);
    font-size: var(--control-font);
    color: var(--syntax-user);
    white-space: nowrap;

    &[data-kind="builtin"] {
      color: var(--brand);
    }
  }

  .footer {
    display: flex;
    gap: var(--spacing-sm);
    justify-content: flex-end;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }

  .values {
    display: flex;
    flex-wrap: wrap;
    gap: var(--spacing-xs);
  }

  .value {
    padding: 2px 6px;
    font-family: var(--font-mono);
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    background-color: var(--background);
    border: 1px solid var(--border);
    border-radius: var(--rounded-md);
  }

  .actions {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    justify-content: flex-end;
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-lg);
  }

  .body {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
  }

  .textarea {
    inline-size: 100%;
    padding: var(--spacing-sm);
    font-family: var(--font-mono);
    font-size: var(--control-font);
    color: var(--foreground);
    resize: vertical;
    background-color: var(--background);
    border: 1px solid var(--border);
    border-radius: var(--rounded-md);

    &:focus-visible {
      outline: none;
      border-color: var(--foreground);
    }
  }

  .error {
    font-size: var(--control-font);
    color: var(--danger);
  }
</style>
