<script lang="ts">
  import { Button, Combobox, IconButton } from "@nodero/ui"

  import IconLayers from "~icons/hugeicons/layers-01"
  import IconPlus from "~icons/hugeicons/plus-sign"
  import IconCheck from "~icons/hugeicons/tick-02"
  import IconUnfoldMore from "~icons/hugeicons/unfold-more"

  import { getWorkspaceContext } from "../lib/workspace-context.svelte.ts"

  interface Props {
    activeHref: string
    onSelect: (workspaceId: string) => void
    onCreate: () => void
  }

  let { activeHref, onSelect, onCreate }: Props = $props()

  const workspaceCtx = getWorkspaceContext()
  let combobox = $state<ReturnType<typeof Combobox.Root>>()

  const handleOpenCreateFromDropdown = () => {
    combobox?.close()
    onCreate()
  }
</script>

<div class="root">
  {#if workspaceCtx.activeWorkspace}
    <a href={activeHref} class="link">
      <IconLayers class="icon" />
      <span class="name">{workspaceCtx.activeWorkspace.name}</span>
    </a>

    <Combobox.Root
      bind:this={combobox}
      value={workspaceCtx.activeWorkspaceId ?? ""}
      onValueChange={onSelect}
    >
      <Combobox.Trigger class="trigger" aria-label="Switch workspace">
        {#snippet render(triggerProps)}
          <IconButton {...triggerProps} variant="ghost" size="sm">
            <IconUnfoldMore />
          </IconButton>
        {/snippet}
      </Combobox.Trigger>

      <Combobox.Popup side="bottom" align="start">
        <Combobox.List aria-label="Workspaces">
          {#each workspaceCtx.workspaces as workspace (workspace.id)}
            <Combobox.Item value={String(workspace.id)} label={workspace.name}>
              <span class="option">{workspace.name}</span>
              <Combobox.ItemIndicator>
                <IconCheck />
              </Combobox.ItemIndicator>
            </Combobox.Item>
          {/each}
        </Combobox.List>

        <Combobox.Separator />

        <Button variant="ghost" size="sm" class="action" onclick={handleOpenCreateFromDropdown}>
          <IconPlus />
          Create workspace
        </Button>
      </Combobox.Popup>
    </Combobox.Root>
  {:else}
    <Button variant="ghost" size="sm" class="create" onclick={onCreate}>
      <IconPlus />
      Create workspace
    </Button>
  {/if}
</div>

<style>
  .root {
    display: flex;
    gap: var(--spacing-xs);
    align-items: center;
    min-width: 0;

    :global(.nds-icon-button.trigger) {
      --icon-stroke-width: 1.5;

      font-size: var(--icon-md);
      color: var(--muted-foreground);
    }

    :global(.action) {
      justify-content: flex-start;
      max-width: none;
      padding-inline: var(--spacing-sm);
      color: var(--muted-foreground);
    }

    :global(.create) {
      width: auto;
    }
  }

  .link {
    display: inline-flex;
    gap: var(--spacing-sm);
    align-items: center;
    min-width: 0;
    font-size: 0.875rem;
    color: var(--foreground);
    text-decoration: none;
    border-radius: var(--rounded-md);

    :global(.icon) {
      --icon-stroke-width: 1.4;

      flex-shrink: 0;
      color: var(--muted-foreground);
    }

    &:focus-visible {
      text-decoration: underline;
      text-decoration-color: var(--foreground);
      text-underline-offset: 4px;
      outline: 2px solid transparent;
    }
  }

  .name {
    max-width: 14rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  @media (width < 40rem) {
    .name {
      max-width: 9rem;
    }
  }

  .option {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
  }
</style>
