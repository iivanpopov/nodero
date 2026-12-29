<script lang="ts">
  import { createMutation, createQuery } from "@tanstack/svelte-query"
  import { SvelteMap, SvelteSet } from "svelte/reactivity"

  import IconMinus from "~icons/hugeicons/minus-sign"
  import IconCheck from "~icons/hugeicons/tick-02"

  import type { BindingDTO, RuleDTO, ScheduleDTO } from "#api"
  import {
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions,
    putApiV1WorkspacesWorkspaceIdPoliciesScopeIdMutationOptions,
  } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import { queryClient } from "#common/lib/query-client.ts"
  import { toResult } from "#common/lib/result.ts"

  import type { CheckVisual, PolicyNode } from "../lib/policy-tree.ts"
  import { buildPolicyTree, getPolicyUpdates } from "../lib/policy-tree.ts"
  import { policyQuery, refreshPolicies } from "../lib/policy.ts"
  import { describeSchedule } from "../lib/schedule.ts"
  import { PolicyPicker } from "./policy-picker/index.ts"
  import TreeRow from "./tree-row.svelte"

  interface Props {
    workspaceId: number
    scope: "device" | "device-group"
    id: number
    showRules?: boolean
    hideHeading?: boolean
  }

  let { workspaceId, scope, id, showRules = false, hideHeading = false }: Props = $props()

  const queryOptions = $derived(policyQuery(workspaceId, scope, id))
  const currentPolicyQuery = createQuery(() => queryOptions)
  const schedulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions({ path: { workspace_id: workspaceId } }),
  )

  const schedules = $derived.by(() => {
    const map = new SvelteMap<number, ScheduleDTO>()
    for (const schedule of schedulesQuery.data ?? []) {
      map.set(schedule.id, schedule)
    }
    return map
  })

  const collapsedIds = new SvelteSet<number>()
  const pending = new SvelteMap<string, BindingDTO>()
  const tree = $derived(buildPolicyTree(currentPolicyQuery.data, showRules, pending))

  const setPolicyMutation = createMutation(() =>
    putApiV1WorkspacesWorkspaceIdPoliciesScopeIdMutationOptions(),
  )

  let error = $state("")

  const getAriaChecked = (visual: CheckVisual): "true" | "false" | "mixed" => {
    if (visual === "indeterminate") return "mixed"
    return visual === "off" ? "false" : "true"
  }

  const getCheckboxLabel = (name: string, visual: CheckVisual) => {
    if (visual === "indeterminate") return `${name}, partially applied`
    if (visual === "inherited") return `${name}, inherited`
    if (visual === "on") return `${name}, applied`
    return `${name}, off`
  }

  const getSchedule = (scheduleId?: number) => (scheduleId ? schedules.get(scheduleId) : undefined)

  const toggleCollapse = (groupId: number) => {
    if (collapsedIds.has(groupId)) collapsedIds.delete(groupId)
    else collapsedIds.add(groupId)
  }

  const rawCondition = (rule: RuleDTO) => {
    const path = rule.condition.path
    const publisher = rule.condition.publisher
    const hash = rule.condition.hash

    if (path) return path.pattern
    if (publisher) {
      return [
        publisher.publisher,
        publisher.product,
        publisher.binary,
        publisher.min_version,
        publisher.max_version,
      ]
        .filter(Boolean)
        .join(" / ")
    }
    if (hash) {
      return [hash.algorithm, hash.hash, hash.file_name, hash.file_length]
        .filter(Boolean)
        .join(" / ")
    }
    return ""
  }

  const describeRuleTooltip = (rule: RuleDTO) => {
    const condition = rawCondition(rule)
    return `${rule.action} ${rule.collection}${condition ? ` ${condition}` : ""}`
  }

  const toggle = async (selected: PolicyNode) => {
    const updates = getPolicyUpdates(selected, scope === "device")
    if (updates.some(({ node }) => pending.has(node.key))) return
    const path = { workspace_id: workspaceId, scope, id }
    const queryKey = queryOptions.queryKey
    error = ""
    for (const update of updates) pending.set(update.node.key, update.binding)

    const results = await Promise.all(
      updates.map(({ node, binding }) =>
        toResult(
          setPolicyMutation.mutateAsync({
            path,
            body: { target: node.target, target_id: node.item.id, binding },
          }),
        ),
      ),
    )
    const failed = results.find((result) => !result.ok)
    if (failed) error = formatApiError(failed.error, "Failed to update policy.")

    if (results.some((result) => result.ok)) {
      if (path.scope === "device-group") await refreshPolicies(path.workspace_id)
      else await queryClient.invalidateQueries({ queryKey })
    }
    for (const update of updates) pending.delete(update.node.key)
  }
</script>

{#snippet checkboxControl(node: PolicyNode)}
  <button
    type="button"
    role="checkbox"
    class="check"
    data-state={node.visual}
    aria-checked={getAriaChecked(node.visual)}
    aria-label={getCheckboxLabel(node.item.name, node.visual)}
    aria-disabled={pending.has(node.key) || undefined}
    onclick={() => void toggle(node)}
  >
    {#if node.visual === "indeterminate"}
      <IconMinus class="tick" aria-hidden="true" />
    {:else if node.visual !== "off"}
      <IconCheck class="tick" aria-hidden="true" />
    {/if}
  </button>
{/snippet}

{#snippet trailingControl(node: PolicyNode, hasParent: boolean)}
  {const schedule = $derived(getSchedule(node.state.binding.schedule_id))}
  <div class="policy" data-reveal={!schedule ? "" : undefined}>
    <PolicyPicker
      {workspaceId}
      {scope}
      {id}
      name={node.item.name}
      scheduleName={schedule?.name}
      scheduleSummary={schedule && describeSchedule(schedule)}
      target={node.target}
      targetId={node.item.id}
      binding={node.state.binding}
      effectiveScheduleId={node.state.schedule_id}
      inheritedOn={node.state.inherited_on}
      {hasParent}
    />
  </div>
{/snippet}

{#snippet branch(nodes: PolicyNode[], depth: number, parentDisabled: boolean)}
  {#each nodes as node (node.key)}
    {const disabled = $derived(parentDisabled || !node.item.is_active)}
    <TreeRow
      {depth}
      name={node.item.name}
      icon={node.item.icon}
      tooltip={"condition" in node.item ? describeRuleTooltip(node.item) : undefined}
      hasChildren={node.children.length > 0}
      expanded={!collapsedIds.has(node.item.id)}
      disabled={disabled || (node.visual === "off" && node.state.binding.override === "off")}
      onToggle={() => toggleCollapse(node.item.id)}
    >
      {#snippet checkbox()}
        {@render checkboxControl(node)}
      {/snippet}
      {#snippet trailing()}
        {@render trailingControl(node, depth > 0)}
      {/snippet}
    </TreeRow>
    {#if node.children.length > 0 && !collapsedIds.has(node.item.id)}
      {@render branch(node.children, depth + 1, disabled)}
    {/if}
  {/each}
{/snippet}

<section class="root">
  {#if !hideHeading}
    <h5 class="title">Rule groups</h5>
  {/if}
  {#if currentPolicyQuery.isPending}
    <span class="caption" role="status">Loading policy…</span>
  {:else if currentPolicyQuery.isError}
    <p class="error" role="alert">
      {formatApiError(currentPolicyQuery.error, "Failed to load policy.")}
    </p>
  {:else if !currentPolicyQuery.data?.groups?.length && !currentPolicyQuery.data?.rules?.length}
    <span class="caption">No rules yet.</span>
  {:else}
    {#if currentPolicyQuery.data?.compilation_error}
      <p class="error" role="alert">{currentPolicyQuery.data.compilation_error}</p>
    {/if}
    <span class="caption">Faded checkmarks are inherited from a parent group.</span>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    <div class="list">
      {@render branch(tree, 0, false)}
    </div>
  {/if}
</section>

<style>
  .root {
    --policy-chip-max-inline-size: 6.5rem;

    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
    min-inline-size: 0;
    font-size: var(--control-font);
  }

  .title {
    margin: 0;
    font-size: var(--typography-sm);
    font-weight: 500;
    color: var(--foreground);
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: 0;
    min-inline-size: 0;
    margin-inline: -8px;
  }

  .check {
    position: relative;
    display: inline-grid;
    flex-shrink: 0;
    place-content: center;
    inline-size: 16px;
    block-size: 16px;
    padding: 0;
    margin: 0;
    color: var(--foreground);
    cursor: pointer;
    background-color: var(--background);
    border: 1px solid var(--border-highlight);
    border-radius: var(--radius-xs);
    transition:
      background-color var(--transition-fast) ease,
      border-color var(--transition-fast) ease,
      opacity var(--transition-fast) ease;

    &::after {
      position: absolute;
      inset: -8px;
      content: "";
    }

    :global(.tick) {
      font-size: 12px;
      stroke-width: 2.5;
    }

    &[aria-disabled="true"] {
      cursor: auto;
      opacity: 0.5;
    }

    &:hover:where(:not([aria-disabled="true"])) {
      background-color: var(--hover-subtle);
      border-color: var(--foreground);
    }

    &:focus-visible {
      outline: var(--focus-outline);
      outline-offset: 2px;
    }

    &[data-state="on"],
    &[data-state="indeterminate"] {
      color: var(--foreground);
      background-color: var(--brand-surface);
      border-color: var(--brand-border);

      &:hover {
        background-color: var(--brand-surface-hover);
      }
    }

    &[data-state="inherited"] {
      color: var(--brand);
      background-color: var(--brand-tint);
      border-color: var(--brand-tint-border);
      opacity: 0.55;

      &:hover {
        opacity: 0.85;
      }
    }
  }

  .policy {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;

    &[data-reveal] {
      opacity: var(--tree-tool-opacity, 1);
      transition: opacity var(--transition-fast) ease;

      @media (hover: none) {
        opacity: 0.65;
      }
    }
  }

  .caption {
    font-size: 0.75rem;
    line-height: 1.4;
    color: var(--muted-foreground);
  }

  .error {
    margin: 0;
    font-size: var(--typography-sm);
    color: var(--danger);
  }
</style>
