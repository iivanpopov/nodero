<script lang="ts">
  import { Tooltip, Typography } from "@nodero/ui"
  import { createMutation } from "@tanstack/svelte-query"
  import { SvelteSet } from "svelte/reactivity"

  import type { RuleDTO, RuleGroupDTO } from "#api"
  import {
    patchApiV1WorkspacesWorkspaceIdRuleGroupsIdMutationOptions,
    patchApiV1WorkspacesWorkspaceIdRulesIdMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { toResult } from "#common/lib/result.ts"

  import { buildRuleTree, collectMatchingRuleGroups } from "../lib/rule-tree.ts"
  import RuleRow from "./rule-row.svelte"
  import RuleTreeNode from "./rule-tree-node.svelte"

  interface Props {
    workspaceId: number
    groups: RuleGroupDTO[]
    rules: RuleDTO[]
    highlightedVar?: string | null
    onCreateGroup: (parentId: number | null) => void
    onEditGroup: (group: RuleGroupDTO) => void
    onCreateRule: (groupId: number | null) => void
    onEditRule: (rule: RuleDTO) => void
    onChanged: () => Promise<void> | void
  }

  let {
    workspaceId,
    groups,
    rules,
    highlightedVar = null,
    onCreateGroup,
    onEditGroup,
    onCreateRule,
    onEditRule,
    onChanged,
  }: Props = $props()

  const updateGroupMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdRuleGroupsIdMutationOptions(),
  )
  const updateRuleMutation = createMutation(() =>
    patchApiV1WorkspacesWorkspaceIdRulesIdMutationOptions(),
  )
  const pendingGroupIds = new SvelteSet<number>()
  const pendingRuleIds = new SvelteSet<number>()
  const collapsedGroupIds = new SvelteSet<number>()
  let toggleError = $state("")

  const tree = $derived(buildRuleTree(groups, rules))
  const isFiltering = $derived(Boolean(highlightedVar))
  const highlightMatch = $derived(
    highlightedVar
      ? collectMatchingRuleGroups(groups, rules, highlightedVar)
      : { ruleIds: new Set<number>(), groupIds: new Set<number>() },
  )

  $effect(() => {
    if (!highlightedVar) return
    for (const groupId of highlightMatch.groupIds) {
      collapsedGroupIds.delete(groupId)
    }
  })

  const setGroupOpen = (groupId: number, open: boolean) => {
    if (open) {
      collapsedGroupIds.delete(groupId)
    } else {
      collapsedGroupIds.add(groupId)
    }
  }

  const handleToggleEnabled = async (item: RuleGroupDTO | RuleDTO, input: HTMLInputElement) => {
    const enabled = input.checked
    input.checked = item.enabled
    const pendingIds = "condition" in item ? pendingRuleIds : pendingGroupIds
    if (pendingIds.has(item.id)) return

    toggleError = ""
    pendingIds.add(item.id)
    try {
      const path = { workspace_id: workspaceId, id: item.id }
      const result =
        "condition" in item
          ? await toResult(
              updateRuleMutation.mutateAsync({
                path,
                body: {
                  name: item.name,
                  icon: item.icon,
                  enabled,
                  collection: item.collection,
                  action: item.action,
                  condition_type: item.condition_type,
                  condition: item.condition,
                  user_or_group_sid: item.user_or_group_sid,
                  group_ids: item.group_ids,
                },
              }),
            )
          : await toResult(
              updateGroupMutation.mutateAsync({
                path,
                body: {
                  name: item.name,
                  parent_id: item.parent_id,
                  icon: item.icon,
                  enabled,
                },
              }),
            )
      if (!result.ok) {
        toggleError = formatApiError(result.error, `Failed to update ${item.name}.`)
        return
      }
      input.checked = result.data.enabled
      await onChanged()
    } catch (error) {
      toggleError = formatApiError(error, "Failed to refresh rules.")
    } finally {
      pendingIds.delete(item.id)
    }
  }
</script>

<div class="root">
  {#if toggleError}
    <p class="notice" role="alert">{toggleError}</p>
  {/if}

  {#if tree.roots.length === 0 && tree.unassigned.length === 0}
    <p class="empty">No rule groups or rules yet. Create a group or rule to get started.</p>
  {:else}
    {#if tree.roots.length > 0}
      <Tooltip.Root id={`rule-tree-tooltip-${workspaceId}`}>
        <div class="list">
          {#each tree.roots as node (node.group.id)}
            <RuleTreeNode
              {node}
              {isFiltering}
              highlightedRuleIds={highlightMatch.ruleIds}
              forceOpenGroupIds={highlightMatch.groupIds}
              {collapsedGroupIds}
              onGroupOpenChange={setGroupOpen}
              {pendingGroupIds}
              {pendingRuleIds}
              onToggleEnabled={handleToggleEnabled}
              onCreateSubgroup={(parentId) => onCreateGroup(parentId)}
              {onEditGroup}
              onCreateRuleInGroup={(groupId) => onCreateRule(groupId)}
              {onEditRule}
            />
          {/each}
        </div>
        <Tooltip.Popup />
      </Tooltip.Root>
    {/if}

    {#if tree.unassigned.length > 0}
      <section class="section">
        <Typography variant="body">
          {#snippet render(props)}
            <h3 {...props}>Unassigned rules</h3>
          {/snippet}
        </Typography>

        <ul class="list">
          {#each tree.unassigned as rule (rule.id)}
            <RuleRow
              {rule}
              isHighlighted={highlightMatch.ruleIds.has(rule.id)}
              isDimmed={isFiltering && !highlightMatch.ruleIds.has(rule.id)}
              isPending={pendingRuleIds.has(rule.id)}
              {onEditRule}
              onToggleEnabled={handleToggleEnabled}
            />
          {/each}
        </ul>
      </section>
    {/if}
  {/if}
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-lg);
  }

  .empty {
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .notice {
    margin: 0;
    font-size: var(--control-font);
    color: var(--danger);
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    padding: 0;
    margin: 0;
    list-style: none;
  }
</style>
