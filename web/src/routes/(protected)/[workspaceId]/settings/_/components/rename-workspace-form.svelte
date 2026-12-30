<script lang="ts">
  import { createField } from "@iivanpopov/arcana"
  import { Button, Field, Spinner } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"
  import { untrack } from "svelte"

  import type { WorkspaceDTO } from "#api"
  import { patchApiV1WorkspacesIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import { workspaceNameSchema } from "#routes/(protected)/_/lib/workspace-schema.ts"

  interface Props {
    workspace: WorkspaceDTO
    onRenamed: () => Promise<void> | void
  }

  let { workspace, onRenamed }: Props = $props()

  const descriptionId = $props.id()

  // WHY: Remounted via {#key activeWorkspace.id} so initialValue captures this workspace once.
  const nameField = createField({
    initialValue: untrack(() => workspace.name),
    schema: workspaceNameSchema,
  })
  const updateWorkspaceMutation = createMutation(() => patchApiV1WorkspacesIdMutationOptions())

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (updateWorkspaceMutation.isPending || !nameField.isDirty) return
    const result = await nameField.validate({ focus: true })
    if (!result.valid) return

    const updated = await toResult(
      updateWorkspaceMutation.mutateAsync({
        path: { id: workspace.id },
        body: { name: result.value },
      }),
    )
    if (!updated.ok) {
      nameField.setError(formatApiError(updated.error, "Failed to update workspace."), {
        focus: true,
      })
      return
    }

    nameField.reset(result.value)
    await onRenamed()
  }
</script>

<form class="card" onsubmit={handleSubmit} novalidate>
  <div class="body">
    <Field.Root invalid={nameField.isInvalid}>
      <div class="item">
        <div class="heading">
          <Field.Label>Name</Field.Label>
          <Field.Description id={descriptionId}>
            Display name shown in the workspace switcher.
          </Field.Description>
        </div>

        <div class="control">
          <Field.Control aria-describedby={descriptionId} name="name" maxlength={128} class="input">
            {#snippet render(inputProps)}
              <input {...inputProps} bind:value={nameField.value} {@attach nameField.attach} />
            {/snippet}
          </Field.Control>
          <Field.Error errors={nameField.errors} class="error" />
        </div>
      </div>
    </Field.Root>
  </div>

  <div class="footer">
    <Button
      type="button"
      variant="ghost"
      size="sm"
      class="action"
      aria-disabled={!nameField.isDirty || updateWorkspaceMutation.isPending ? "true" : undefined}
      onclick={() => nameField.reset(workspace.name)}
    >
      Cancel
    </Button>
    <Button
      type="submit"
      variant="primary"
      size="sm"
      class="action"
      aria-disabled={!nameField.isDirty || updateWorkspaceMutation.isPending ? "true" : undefined}
      aria-busy={updateWorkspaceMutation.isPending ? "true" : undefined}
    >
      {#if updateWorkspaceMutation.isPending}
        <Spinner size="sm" />
      {/if}
      Save
    </Button>
  </div>
</form>

<style>
  .card {
    overflow: hidden;
    background-color: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);

    :global(.input) {
      width: 100%;
    }

    :global(.action) {
      width: auto;
    }

    :global(.error) {
      font-size: var(--typography-sm);
    }
  }

  .body {
    padding: var(--spacing-lg);
  }

  .item {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 22rem);
    gap: var(--spacing-xl);
    align-items: start;
  }

  .heading {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-width: 0;
  }

  .control {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-width: 0;
  }

  .footer {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    justify-content: flex-end;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-start: 1px solid var(--border);
  }

  @media (width < 40rem) {
    .item {
      grid-template-columns: minmax(0, 1fr);
      gap: var(--spacing-sm);
    }
  }
</style>
