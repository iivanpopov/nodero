<script lang="ts">
  import { createQuery } from "@tanstack/svelte-query"
  import { SvelteMap, SvelteSet } from "svelte/reactivity"

  import IconMinus from "~icons/hugeicons/minus-sign"
  import IconCheck from "~icons/hugeicons/tick-02"

  import type { RuleDTO, ScheduleDTO } from "#api"
  import { getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions } from "#api"
  import { formatApiError } from "#common/lib/api-error.ts"
  import TreeRow from "#routes/(protected)/[workspaceId]/_/components/tree-row.svelte"

  import type { CheckVisual, PolicyNode } from "../../lib/policy-tree.ts"
  import { buildPolicyTree, toggledBinding } from "../../lib/policy-tree.ts"
  import { PolicyPicker } from "../policy-picker/index.ts"
  import { getPolicyTreeContext } from "./context.ts"

  const policyTree = getPolicyTreeContext()

  const currentPolicyQuery = createQuery(() => policyTree.policy.query)
  const schedulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdSchedulesQueryOptions({
      path: { workspace_id: policyTree.policy.workspaceId },
    }),
  )

  const schedules = $derived.by(() => {
    const map = new SvelteMap<number, ScheduleDTO>()
    for (const schedule of schedulesQuery.data ?? []) {
      map.set(schedule.id, schedule)
    }
    return map
  })

  const collapsedIds = new SvelteSet<number>()
  const pending = new SvelteSet<string>()
  const tree = $derived(buildPolicyTree(currentPolicyQuery.data))

  let error = $state("")

  const getAriaChecked = (visual: CheckVisual): "true" | "false" | "mixed" => {
    if (visual === "indeterminate") return "mixed"
    return visual === "off" ? "false" : "true"
  }

  const getCheckboxLabel = ({ item, state, visual }: PolicyNode) => {
    let assignment = "off"
    if (state.assigned) assignment = state.binding.override === "inherit" ? "inherited" : "assigned"
    const mixed = visual === "indeterminate" ? ", mixed assignments" : ""
    return `${item.name}, ${assignment}, ${state.reason}${mixed}`
  }

  const getSchedule = (scheduleId?: number, isCleared?: boolean) =>
    isCleared || !scheduleId ? undefined : schedules.get(scheduleId)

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

  const toggle = async (node: PolicyNode) => {
    if (pending.has(node.key)) return
    const policy = policyTree.policy
    error = ""
    pending.add(node.key)
    try {
      await policy.save(node.target, node.item.id, toggledBinding(node.state))
      await policy.refresh()
    } catch (error_) {
      error = formatApiError(error_, "Failed to update policy.")
    } finally {
      pending.delete(node.key)
    }
  }
</script>

{#snippet checkboxControl(node: PolicyNode)}
  <button
    type="button"
    role="checkbox"
    class="check"
    data-state={node.visual}
    aria-checked={getAriaChecked(node.visual)}
    aria-label={getCheckboxLabel(node)}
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
  {#if node.state.assigned && node.state.reason !== "Active"}
    <span class="caption">{node.state.reason}</span>
  {/if}
  <div class="policy">
    <PolicyPicker
      policy={policyTree.policy}
      name={node.item.name}
      schedule={getSchedule(node.state.binding.schedule_id, node.state.binding.clear_schedule)}
      target={node.target}
      targetId={node.item.id}
      binding={node.state.binding}
      effectiveScheduleId={node.state.schedule_id}
      inheritedOn={node.state.inherited_on}
      {hasParent}
      hasChildren={node.children.length > 0}
    />
  </div>
{/snippet}

{#snippet branch(nodes: PolicyNode[], depth: number)}
  {#each nodes as node (node.key)}
    <TreeRow
      {depth}
      name={node.item.name}
      icon={node.item.icon}
      tooltip={"condition" in node.item ? describeRuleTooltip(node.item) : undefined}
      hasChildren={node.children.length > 0}
      expanded={!collapsedIds.has(node.item.id)}
      disabled={node.state.reason !== "Active" && node.state.reason !== "Not attached"}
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
      {@render branch(node.children, depth + 1)}
    {/if}
  {/each}
{/snippet}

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
  <span class="caption">
    Checks show assignments. Faded checks are inherited. A dash means assignments differ within the
    group.
  </span>
  {#if error}<p class="error" role="alert">{error}</p>{/if}
  <div class="list">
    {@render branch(tree, 0)}
  </div>
{/if}

<style>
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

    &:not(:has(:global([data-pinned]))) {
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
