<script lang="ts">
  import { Collapsible, IconButton, Switch, Tooltip } from "@nodero/ui"

  import IconEdit from "~icons/hugeicons/edit-02"
  import IconFolderAdd from "~icons/hugeicons/folder-add"
  import IconPlus from "~icons/hugeicons/plus-sign"

  import type { RuleDTO, RuleGroupDTO } from "#api"

  import type { RuleGroupNode } from "../lib/rule-tree.ts"
  import RuleIcon from "./rule-icon.svelte"
  import RuleRow from "./rule-row.svelte"

  interface Props {
    node: RuleGroupNode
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
  }

  let {
    node: rootNode,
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
  }: Props = $props()

  const runAction = (event: MouseEvent, fn: () => void) => {
    event.preventDefault()
    event.stopPropagation()
    fn()
  }
</script>

{#snippet renderNode(node: RuleGroupNode, parentDisabled: boolean)}
  <Collapsible.Root
    bind:open={
      () =>
        (node.children.length > 0 || node.rules.length > 0) &&
        !collapsedGroupIds.has(node.group.id),
      (next) => onGroupOpenChange(node.group.id, next)
    }
    class="group"
  >
    <Collapsible.Trigger
      class="trigger"
      data-dimmed={isFiltering && !forceOpenGroupIds.has(node.group.id) ? "" : undefined}
    >
      <span class="heading">
        {#if node.group.icon}
          <RuleIcon icon={node.group.icon} size="sm" />
        {/if}
        <span class="name" data-disabled={parentDisabled || !node.group.enabled ? "" : undefined}>
          {node.group.name}
        </span>
      </span>

      <span class="actions">
        <span class="tools">
          <Tooltip.Trigger content="Add rule">
            {#snippet render(triggerProps)}
              <IconButton
                {...triggerProps}
                variant="ghost"
                size="sm"
                aria-label={`Add rule to ${node.group.name}`}
                onclick={(event) => runAction(event, () => onCreateRuleInGroup(node.group.id))}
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
                onclick={(event) => runAction(event, () => onCreateSubgroup(node.group.id))}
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
                onclick={(event) => runAction(event, () => onEditGroup(node.group))}
              >
                <IconEdit aria-hidden="true" />
              </IconButton>
            {/snippet}
          </Tooltip.Trigger>
        </span>
        <Switch
          size="sm"
          class="toggle"
          checked={node.group.enabled}
          aria-disabled={pendingGroupIds.has(node.group.id)}
          aria-busy={pendingGroupIds.has(node.group.id)}
          aria-label={`Toggle ${node.group.name}`}
          onclick={(event) => event.stopPropagation()}
          onchange={(e) => onToggleEnabled(node.group, e.currentTarget)}
        />
      </span>
    </Collapsible.Trigger>

    {#if node.children.length > 0 || node.rules.length > 0}
      <Collapsible.Content
        class="content"
        data-disabled={parentDisabled || !node.group.enabled ? "" : undefined}
      >
        {#if node.children.length > 0}
          <div class="children">
            {#each node.children as child (child.group.id)}
              {@render renderNode(child, parentDisabled || !node.group.enabled)}
            {/each}
          </div>
        {/if}

        {#if node.rules.length > 0}
          <ul class="list">
            {#each node.rules as rule (rule.id)}
              <RuleRow
                {rule}
                isHighlighted={highlightedRuleIds.has(rule.id)}
                isDimmed={isFiltering && !highlightedRuleIds.has(rule.id)}
                isParentDisabled={parentDisabled || !node.group.enabled}
                isPending={pendingRuleIds.has(rule.id)}
                {onEditRule}
                {onToggleEnabled}
              />
            {/each}
          </ul>
        {/if}
      </Collapsible.Content>
    {/if}
  </Collapsible.Root>
{/snippet}

{@render renderNode(rootNode, false)}

<style>
  .tools {
    display: inline-flex;
    gap: var(--spacing-xs);
    align-items: center;
    pointer-events: none;
    opacity: 0;
    transition: opacity var(--transition-fast) ease;

    @media (hover: none) {
      pointer-events: auto;
      opacity: 1;
    }
  }

  :global(.group) {
    min-inline-size: 0;
  }

  :global(.group > .trigger) {
    gap: var(--spacing-sm);
    min-block-size: var(--control-md);
    padding-inline: var(--spacing-sm);
    font-size: var(--control-font);
    font-weight: 500;
    transition:
      background-color var(--transition-fast) ease,
      opacity var(--transition-fast) ease;

    &:hover .tools,
    &:focus-within .tools {
      pointer-events: auto;
      opacity: 1;
    }
  }

  :global(.group > .trigger[data-dimmed]) {
    opacity: 0.35;
  }

  :global(.group > .trigger[data-dimmed]:hover) {
    opacity: 0.8;
  }

  :global(.group > .content) {
    display: flex;
    flex-direction: column;
    gap: 2px;
    padding-inline-start: var(--spacing-md);
    margin-inline-start: calc(var(--spacing-sm) + var(--icon-sm) / 2);
    border-inline-start: 1px solid var(--border);

    &[data-disabled] :global(.nds-switch) {
      opacity: 0.5;
    }
  }

  .heading {
    display: inline-flex;
    gap: var(--spacing-sm);
    align-items: center;
    min-inline-size: 0;
  }

  .children {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    padding: 0;
    margin: 0;
    list-style: none;
  }

  .name {
    font-size: var(--control-font);

    &[data-disabled] {
      color: var(--muted-foreground);
      text-decoration: line-through;
    }
  }

  .actions {
    display: inline-flex;
    flex-shrink: 0;
    gap: var(--spacing-xs);
    align-items: center;
    margin-inline-start: auto;

    :global(.toggle) {
      margin-inline-start: calc((var(--control-sm) - var(--icon-sm)) / 2);
    }
  }
</style>
