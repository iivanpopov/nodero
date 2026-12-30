<script lang="ts">
  import {
    AlertDialog,
    Button,
    Checkbox,
    Combobox,
    Drawer,
    Field,
    IconButton,
    Spinner,
    Switch,
    Tooltip,
  } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"
  import { MediaQuery } from "svelte/reactivity"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import type {
    BuiltinVariableDTO,
    IconDTO,
    RuleDTO,
    RuleGroupDTO,
    RulePayloadDTO,
    VariableDTO,
  } from "#api"
  import {
    deleteApiV1WorkspacesWorkspaceIdRulesIdMutationOptions,
    patchApiV1WorkspacesWorkspaceIdRulesIdMutationOptions,
    postApiV1WorkspacesWorkspaceIdRulesMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"
  import RuleIcon from "#routes/(protected)/[workspaceId]/_/components/rule-icon.svelte"
  import {
    ScheduleAssignment,
    SchedulePicker,
  } from "#routes/(protected)/[workspaceId]/_/modules/schedules/index.ts"

  import RuleIconPicker from "../rule-icon-picker.svelte"
  import ConditionFields from "./components/condition-fields.svelte"
  import RulePreview from "./components/rule-preview.svelte"
  import SidInput from "./components/sid-input.svelte"
  import { DEFAULT_RULE_SID } from "./constants/sid.ts"
  import { buildRuleCondition, createConditionDraft } from "./lib/condition.ts"

  interface Props {
    workspaceId: number
    open: boolean
    rule: RuleDTO | null
    defaultGroupId: number | null
    groups: RuleGroupDTO[]
    builtins: BuiltinVariableDTO[]
    variables: VariableDTO[]
    onOpenChange: (open: boolean) => void
    onSaved: () => Promise<void> | void
  }

  let {
    workspaceId,
    open,
    rule,
    defaultGroupId,
    groups,
    builtins,
    variables,
    onOpenChange,
    onSaved,
  }: Props = $props()

  const collectionOptions: Array<{ value: RulePayloadDTO["collection"]; label: string }> = [
    { value: "exe", label: "Executable (EXE)" },
    { value: "script", label: "Script" },
    { value: "msi", label: "Windows Installer (MSI)" },
    { value: "appx", label: "Packaged app (Appx)" },
  ]
  const actionOptions: Array<{ value: RulePayloadDTO["action"]; label: string }> = [
    { value: "deny", label: "Deny" },
    { value: "allow", label: "Allow" },
  ]
  const allConditionOptions: Array<{ value: RulePayloadDTO["condition_type"]; label: string }> = [
    { value: "path", label: "Path" },
    { value: "publisher", label: "Publisher" },
    { value: "hash", label: "Hash" },
  ]

  let name = $state("")
  let icon = $state<IconDTO | null>(null)
  let enabled = $state(true)
  let collection = $state<RulePayloadDTO["collection"]>("exe")
  let action = $state<RulePayloadDTO["action"]>("deny")
  let conditionType = $state<RulePayloadDTO["condition_type"]>("path")
  let conditionDraft = $state(createConditionDraft())
  let sid = $state(DEFAULT_RULE_SID)
  let selectedGroupIds = $state<number[]>([])
  let assignment = $state.raw(new ScheduleAssignment())
  let formError = $state("")
  let deleteError = $state("")
  let deleteDialog = $state<HTMLDialogElement | null>(null)

  const conditionOptions = $derived(
    collection === "appx"
      ? allConditionOptions.filter((option) => option.value === "publisher")
      : allConditionOptions,
  )
  const collectionLabel = $derived(
    collectionOptions.find((option) => option.value === collection)?.label ?? collection,
  )
  const actionLabel = $derived(
    actionOptions.find((option) => option.value === action)?.label ?? action,
  )
  const conditionLabel = $derived(
    allConditionOptions.find((option) => option.value === conditionType)?.label ?? conditionType,
  )

  const finePointer = new MediaQuery("(pointer: fine)")

  const createRuleMutation = createMutation(() =>
    postApiV1WorkspacesWorkspaceIdRulesMutationOptions(),
  )
  const updateRuleMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdRulesIdMutationOptions(),
  )
  const deleteRuleMutation = createMutation(() =>
    deleteApiV1WorkspacesWorkspaceIdRulesIdMutationOptions(),
  )

  const isSubmitting = $derived(createRuleMutation.isPending || updateRuleMutation.isPending)

  const ruleFields = $derived({
    collection,
    action,
    condition_type: conditionType,
    condition: buildRuleCondition(conditionType, conditionDraft),
    user_or_group_sid: sid.trim() || DEFAULT_RULE_SID,
  })

  const flatGroups = $derived.by(() => {
    const byParent = new Map<number | null, RuleGroupDTO[]>()
    for (const group of groups) {
      const parentKey = group.parent_id ?? null
      const siblings = byParent.get(parentKey)
      if (siblings) siblings.push(group)
      else byParent.set(parentKey, [group])
    }
    const result: Array<{ group: RuleGroupDTO; depth: number }> = []
    const walk = (parentId: number | null, depth: number) => {
      for (const group of byParent.get(parentId) ?? []) {
        result.push({ group, depth })
        walk(group.id, depth + 1)
      }
    }
    walk(null, 0)
    return result
  })

  const resetFromProps = () => {
    formError = ""
    assignment = new ScheduleAssignment(rule)
    conditionDraft = createConditionDraft(rule?.condition)
    if (rule) {
      name = rule.name
      icon = rule.icon ?? null
      enabled = rule.is_active
      collection = rule.collection
      action = rule.action
      conditionType = rule.condition_type
      sid = rule.user_or_group_sid || DEFAULT_RULE_SID
      selectedGroupIds = [...(rule.group_ids ?? [])]
    } else {
      name = ""
      icon = null
      enabled = true
      collection = "exe"
      action = "deny"
      conditionType = "path"
      sid = DEFAULT_RULE_SID
      selectedGroupIds = defaultGroupId ? [defaultGroupId] : []
    }
  }

  const handleCollectionChange = (next: string) => {
    collection = next as RulePayloadDTO["collection"]
    if (next === "appx" && conditionType !== "publisher") {
      conditionType = "publisher"
    }
  }

  const toggleGroupId = (groupId: number) => {
    if (selectedGroupIds.includes(groupId)) {
      selectedGroupIds = selectedGroupIds.filter((id) => id !== groupId)
    } else {
      selectedGroupIds = [...selectedGroupIds, groupId]
    }
  }

  const handleSubmit = async (event: SubmitEvent) => {
    event.preventDefault()
    if (isSubmitting) return
    formError = ""

    if (!name.trim()) {
      formError = "Rule name is required."
      return
    }

    formError = assignment.validate()
    if (formError) return

    const body: RulePayloadDTO = {
      ...assignment.payload(),
      ...ruleFields,
      name: name.trim(),
      icon: icon ?? undefined,
      is_active: enabled,
      group_ids: selectedGroupIds,
    }

    const savedRule = rule
      ? await toResult(
          updateRuleMutation.mutateAsync({
            path: { workspace_id: workspaceId, id: rule.id },
            body,
          }),
        )
      : await toResult(
          createRuleMutation.mutateAsync({
            path: { workspace_id: workspaceId },
            body,
          }),
        )

    if (!savedRule.ok) {
      formError = formatApiError(savedRule.error, "Failed to save rule.")
      return
    }

    onOpenChange(false)
    await onSaved()
  }

  const handleDelete = async () => {
    if (!rule || deleteRuleMutation.isPending) return
    deleteError = ""
    const deleted = await toResult(
      deleteRuleMutation.mutateAsync({
        path: { workspace_id: workspaceId, id: rule.id },
      }),
    )
    if (!deleted.ok) {
      deleteError = formatApiError(deleted.error, "Failed to delete rule.")
      return
    }
    deleteDialog?.close()
    onOpenChange(false)
    await onSaved()
  }

  $effect(() => {
    if (!open) return
    resetFromProps()
  })
</script>

<Drawer.Root id={`rule-editor-${workspaceId}`} side="right" {open} {onOpenChange}>
  <Drawer.Popup aria-label={rule ? "Edit rule" : "Create rule"} class="rule-drawer">
    <form class="root" onsubmit={handleSubmit}>
      <div class="header">
        <h2 class="title">{rule ? "Edit rule" : "Create rule"}</h2>
        <Tooltip.Trigger content="Close">
          {#snippet render(tooltipProps)}
            <IconButton
              {...tooltipProps}
              variant="ghost"
              size="sm"
              aria-label="Close rule editor"
              onclick={() => onOpenChange(false)}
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
              placeholder="Block Chrome"
              maxlength={128}
              required
              autofocus={finePointer.current}
            />
          </div>
        </Field.Root>

        <div class="grid">
          <div class="field">
            <span class="label">Collection</span>
            <Combobox.Root value={collection} onValueChange={handleCollectionChange}>
              <Combobox.Trigger>
                {#snippet render(triggerProps)}
                  <Button {...triggerProps} variant="secondary" class="picker">
                    <span class="value">{collectionLabel}</span>
                    <IconUnfoldMore class="chevron" aria-hidden="true" />
                  </Button>
                {/snippet}
              </Combobox.Trigger>
              <Combobox.Popup side="bottom" align="start">
                <Combobox.List aria-label="Rule collection">
                  {#each collectionOptions as option (option.value)}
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

          <div class="field">
            <span class="label">Action</span>
            <Combobox.Root
              value={action}
              onValueChange={(next) => (action = next as RulePayloadDTO["action"])}
            >
              <Combobox.Trigger>
                {#snippet render(triggerProps)}
                  <Button {...triggerProps} variant="secondary" class="picker">
                    <span class="value">
                      <span class="status" data-action={action}>
                        {#if action === "deny"}
                          <IconCancel aria-hidden="true" />
                        {:else}
                          <IconCheck aria-hidden="true" />
                        {/if}
                      </span>
                      {actionLabel}
                    </span>
                    <IconUnfoldMore class="chevron" aria-hidden="true" />
                  </Button>
                {/snippet}
              </Combobox.Trigger>
              <Combobox.Popup side="bottom" align="start">
                <Combobox.List aria-label="Rule action">
                  {#each actionOptions as option (option.value)}
                    <Combobox.Item value={option.value} label={option.label}>
                      <span class="value">
                        <span class="status" data-action={option.value}>
                          {#if option.value === "deny"}
                            <IconCancel aria-hidden="true" />
                          {:else}
                            <IconCheck aria-hidden="true" />
                          {/if}
                        </span>
                        {option.label}
                      </span>
                      <Combobox.ItemIndicator>
                        <IconCheck />
                      </Combobox.ItemIndicator>
                    </Combobox.Item>
                  {/each}
                </Combobox.List>
              </Combobox.Popup>
            </Combobox.Root>
          </div>

          <div class="field">
            <span class="label">Condition</span>
            <Combobox.Root
              value={conditionType}
              onValueChange={(next) => (conditionType = next as RulePayloadDTO["condition_type"])}
            >
              <Combobox.Trigger>
                {#snippet render(triggerProps)}
                  <Button {...triggerProps} variant="secondary" class="picker">
                    <span class="value">{conditionLabel}</span>
                    <IconUnfoldMore class="chevron" aria-hidden="true" />
                  </Button>
                {/snippet}
              </Combobox.Trigger>
              <Combobox.Popup side="bottom" align="start">
                <Combobox.List aria-label="Rule condition type">
                  {#each conditionOptions as option (option.value)}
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
        </div>

        {#if collection === "appx"}
          <p class="caption">AppLocker supports only publisher rules for Appx packages.</p>
        {/if}

        <ConditionFields {conditionType} bind:draft={conditionDraft} {builtins} {variables} />
        <RulePreview {workspaceId} {open} body={ruleFields} />

        {#if groups.length > 0}
          <div class="field">
            <span class="label">Rule groups</span>
            <div class="groups">
              {#each flatGroups as entry (entry.group.id)}
                <label class="option" style:padding-inline-start={`${entry.depth * 18 + 8}px`}>
                  <Checkbox
                    checked={selectedGroupIds.includes(entry.group.id)}
                    onchange={() => toggleGroupId(entry.group.id)}
                  />
                  {#if entry.group.icon}
                    <RuleIcon icon={entry.group.icon} size="sm" />
                  {/if}
                  <span>{entry.group.name}</span>
                </label>
              {/each}
            </div>
          </div>
        {/if}

        <SchedulePicker {workspaceId} {assignment} />

        <div class="field">
          <label class="label" for="rule-sid">User / Group SID</label>
          <SidInput id="rule-sid" value={sid} onValueChange={(next) => (sid = next)} />
        </div>

        {#if rule}
          <label class="toggle">
            <Switch size="sm" bind:checked={enabled} />
            <span>Active (include this rule when compiling policies)</span>
          </label>
        {/if}

        {#if formError}
          <p class="error" role="alert">{formError}</p>
        {/if}
      </div>

      <div class="footer">
        {#if rule}
          <Button
            variant="danger"
            onclick={() => {
              deleteError = ""
              deleteDialog?.showModal()
            }}
          >
            Delete
          </Button>
        {/if}
        <div class="actions">
          <Button variant="ghost" onclick={() => onOpenChange(false)}>Cancel</Button>
          <Button
            variant="primary"
            type="submit"
            aria-disabled={isSubmitting ? "true" : undefined}
            aria-busy={isSubmitting ? "true" : undefined}
          >
            {#if isSubmitting}
              <Spinner size="sm" />
            {/if}
            {rule ? "Save" : "Create"}
          </Button>
        </div>
      </div>
    </form>
  </Drawer.Popup>
</Drawer.Root>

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
        <div class="actions">
          <Button variant="ghost" onclick={() => deleteDialog?.close()}>Cancel</Button>
          <Button
            variant="danger"
            onclick={handleDelete}
            aria-busy={deleteRuleMutation.isPending ? "true" : undefined}
          >
            {#if deleteRuleMutation.isPending}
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
  :global(.rule-drawer) {
    --vessel-drawer-width: min(36rem, 100dvw);
  }

  .root {
    display: flex;
    flex-direction: column;
    inline-size: 100%;
    block-size: 100%;
    overflow: hidden;
  }

  .header {
    display: flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: space-between;
    padding: var(--spacing-md) var(--spacing-lg);
    border-block-end: 1px solid var(--border);
  }

  .title {
    margin: 0;
    font-size: var(--typography-md);
    font-weight: 500;
    color: var(--foreground);
  }

  .name {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
  }

  .body {
    display: flex;
    flex: 1;
    flex-direction: column;
    gap: var(--spacing-md);
    min-inline-size: 0;
    padding: var(--spacing-lg);
    overflow-y: auto;
  }

  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1.5fr) minmax(0, 0.95fr) minmax(0, 1fr);
    gap: var(--spacing-sm);
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-inline-size: 0;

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
    display: inline-flex;
    gap: var(--spacing-xs);
    align-items: center;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .status {
    display: inline-flex;
    flex-shrink: 0;
    font-size: var(--icon-sm);

    &[data-action="deny"] {
      color: var(--danger);
    }

    &[data-action="allow"] {
      color: var(--brand);
    }
  }

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    line-height: 1.4;
    color: var(--foreground);
  }

  .caption {
    margin: 0;
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .toggle {
    display: inline-flex;
    gap: var(--spacing-sm);
    align-items: center;
    min-block-size: var(--control-sm);
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
    cursor: pointer;
  }

  .groups {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .option {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    min-block-size: var(--control-sm);
    padding-block: var(--spacing-xs);
    padding-inline-end: var(--spacing-sm);
    font-size: var(--typography-sm);
    color: var(--foreground);
    cursor: pointer;
    user-select: none;
    border-radius: var(--radius-md);

    &:hover {
      background-color: var(--hover);
    }
  }

  .error {
    margin: 0;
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

  .actions {
    display: flex;
    gap: var(--spacing-sm);
    margin-inline-start: auto;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }

  @media (width < 48rem) {
    :global(.rule-drawer) {
      --vessel-drawer-width: 100dvw;
    }

    .grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .grid > .field:first-child {
      grid-column: 1 / -1;
    }

    .footer {
      padding-block-end: max(12px, env(safe-area-inset-bottom));
    }
  }
</style>
