<script lang="ts">
  import { IconButton, Menu, Popover, Switch, Tooltip } from "@nodero/ui"

  import IconEdit from "~icons/hugeicons/edit-02"
  import IconFolderAdd from "~icons/hugeicons/folder-add"
  import IconMore from "~icons/hugeicons/more-horizontal"
  import IconPlus from "~icons/hugeicons/plus-sign"

  import type { RuleDTO, RuleGroupDTO, ScheduleDTO } from "#api"
  import { PolicyPicker } from "#routes/(protected)/[workspaceId]/_/components/policy-picker/index.ts"
  import TreeRow from "#routes/(protected)/[workspaceId]/_/components/tree-row.svelte"
  import { describeSchedule } from "#routes/(protected)/[workspaceId]/_/lib/schedule.ts"

  import type { RuleGroupNode } from "../lib/rule-tree.ts"
  import RuleRow from "./rule-row.svelte"

  interface Props {
    workspaceId: number
    node: RuleGroupNode
    schedules: ReadonlyMap<number, ScheduleDTO>
    isFiltering: boolean
    highlightedRuleIds: ReadonlySet<number>
    forceOpenGroupIds: ReadonlySet<number>
    collapsedGroupIds: ReadonlySet<number>
    onGroupOpenChange: (groupId: number, open: boolean) => void
    pendingGroupIds: ReadonlySet<number>
    pendingRuleIds: ReadonlySet<number>
    onToggleEnabled: (item: RuleGroupDTO | RuleDTO, input: HTMLInputElement) => void
    onCreateSubgroup: (parentId: number) => void
    onEditGroup: (group: RuleGroupDTO) => void
    onCreateRuleInGroup: (groupId: number) => void
    onEditRule: (rule: RuleDTO) => void
    onChanged: () => Promise<void> | void
  }

  let {
    workspaceId,
    node: rootNode,
    schedules,
    isFiltering,
    highlightedRuleIds,
    forceOpenGroupIds,
    collapsedGroupIds,
    onGroupOpenChange,
    pendingGroupIds,
    pendingRuleIds,
    onToggleEnabled,
    onCreateSubgroup,
    onEditGroup,
    onCreateRuleInGroup,
    onEditRule,
    onChanged,
  }: Props = $props()

  const getSchedule = (scheduleId?: number) => (scheduleId ? schedules.get(scheduleId) : undefined)

  const hasContent = (node: RuleGroupNode) => node.children.length > 0 || node.rules.length > 0

  const isExpanded = (node: RuleGroupNode) =>
    hasContent(node) && !collapsedGroupIds.has(node.group.id)
</script>

{#snippet renderNode(node: RuleGroupNode, depth: number, parentDisabled: boolean)}
  <TreeRow
    {depth}
    name={node.group.name}
    icon={node.group.icon}
    hasChildren={hasContent(node)}
    expanded={isExpanded(node)}
    disabled={parentDisabled || !node.group.is_active}
    dimmed={isFiltering && !forceOpenGroupIds.has(node.group.id)}
    onToggle={() => {
      if (hasContent(node)) onGroupOpenChange(node.group.id, !isExpanded(node))
    }}
    onLabelClick={() => {
      if (hasContent(node)) onGroupOpenChange(node.group.id, !isExpanded(node))
    }}
  >
    {#snippet trailing()}
      <div class="tools" data-reveal>
        <Tooltip.Trigger content="Add rule">
          {#snippet render(triggerProps)}
            <IconButton
              {...triggerProps}
              variant="ghost"
              size="sm"
              aria-label={`Add rule to ${node.group.name}`}
              onclick={() => onCreateRuleInGroup(node.group.id)}
            >
              <IconPlus aria-hidden="true" />
            </IconButton>
          {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Trigger content="Add subgroup">
          {#snippet render(triggerProps)}
            <IconButton
              {...triggerProps}
              variant="ghost"
              size="sm"
              aria-label={`Add subgroup to ${node.group.name}`}
              onclick={() => onCreateSubgroup(node.group.id)}
            >
              <IconFolderAdd aria-hidden="true" />
            </IconButton>
          {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Trigger content="Edit group">
          {#snippet render(triggerProps)}
            <IconButton
              {...triggerProps}
              variant="ghost"
              size="sm"
              aria-label={`Edit ${node.group.name}`}
              onclick={() => onEditGroup(node.group)}
            >
              <IconEdit aria-hidden="true" />
            </IconButton>
          {/snippet}
        </Tooltip.Trigger>
      </div>

      {const schedule = $derived(getSchedule(node.group.schedule_id))}
      <div class="policy" data-reveal={!schedule ? "" : undefined}>
        <PolicyPicker
          {workspaceId}
          scope="rule-group"
          id={node.group.id}
          name={node.group.name}
          scheduleName={schedule?.name}
          scheduleSummary={schedule && describeSchedule(schedule)}
          target="group"
          targetId={node.group.id}
          binding={{
            override: node.group.is_active ? "on" : "off",
            schedule_id: node.group.schedule_id,
          }}
        />
      </div>

      <div class="menu">
        <Popover.Root id={`rule-group-menu-${node.group.id}`}>
          <Menu.Trigger aria-label={`Actions for ${node.group.name}`}>
            {#snippet render(triggerProps)}
              <IconButton {...triggerProps} variant="ghost" size="sm">
                <IconMore aria-hidden="true" />
              </IconButton>
            {/snippet}
          </Menu.Trigger>
          <Menu.Popup side="bottom" align="end">
            <Menu.Item onclick={() => onCreateRuleInGroup(node.group.id)}>
              <IconPlus data-icon aria-hidden="true" />
              Add rule
            </Menu.Item>
            <Menu.Item onclick={() => onCreateSubgroup(node.group.id)}>
              <IconFolderAdd data-icon aria-hidden="true" />
              Add subgroup
            </Menu.Item>
            <Menu.Separator />
            <Menu.Item onclick={() => onEditGroup(node.group)}>
              <IconEdit data-icon aria-hidden="true" />
              Edit group
            </Menu.Item>
          </Menu.Popup>
        </Popover.Root>
      </div>

      <Switch
        size="sm"
        class="treeToggle"
        checked={node.group.is_active}
        aria-disabled={pendingGroupIds.has(node.group.id)}
        aria-busy={pendingGroupIds.has(node.group.id)}
        aria-label={`Toggle ${node.group.name}`}
        onchange={(e) => onToggleEnabled(node.group, e.currentTarget)}
      />
    {/snippet}
  </TreeRow>

  {#if isExpanded(node)}
    {#each node.children as child (child.group.id)}
      {@render renderNode(child, depth + 1, parentDisabled || !node.group.is_active)}
    {/each}
    {#each node.rules as rule (rule.id)}
      <RuleRow
        {workspaceId}
        {rule}
        depth={depth + 1}
        isHighlighted={highlightedRuleIds.has(rule.id)}
        isDimmed={isFiltering && !highlightedRuleIds.has(rule.id)}
        isParentDisabled={parentDisabled || !node.group.is_active}
        isPending={pendingRuleIds.has(rule.id)}
        {onEditRule}
        {onToggleEnabled}
        {onChanged}
      />
    {/each}
  {/if}
{/snippet}

{@render renderNode(rootNode, 0, false)}

<style>
  .tools {
    display: inline-flex;
    gap: 2px;
    align-items: center;
  }

  [data-reveal] {
    opacity: var(--tree-tool-opacity, 1);
    transition: opacity var(--transition-fast) ease;
  }

  .menu {
    display: none;
    align-items: center;
  }

  :global(.treeToggle) {
    margin-inline-start: var(--spacing-xs);
  }

  .policy {
    display: inline-flex;
  }

  @media (hover: none), (width < 40rem) {
    .tools {
      display: none;
    }

    .policy[data-reveal] {
      opacity: 1;
    }

    .menu {
      display: inline-flex;
    }
  }
</style>
