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

  const descriptionId = $props.id()
</script>

<div class="root">
  <Field.Root invalid={nameField.isInvalid}>
    <form class="item" onsubmit={handleSubmit} novalidate>
      <div class="heading">
        <Field.Label>Name</Field.Label>
        <Field.Description id={descriptionId}>
          Display name shown in the workspace switcher.
        </Field.Description>
      </div>

      <div class="actions">
        <Field.Control aria-describedby={descriptionId} name="name" maxlength={128} class="input">
          {#snippet render(inputProps)}
            <input {...inputProps} bind:value={nameField.value} {@attach nameField.attach} />
          {/snippet}
        </Field.Control>
        <Button
          type="submit"
          variant="brand"
          size="md"
          class="action"
          aria-disabled={
            !nameField.isDirty || updateWorkspaceMutation.isPending ? "true" : undefined
          }
          aria-busy={updateWorkspaceMutation.isPending ? "true" : undefined}
        >
          {#if updateWorkspaceMutation.isPending}
            <Spinner size="sm" />
          {/if}
          Save
        </Button>
      </div>
    </form>
    <Field.Error errors={nameField.errors} class="error" />
  </Field.Root>
</div>

<style>
  .root {
    :global(.input) {
      width: 16rem;
    }

    :global(.action) {
      width: auto;
    }

    :global(.error) {
      font-size: var(--typography-sm);
      text-align: end;
    }
  }

  .item {
    display: flex;
    gap: var(--spacing-xl);
    align-items: center;
    justify-content: space-between;
  }

  .heading {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-width: 0;
  }

  .actions {
    display: flex;
    flex-shrink: 0;
    gap: var(--spacing-sm);
    align-items: center;
  }

  @media (width < 40rem) {
    .item {
      flex-direction: column;
      gap: var(--spacing-sm);
      align-items: flex-start;
    }

    .actions {
      width: 100%;
    }

    .root :global(.input) {
      flex: 1;
      width: auto;
    }
  }
</style>
