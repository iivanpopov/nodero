<script lang="ts">
  import { Empty, Typography } from "@nodero/ui"
  import { createMutation, createQuery } from "@tanstack/svelte-query"
  import { SvelteMap, SvelteSet } from "svelte/reactivity"

  import type { RuleDTO, RuleGroupDTO, ScheduleDTO } from "#api"
  import {
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions,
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

  const schedulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions({ path: { workspace_id: workspaceId } }),
  )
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

  const schedules = $derived.by(() => {
    const map = new SvelteMap<number, ScheduleDTO>()
    for (const schedule of schedulesQuery.data ?? []) {
      map.set(schedule.id, schedule)
    }
    return map
  })

  const tree = $derived(buildRuleTree(groups, rules))
  const isFiltering = $derived(Boolean(highlightedVar))
  const highlightMatch = $derived(
    highlightedVar
      ? collectMatchingRuleGroups(groups, rules, highlightedVar)
      : { ruleIds: new Set<number>(), groupIds: new Set<number>() },
  )

  const setGroupOpen = (groupId: number, open: boolean) => {
    if (open) {
      collapsedGroupIds.delete(groupId)
    } else {
      collapsedGroupIds.add(groupId)
    }
  }

  const handleToggleEnabled = async (item: RuleGroupDTO | RuleDTO, input: HTMLInputElement) => {
    const enabled = input.checked
    input.checked = item.is_active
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
                  is_active: enabled,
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
                  is_active: enabled,
                },
              }),
            )
      if (!result.ok) {
        toggleError = formatApiError(result.error, `Failed to update ${item.name}.`)
        return
      }
      input.checked = result.data.is_active
      await onChanged()
    } catch (error) {
      toggleError = formatApiError(error, "Failed to refresh rules.")
    } finally {
      pendingIds.delete(item.id)
    }
  }

  $effect(() => {
    if (!highlightedVar) return
    for (const groupId of highlightMatch.groupIds) {
      collapsedGroupIds.delete(groupId)
    }
  })
</script>

<div class="root">
  {#if toggleError}
    <p class="notice" role="alert">{toggleError}</p>
  {/if}

  {#if tree.roots.length === 0 && tree.unassigned.length === 0}
    <Empty.Root variant="dashed">
      <Empty.Description>
        No rule groups or rules yet. Create a group or rule to get started.
      </Empty.Description>
    </Empty.Root>
  {:else}
    {#if tree.roots.length > 0}
      <div class="list">
        {#each tree.roots as node (node.group.id)}
          <RuleTreeNode
            {workspaceId}
            {node}
            {schedules}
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
            {onChanged}
          />
        {/each}
      </div>
    {/if}

    {#if tree.unassigned.length > 0}
      <section class="section">
        <Typography variant="body">
          {#snippet render(props)}
            <h2 {...props}>Unassigned rules</h2>
          {/snippet}
        </Typography>

        <div class="list">
          {#each tree.unassigned as rule (rule.id)}
            <RuleRow
              {workspaceId}
              {rule}
              isHighlighted={highlightMatch.ruleIds.has(rule.id)}
              isDimmed={isFiltering && !highlightMatch.ruleIds.has(rule.id)}
              isPending={pendingRuleIds.has(rule.id)}
              {onEditRule}
              onToggleEnabled={handleToggleEnabled}
              {onChanged}
            />
          {/each}
        </div>
      </section>
    {/if}
  {/if}
</div>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-2xl);
  }

  .notice {
    margin: 0;
    font-size: var(--control-font);
    color: var(--danger);
  }

  .section {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: 0;
    padding: 0;
    margin: 0;
    margin-inline: -8px;
    list-style: none;
  }
</style>
