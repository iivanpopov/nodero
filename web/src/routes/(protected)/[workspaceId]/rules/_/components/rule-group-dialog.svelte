<script lang="ts">
  import {
    AlertDialog,
    Button,
    Combobox,
    Dialog,
    Field,
    IconButton,
    Spinner,
    Tooltip,
  } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"
  import { MediaQuery } from "svelte/reactivity"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type { IconDTO, RuleGroupDTO } from "#api"
  import {
    deleteApiV1WorkspacesWorkspaceIdRuleGroupsIdMutationOptions,
    patchApiV1WorkspacesWorkspaceIdRuleGroupsIdMutationOptions,
    postApiV1WorkspacesWorkspaceIdRuleGroupsMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import {
    ScheduleAssignment,
    SchedulePicker,
  } from "#routes/(protected)/[workspaceId]/_/modules/schedules/index.ts"

  import RuleIconPicker from "./rule-icon-picker.svelte"

  interface Props {
    workspaceId: number
    groups: RuleGroupDTO[]
    onSaved: () => Promise<void> | void
  }

  let { workspaceId, groups, onSaved }: Props = $props()

  const finePointer = new MediaQuery("(pointer: fine)")

  let dialog = $state<HTMLDialogElement | null>(null)
  let confirmDialog = $state<HTMLDialogElement | null>(null)
  let editingGroup = $state<RuleGroupDTO | null>(null)
  let name = $state("")
  let parentId = $state("")
  let icon = $state<IconDTO | null>(null)
  let assignment = $state.raw(new ScheduleAssignment())
  let formError = $state("")
  let deleteError = $state("")
  let formKey = $state(0)

  const createGroupMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdRuleGroupsMutationOptions(),
  )
  const updateGroupMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdRuleGroupsIdMutationOptions(),
  )
  const deleteGroupMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdRuleGroupsIdMutationOptions(),
  )

  const isSubmitting = $derived(createGroupMutation.isPending || updateGroupMutation.isPending)

  const parentOptions = $derived([
    { value: "", label: "None (top-level)" },
    ...(editingGroup ? groups.filter((group) => group.id !== editingGroup?.id) : groups).map(
      (group) => ({ value: String(group.id), label: group.name }),
    ),
  ])

  const selectedParentLabel = $derived(
    parentOptions.find((option) => option.value === parentId)?.label ?? "None (top-level)",
  )

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (isSubmitting) return
    formError = ""

    const trimmedName = name.trim()
    if (!trimmedName) {
      formError = "Group name is required."
      return
    }

    formError = assignment.validate()
    if (formError) return

    const body = {
      name: trimmedName,
      parent_id: parentId ? Number(parentId) : undefined,
      icon: icon ?? undefined,
      ...(editingGroup ? {} : { is_active: true }),
      ...assignment.payload(),
    }
    const savedGroup = await toResult(
      editingGroup
        ? updateGroupMutation.mutateAsync({
            path: { workspace_id: workspaceId, id: editingGroup.id },
            body,
          })
        : createGroupMutation.mutateAsync({ path: { workspace_id: workspaceId }, body }),
    )

    if (!savedGroup.ok) {
      formError = formatApiError(savedGroup.error, "Failed to save rule group.")
      return
    }

    dialog?.close()
    await onSaved()
  }

  const handleDelete = async () => {
    if (!editingGroup || deleteGroupMutation.isPending) return
    deleteError = ""
    const deleted = await toResult(
      deleteGroupMutation.mutateAsync({
        path: { workspace_id: workspaceId, id: editingGroup.id },
      }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to delete rule group.")
      return
    }
    confirmDialog?.close()
    dialog?.close()
    await onSaved()
  }

  export const openCreate = (initialParentId: number | null = null) => {
    assignment = new ScheduleAssignment()
    editingGroup = null
    name = ""
    parentId = initialParentId ? String(initialParentId) : ""
    icon = null
    formError = ""
    formKey += 1
    dialog?.showModal()
  }

  export const openEdit = (group: RuleGroupDTO) => {
    assignment = new ScheduleAssignment(group)
    editingGroup = group
    name = group.name
    parentId = group.parent_id ? String(group.parent_id) : ""
    icon = group.icon ?? null
    formError = ""
    formKey += 1
    dialog?.showModal()
  }
</script>

<Dialog.Root>
  <Dialog.Popup aria-label={editingGroup ? "Edit rule group" : "Create rule group"}>
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} class={[dialogProps.class, "dialog"]} bind:this={dialog}>
        {#key formKey}
          <form class="form" onsubmit={handleSubmit}>
            <div class="header">
              <Dialog.Title>{editingGroup ? "Edit rule group" : "Create rule group"}</Dialog.Title>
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

            <div class="body">
              <Field.Root>
                <Field.Label>Name</Field.Label>
                <div class="name">
                  <RuleIconPicker value={icon} compact onChange={(next) => (icon = next)} />
                  <Field.Control
                    bind:value={name}
                    placeholder="Browsers"
                    maxlength={128}
                    required
                    autofocus={finePointer.current}
                  />
                </div>
              </Field.Root>

              <div class="field">
                <span class="label">Parent group</span>
                <Combobox.Root bind:value={parentId}>
                  <Combobox.Trigger class="select">
                    {#snippet render(triggerProps)}
                      <Button {...triggerProps} variant="secondary" class="picker">
                        <span class="value">{selectedParentLabel}</span>
                        <IconUnfoldMore class="chevron" aria-hidden="true" />
                      </Button>
                    {/snippet}
                  </Combobox.Trigger>

                  <Combobox.Popup side="bottom" align="start">
                    <Combobox.List aria-label="Parent rule group">
                      {#each parentOptions as option (option.value)}
                        <Combobox.Item value={option.value} label={option.label}>
                          <span>{option.label}</span>
                          <Combobox.ItemIndicator>
                            <IconCheck />
                          </Combobox.ItemIndicator>
                        </Combobox.Item>
                      {/each}
                    </Combobox.List>
                  </Combobox.Popup>
                </Combobox.Root>
              </div>

              <SchedulePicker {workspaceId} {assignment} />

              {#if formError}
                <p class="error" role="alert">{formError}</p>
              {/if}
            </div>

            <div class="footer">
              {#if editingGroup}
                <Button
                  variant="danger"
                  onclick={() => {
                    deleteError = ""
                    confirmDialog?.showModal()
                  }}
                >
                  Delete
                </Button>
              {/if}
              <div class="actions">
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
                  {editingGroup ? "Save" : "Create"}
                </Button>
              </div>
            </div>
          </form>
        {/key}
      </dialog>
    {/snippet}
  </Dialog.Popup>
</Dialog.Root>

<AlertDialog.Root>
  <AlertDialog.Popup aria-label="Delete rule group">
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={confirmDialog}>
        <AlertDialog.Title>Delete rule group?</AlertDialog.Title>
        <AlertDialog.Description>
          Nested subgroups and group links will be soft-deleted. Rules remain in the workspace.
        </AlertDialog.Description>
        {#if deleteError}
          <p class="error" role="alert">{deleteError}</p>
        {/if}
        <div class="confirm">
          <Button variant="ghost" onclick={() => confirmDialog?.close()}>Cancel</Button>
          <Button
            variant="danger"
            onclick={handleDelete}
            aria-busy={deleteGroupMutation.isPending ? "true" : undefined}
          >
            {#if deleteGroupMutation.isPending}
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
  .dialog {
    gap: 0;
    inline-size: min(36rem, calc(100% - var(--spacing-xl)));
    padding: 0;
    overflow: hidden;
  }

  .form {
    display: flex;
    flex-direction: column;
    max-block-size: calc(100dvh - var(--spacing-2xl));
  }

  .header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-end: 1px solid var(--border);
  }

  .body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--spacing-md);
    padding: var(--spacing-lg);
    overflow-y: auto;
  }

  .name {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);

    :global(.picker) {
      justify-content: space-between;
      inline-size: 100%;
      max-inline-size: none;
    }

    :global(.chevron) {
      flex-shrink: 0;
      color: var(--muted-foreground);
    }
  }

  .value {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    line-height: 1.4;
    color: var(--foreground);
  }

  .error {
    font-size: var(--typography-sm);
    color: var(--danger);
  }

  .footer {
    display: flex;
    flex-shrink: 0;
    gap: var(--spacing-sm);
    align-items: center;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-start: 1px solid var(--border);

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }

  .actions,
  .confirm {
    display: flex;
    gap: var(--spacing-sm);
    justify-content: flex-end;
    margin-inline-start: auto;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }
</style>
