<script lang="ts">
  import { Button, Table, Typography } from "@nodero/ui"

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
        <h3 {...props}>API keys</h3>
      {/snippet}
    </Typography>

    <Button variant="brand" size="sm" class="action" onclick={() => createDialog?.open()}>
      <IconAdd data-icon />
      Create API key
    </Button>
  </div>

  {#if apiKeys.length === 0}
    <p class="empty">No API keys yet.</p>
  {:else}
    <Table.Root label="API keys">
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
            <Table.Row>
              <Table.Cell>
                <code class="key">{apiKey.key_prefix}…</code>
              </Table.Cell>
              <Table.Cell>
                {#if apiKey.note}
                  <span class="value">{apiKey.note}</span>
                {:else}
                  <span class="muted">—</span>
                {/if}
              </Table.Cell>
              <Table.Cell>
                <span class="date">{formatCreatedAt(apiKey.created_at)}</span>
              </Table.Cell>
              <Table.Cell align="end">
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

  .empty {
    font-size: var(--control-font);
    color: var(--muted-foreground);
  }

  .key {
    font-family: var(--font-mono);
    font-size: var(--typography-sm);
    color: var(--foreground);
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
</style>
