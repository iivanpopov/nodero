<script lang="ts">
  import { goto } from "$app/navigation"
  import { page } from "$app/state"
  import { Button, Spinner, Typography } from "@nodero/ui"
  import { createQuery } from "@tanstack/svelte-query"

  import IconCancel from "~icons/hugeicons/cancel-01"
  import IconFilter from "~icons/hugeicons/filter-horizontal"
  import IconFolderAdd from "~icons/hugeicons/folder-add"
  import IconPlus from "~icons/hugeicons/plus-sign"

  import type { RuleDTO, RuleGroupDTO } from "#api"
  import {
    getApiV1WorkspacesWorkspaceIdRuleGroupsQueryKey,
    getApiV1WorkspacesWorkspaceIdRuleGroupsQueryOptions,
    getApiV1WorkspacesWorkspaceIdRulesQueryKey,
    getApiV1WorkspacesWorkspaceIdRulesQueryOptions,
    getApiV1WorkspacesWorkspaceIdVariablesQueryKey,
    getApiV1WorkspacesWorkspaceIdVariablesQueryOptions,
  } from "#api"
  import { queryClient } from "#common/lib/query-client.ts"

  import { RuleEditorDrawer } from "./_/components/rule-editor-drawer/index.ts"
  import RuleGroupDialog from "./_/components/rule-group-dialog.svelte"
  import RuleTreeSection from "./_/components/rule-tree-section.svelte"

  const workspaceId = $derived(Number(page.params.workspaceId))
  const highlightedVar = $derived(page.url.searchParams.get("var"))

  let editorOpen = $state(false)
  let editingRule = $state<RuleDTO | null>(null)
  let defaultGroupId = $state<number | null>(null)
  let groupDialog = $state<{
    openCreate: (parentId?: number | null) => void
    openEdit: (group: RuleGroupDTO) => void
  } | null>(null)

  const groupsQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdRuleGroupsQueryOptions({ path: { workspace_id: workspaceId } }),
  )
  const rulesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdRulesQueryOptions({ path: { workspace_id: workspaceId } }),
  )
  const variablesQuery = createQuery(() =>
    getApiV1WorkspacesWorkspaceIdVariablesQueryOptions({ path: { workspace_id: workspaceId } }),
  )

  const groups = $derived(groupsQuery.data ?? [])
  const rules = $derived(rulesQuery.data ?? [])
  const builtins = $derived(variablesQuery.data?.builtins ?? [])
  const variables = $derived(variablesQuery.data?.variables ?? [])

  const isLoading = $derived(
    groupsQuery.isPending || rulesQuery.isPending || variablesQuery.isPending,
  )
  const isError = $derived(groupsQuery.isError || rulesQuery.isError || variablesQuery.isError)

  const refreshAll = async () => {
    await Promise.all([
      queryClient.invalidateQueries({
        queryKey: getApiV1WorkspacesWorkspaceIdRuleGroupsQueryKey({
          path: { workspace_id: workspaceId },
        }),
      }),
      queryClient.invalidateQueries({
        queryKey: getApiV1WorkspacesWorkspaceIdRulesQueryKey({
          path: { workspace_id: workspaceId },
        }),
      }),
      queryClient.invalidateQueries({
        queryKey: getApiV1WorkspacesWorkspaceIdVariablesQueryKey({
          path: { workspace_id: workspaceId },
        }),
      }),
    ])
  }

  const handleClearHighlight = () => {
    const nextUrl = new URL(page.url.href)
    nextUrl.searchParams.delete("var")
    void goto(nextUrl, { reset: false, replace: true })
  }

  const openCreateRule = (groupId: number | null) => {
    editingRule = null
    defaultGroupId = groupId
    editorOpen = true
  }

  const openEditRule = (rule: RuleDTO) => {
    editingRule = rule
    defaultGroupId = null
    editorOpen = true
  }
</script>

<svelte:head>
  <title>Rules | Nodero</title>
</svelte:head>

<div class="root">
  <header class="header">
    <div class="title">
      <div class="heading">
        <Typography variant="heading">
          {#snippet render(props)}
            <h1 {...props}>Rules</h1>
          {/snippet}
        </Typography>

        {#if highlightedVar}
          <span class="filter" role="status">
            <IconFilter class="icon" aria-hidden="true" />
            <code class="token">{`{{${highlightedVar}}}`}</code>
            <button
              type="button"
              class="clear"
              aria-label={`Clear ${highlightedVar} filter`}
              onclick={handleClearHighlight}
            >
              <IconCancel aria-hidden="true" />
            </button>
          </span>
        {/if}
      </div>
      <p class="subtitle">Organize groups and AppLocker rules for this workspace.</p>
    </div>

    {#if !isLoading && !isError}
      <div class="actions">
        <Button variant="secondary" size="sm" onclick={() => groupDialog?.openCreate(null)}>
          <IconFolderAdd aria-hidden="true" />
          Create group
        </Button>
        <Button variant="primary" size="sm" onclick={() => openCreateRule(null)}>
          <IconPlus aria-hidden="true" />
          Create rule
        </Button>
      </div>
    {/if}
  </header>

  {#if isLoading}
    <div class="status" role="status">
      <Spinner size="sm" />
      Loading…
    </div>
  {:else if isError}
    <p class="error" role="alert">
      Failed to load rules data. Check that the API server is running and up to date.
    </p>
  {:else}
    <RuleTreeSection
      {workspaceId}
      {groups}
      {rules}
      {highlightedVar}
      onEditGroup={(group) => groupDialog?.openEdit(group)}
      onCreateGroup={(parentId) => groupDialog?.openCreate(parentId)}
      onCreateRule={openCreateRule}
      onEditRule={openEditRule}
      onChanged={refreshAll}
    />
  {/if}
</div>

<RuleGroupDialog bind:this={groupDialog} {workspaceId} {groups} onSaved={refreshAll} />

<RuleEditorDrawer
  {workspaceId}
  open={editorOpen}
  rule={editingRule}
  {defaultGroupId}
  {groups}
  {builtins}
  {variables}
  onOpenChange={(next) => (editorOpen = next)}
  onSaved={refreshAll}
/>

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xl);
  }

  .header {
    display: flex;
    flex-wrap: wrap;
    gap: var(--spacing-md);
    align-items: center;
    justify-content: space-between;
  }

  .title {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
  }

  .subtitle {
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .heading {
    display: flex;
    flex-wrap: wrap;
    gap: var(--spacing-sm);
    align-items: center;
  }

  .filter {
    display: inline-flex;
    gap: var(--spacing-xs);
    align-items: center;
    min-block-size: var(--control-sm);
    padding-inline: var(--spacing-sm) var(--spacing-xs);
    font-size: var(--typography-sm);
    color: var(--foreground);
    background-color: var(--surface);
    border: 1px solid var(--border);
    border-radius: var(--radius-md);

    :global(.icon) {
      flex-shrink: 0;
      font-size: var(--icon-sm);
      color: var(--muted-foreground);
    }
  }

  .token {
    font-family: var(--font-mono);
    color: var(--foreground);
  }

  .clear {
    display: inline-grid;
    place-items: center;
    inline-size: 20px;
    block-size: 20px;
    padding: 0;
    font-size: var(--icon-sm);
    color: var(--muted-foreground);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--radius-sm);

    &:hover {
      color: var(--foreground);
      background-color: var(--hover-item);
    }

    &:focus-visible {
      outline: 2px solid var(--foreground);
      outline-offset: -2px;
    }
  }

  .actions {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;

    :global(.nds-button) {
      flex-shrink: 0;
      width: auto;
    }
  }

  .status {
    display: flex;
    gap: var(--spacing-sm);
    align-items: center;
    padding: var(--spacing-lg) 0;
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .error {
    padding: var(--spacing-lg) 0;
    font-size: var(--control-font);
    color: var(--danger);
  }
</style>
