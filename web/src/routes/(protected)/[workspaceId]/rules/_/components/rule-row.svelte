<script lang="ts">
  import {
    AlertDialog,
    Badge,
    Button,
    IconButton,
    Menu,
    Popover,
    Spinner,
    Switch,
  } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"

  import IconDelete from "~icons/hugeicons/delete-02"
  import IconEdit from "~icons/hugeicons/edit-02"
  import IconMore from "~icons/hugeicons/more-horizontal"

  import type { RuleDTO, ScheduleDTO } from "#api"
  import { deleteApiV1WorkspacesWorkspaceIdRulesIdMutationOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import TreeRow from "#routes/(protected)/[workspaceId]/_/components/tree-row.svelte"
  import { PolicyTrigger } from "#routes/(protected)/[workspaceId]/_/modules/policy/index.ts"

  interface Props {
    workspaceId: number
    rule: RuleDTO
    schedule?: ScheduleDTO
    depth?: number
    isHighlighted: boolean
    isDimmed: boolean
    isParentDisabled?: boolean
    isPending: boolean
    onEditRule: (rule: RuleDTO) => void
    onToggleEnabled: (rule: RuleDTO, input: HTMLInputElement) => void
    onChanged: () => Promise<void> | void
  }

  let {
    workspaceId,
    rule,
    schedule,
    depth = 0,
    isHighlighted,
    isDimmed,
    isParentDisabled = false,
    isPending,
    onEditRule,
    onToggleEnabled,
    onChanged,
  }: Props = $props()

  let deleteDialog = $state<HTMLDialogElement | null>(null)
  let deleteError = $state("")

  const deleteMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdRulesIdMutationOptions(),
  )

  const handleDelete = async () => {
    if (deleteMutation.isPending) return
    deleteError = ""
    const deleted = await toResult(
      deleteMutation.mutateAsync({
        path: { workspace_id: workspaceId, id: rule.id },
      }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to delete rule.")
      return
    }
    deleteDialog?.close()
    await onChanged()
  }
</script>

<TreeRow
  {depth}
  name={rule.name}
  icon={rule.icon}
  disabled={isParentDisabled || !rule.is_active}
  dimmed={isDimmed}
  highlighted={isHighlighted}
  onLabelClick={() => onEditRule(rule)}
>
  {#snippet trailing()}
    {#if schedule || rule.clear_schedule}
      <PolicyTrigger
        name={rule.name}
        {schedule}
        isCleared={rule.clear_schedule}
        triggerProps={{ onclick: () => onEditRule(rule) }}
      />
    {/if}
    <Badge variant={rule.action === "deny" ? "danger" : "primary"} class="ruleBadge">
      {rule.action === "deny" ? "Deny" : "Allow"}
    </Badge>

    <div class="menu">
      <Popover.Root id={`rule-row-menu-${rule.id}`}>
        <Menu.Trigger aria-label={`Actions for ${rule.name}`}>
          {#snippet render(triggerProps)}
            <IconButton {...triggerProps} variant="ghost" size="sm">
              <IconMore aria-hidden="true" />
            </IconButton>
          {/snippet}
        </Menu.Trigger>
        <Menu.Popup side="bottom" align="end">
          <Menu.Item onclick={() => onEditRule(rule)}>
            <IconEdit data-icon aria-hidden="true" />
            Edit rule
          </Menu.Item>
          <Menu.Separator />
          <Menu.Item
            variant="danger"
            onclick={() => {
              deleteError = ""
              deleteDialog?.showModal()
            }}
          >
            <IconDelete data-icon aria-hidden="true" />
            Delete rule
          </Menu.Item>
        </Menu.Popup>
      </Popover.Root>
    </div>

    <Switch
      size="sm"
      class="treeToggle"
      checked={rule.is_active}
      aria-disabled={isPending}
      aria-busy={isPending}
      aria-label={`Toggle ${rule.name}`}
      onchange={(e) => onToggleEnabled(rule, e.currentTarget)}
    />
  {/snippet}
</TreeRow>

<AlertDialog.Root>
  <AlertDialog.Popup aria-label="Delete rule">
    {#snippet render(dialogProps)}
      <dialog {...dialogProps} bind:this={deleteDialog}>
        <AlertDialog.Title>Delete rule?</AlertDialog.Title>
        <AlertDialog.Description>
          This rule will be soft-deleted and removed from all rule groups.
        </AlertDialog.Description>
        {#if deleteError}
          <p class="error" role="alert">{deleteError}</p>
        {/if}
        <div class="confirm">
          <Button variant="ghost" onclick={() => deleteDialog?.close()}>Cancel</Button>
          <Button
            variant="danger"
            onclick={handleDelete}
            aria-busy={deleteMutation.isPending ? "true" : undefined}
          >
            {#if deleteMutation.isPending}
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
  :global(.ruleBadge) {
    block-size: 22px;
    padding: 0 6px;
    font-size: 0.6875rem;
    line-height: 1;
    border-radius: var(--radius-sm);
  }

  .menu {
    display: none;
    align-items: center;
  }

  :global(.treeToggle) {
    margin-inline-start: var(--spacing-xs);
  }

  .confirm {
    display: flex;
    gap: var(--spacing-sm);
    justify-content: flex-end;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }

  .error {
    margin: 0;
    font-size: var(--typography-sm);
    color: var(--danger);
  }

  @media (hover: none), (width < 40rem) {
    .menu {
      display: inline-flex;
    }
  }
</style>
