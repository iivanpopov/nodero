<script lang="ts">
  import { Button, Code, Empty, Table, Typography } from "@nodero/ui"

  import IconAdd from "~icons/hugeicons/add-01"

  import type { APIKeyDTO } from "#api"

  import CreateApiKeyDialog from "./components/create-api-key-dialog.svelte"
  import DeleteApiKeyDialog from "./components/delete-api-key-dialog.svelte"

  interface Props {
    workspaceId: number
    groupId: number
    apiKeys: APIKeyDTO[]
    onChange: (workspaceId: number, groupId: number) => Promise<void> | void
  }

  let { workspaceId, groupId, apiKeys, onChange }: Props = $props()

  let createDialog = $state<ReturnType<typeof CreateApiKeyDialog>>()

  const dateFormatter = new Intl.DateTimeFormat(undefined, {
    dateStyle: "medium",
  })

  const formatCreatedAt = (value: string) => {
    const date = new Date(value)
    return Number.isNaN(date.getTime()) ? "—" : dateFormatter.format(date)
  }
</script>

<section class="root">
  <div class="header">
    <Typography variant="body">
      {#snippet render(props)}
        <h2 {...props}>API keys</h2>
      {/snippet}
    </Typography>

    <Button variant="primary" size="sm" class="action" onclick={() => createDialog?.open()}>
      <IconAdd data-icon />
      Create API key
    </Button>
  </div>

  {#if apiKeys.length === 0}
    <Empty.Root variant="dashed">
      <Empty.Description>No API keys yet.</Empty.Description>
    </Empty.Root>
  {:else}
    <Table.Root label="API keys" class="api-keys">
      <Table.Content>
        <Table.Header>
          <Table.Row>
            <Table.Head>Key</Table.Head>
            <Table.Head>Note</Table.Head>
            <Table.Head>Created</Table.Head>
            <Table.Head align="end">Actions</Table.Head>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {#each apiKeys as apiKey (apiKey.id)}
            <Table.Row class="row">
              <Table.Cell class="cell-key">
                <Code class="chip">{apiKey.key_prefix}…</Code>
              </Table.Cell>
              <Table.Cell class="cell-note">
                {#if apiKey.note}
                  <span class="value">{apiKey.note}</span>
                {:else}
                  <span class="muted">—</span>
                {/if}
              </Table.Cell>
              <Table.Cell class="cell-date">
                <span class="date">{formatCreatedAt(apiKey.created_at)}</span>
              </Table.Cell>
              <Table.Cell align="end" class="cell-actions">
                <div class="actions">
                  <DeleteApiKeyDialog {workspaceId} {apiKey} onDeleted={onChange} />
                </div>
              </Table.Cell>
            </Table.Row>
          {/each}
        </Table.Body>
      </Table.Content>
    </Table.Root>
  {/if}
</section>

<CreateApiKeyDialog bind:this={createDialog} {workspaceId} {groupId} onCreated={onChange} />

<style>
  .root {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-md);
  }

  .header {
    display: flex;
    gap: var(--spacing-lg);
    align-items: center;
    justify-content: space-between;

    :global(.action) {
      flex-shrink: 0;
      width: auto;
    }
  }

  .value {
    color: var(--foreground);
  }

  .muted {
    color: var(--muted-foreground);
  }

  .date {
    color: var(--muted-foreground);
    white-space: nowrap;
  }

  .actions {
    display: flex;
    justify-content: flex-end;
  }

  @media (width < 40rem) {
    .root :global(.api-keys table),
    .root :global(.api-keys tbody) {
      display: block;
      inline-size: 100%;
    }

    .root :global(.api-keys thead) {
      display: none;
    }

    .root :global(.api-keys .row) {
      display: grid;
      grid-template-areas:
        "key actions"
        "date note";
      grid-template-columns: minmax(0, 1fr) auto;
      gap: 6px var(--spacing-sm);
      align-items: center;
      padding: 12px 14px;
      border-block-end: 1px solid var(--border);

      &:last-child {
        border-block-end: 0;
      }
    }

    .root :global(.api-keys td) {
      display: flex;
      align-items: center;
      min-inline-size: 0;
      padding: 0;
      border: 0;
    }

    .root :global(.api-keys .cell-key) {
      grid-area: key;
    }

    .root :global(.api-keys .chip) {
      max-inline-size: 100%;
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .root :global(.api-keys .cell-actions) {
      grid-area: actions;
      justify-content: flex-end;
    }

    .root :global(.api-keys .cell-date) {
      grid-area: date;
      font-size: 0.75rem;
    }

    .root :global(.api-keys .cell-note) {
      grid-area: note;
      justify-content: flex-end;
      font-size: 0.75rem;
      color: var(--muted-foreground);
    }
  }
</style>
