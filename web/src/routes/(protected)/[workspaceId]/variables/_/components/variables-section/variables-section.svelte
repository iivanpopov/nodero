<script lang="ts">
  import { resolve } from "$app/paths"
  import {
    AlertDialog,
    Button,
    Code,
    Empty,
    IconButton,
    Spinner,
    Table,
    Tooltip,
    Typography,
  } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import IconArrowRight from "~icons/hugeicons/arrow-right-01"
  import IconDelete from "~icons/hugeicons/delete-02"
  import IconEdit from "~icons/hugeicons/edit-02"

  import type { BuiltinVariableDTO, VariableDTO } from "#api"
  import { deleteApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  import VariableDialog from "./components/variable-dialog.svelte"

  interface Props {
    workspaceId: number
    builtins: BuiltinVariableDTO[]
    variables: VariableDTO[]
    onSaved: () => Promise<void> | void
  }

  let { workspaceId, builtins, variables, onSaved }: Props = $props()

  let editor = $state<ReturnType<typeof VariableDialog> | null>(null)
  let deleteDialog = $state<HTMLDialogElement | null>(null)
  let deletingVariable = $state<VariableDTO | null>(null)
  let deleteError = $state("")

  const deleteVariableMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdVariablesIdMutationOptions(),
  )

  const openDelete = (variable: VariableDTO) => {
    deletingVariable = variable
    deleteError = ""
    deleteDialog?.showModal()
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

  export const openCreate = () => editor?.open(null)
</script>

<div class="root">
  <section class="section">
    <Typography variant="body">
      {#snippet render(props)}
        <h2 {...props}>Workspace variables</h2>
      {/snippet}
    </Typography>

    {#if variables.length === 0}
      <Empty.Root variant="dashed">
        <Empty.Description>
          No custom variables yet. Multiple values expand into separate rules.
        </Empty.Description>
      </Empty.Root>
    {:else}
      <Table.Root label="Workspace variables" class="user-vars">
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
              <Table.Row class="row">
                <Table.Cell class="cell-name">
                  <code class="name">{`{{${variable.name}}}`}</code>
                </Table.Cell>
                <Table.Cell class="cell-value">
                  <div class="values">
                    {#each variable.values as entry, index (index)}
                      <Code>{entry}</Code>
                    {/each}
                  </div>
                </Table.Cell>
                <Table.Cell class="cell-usage">
                  {#if variable.ref_count > 0}
                    <a
                      class="link"
                      href={
                        resolve("/(protected)/[workspaceId]/rules", {
                          workspaceId: String(workspaceId),
                        }) + `?var=${encodeURIComponent(variable.name)}`
                      }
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
                <Table.Cell align="end" class="cell-actions">
                  <div class="actions">
                    <Tooltip.Trigger content="Edit variable">
                      {#snippet render(tooltipProps)}
                        <IconButton
                          {...tooltipProps}
                          variant="ghost"
                          size="sm"
                          aria-label={`Edit ${variable.name}`}
                          onclick={() => editor?.open(variable)}
                        >
                          <IconEdit aria-hidden="true" />
                        </IconButton>
                      {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Trigger content="Delete variable">
                      {#snippet render(tooltipProps)}
                        <IconButton
                          {...tooltipProps}
                          variant="ghost"
                          size="sm"
                          aria-label={`Delete ${variable.name}`}
                          onclick={() => openDelete(variable)}
                        >
                          <IconDelete aria-hidden="true" />
                        </IconButton>
                      {/snippet}
                    </Tooltip.Trigger>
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
        <h2 {...props}>Built-in AppLocker variables</h2>
      {/snippet}
    </Typography>

    <Table.Root label="Built-in AppLocker variables" class="builtin-vars">
      <Table.Content>
        <Table.Header>
          <Table.Row>
            <Table.Head class="key">Variable</Table.Head>
            <Table.Head>Value</Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#each builtins as builtin (builtin.name)}
            <Table.Row class="row">
              <Table.Cell class="cell-name">
                <code class="name" data-kind="builtin">{`{{${builtin.name}}}`}</code>
              </Table.Cell>
              <Table.Cell class="cell-value">
                <div class="values">
                  <Code class="wrap">{builtin.value}</Code>
                </div>
              </Table.Cell>
            </Table.Row>
          {/each}
        </Table.Body>
      </Table.Content>
    </Table.Root>
  </section>
</div>

<VariableDialog bind:this={editor} {workspaceId} {onSaved} />

<AlertDialog.Root>
  <AlertDialog.Popup aria-label="Delete variable">
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} class={[dialogProps.class, "dialog"]} bind:this={deleteDialog}>
        <div class="body">
          <AlertDialog.Title>
            Delete {deletingVariable ? `{{${deletingVariable.name}}}` : "variable"}?
          </AlertDialog.Title>
          <AlertDialog.Description>
            Deletion is blocked while any active rule references this variable.
          </AlertDialog.Description>
          {#if deleteError}
            <p class="error" role="alert">{deleteError}</p>
          {/if}
        </div>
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
    border-radius: var(--radius-md);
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
    color: color-mix(in oklab, var(--brand) 72%, var(--muted-foreground));
    white-space: nowrap;

    &[data-kind="builtin"] {
      color: var(--label-foreground);
    }
  }

  .values {
    display: flex;
    flex-wrap: wrap;
    gap: var(--spacing-xs);
  }

  .actions {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    justify-content: flex-end;
  }

  .dialog {
    gap: 0;
    padding: 0;
  }

  .body {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
    padding: var(--spacing-lg);
  }

  .error {
    font-size: var(--control-font);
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

  @media (width < 40rem) {
    .root :global(.user-vars table),
    .root :global(.user-vars tbody),
    .root :global(.builtin-vars table),
    .root :global(.builtin-vars tbody) {
      display: block;
      inline-size: 100%;
    }

    .root :global(.user-vars thead),
    .root :global(.builtin-vars thead) {
      display: none;
    }

    .root :global(.user-vars .row) {
      display: grid;
      grid-template-areas:
        "name usage actions"
        "value value value";
      grid-template-columns: minmax(0, 1fr) auto auto;
      gap: 6px var(--spacing-sm);
      align-items: center;
      padding: 12px 14px;
      border-block-end: 1px solid var(--border);

      &:last-child {
        border-block-end: 0;
      }
    }

    .root :global(.builtin-vars .row) {
      display: flex;
      flex-direction: column;
      gap: 6px;
      padding: 12px 14px;
      border-block-end: 1px solid var(--border);

      &:last-child {
        border-block-end: 0;
      }
    }

    .root :global(.user-vars td),
    .root :global(.builtin-vars td) {
      display: flex;
      align-items: center;
      min-inline-size: 0;
      padding: 0;
      border: 0;
    }

    .root :global(.cell-name) {
      grid-area: name;
    }

    .root :global(.cell-usage) {
      grid-area: usage;
      justify-content: flex-end;
    }

    .root :global(.cell-actions) {
      grid-area: actions;
      justify-content: flex-end;
    }

    .root :global(.cell-value) {
      grid-area: value;
    }

    .root :global(.wrap) {
      max-inline-size: 100%;
      overflow-wrap: anywhere;
      white-space: normal;
    }
  }
</style>
