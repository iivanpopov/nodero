<script lang="ts">
  import { page } from "$app/state"
  import { Button } from "@nodero/ui"

  import IconPanelLeft from "~icons/hugeicons/panel-left"

  import { getWorkspaceNavItems, isNavItemActive } from "../lib/navigation.ts"
  import { getWorkspaceContext } from "../lib/workspace-context.svelte.ts"

  let isExpanded = $state(false)

  const workspaceCtx = getWorkspaceContext()

  const navItems = $derived(getWorkspaceNavItems(workspaceCtx.activeWorkspaceId))
</script>

<aside class="root" data-expanded={isExpanded || undefined}>
  <nav aria-label="Primary">
    <ul class="list">
      {#each navItems as item (item.href)}
        <li>
          <Button variant="ghost" class="item">
            {#snippet render(props)}
              <a
                {...props}
                href={item.href}
                aria-current={
                  isNavItemActive(page.url.pathname, item.href, item.isHome) ? "page" : null
                }
              >
                <item.icon class="icon" />
                <span class="label">{item.label}</span>
              </a>
            {/snippet}
          </Button>
        </li>
      {/each}
    </ul>
  </nav>

  <Button
    variant="ghost"
    class="item toggle"
    aria-label={isExpanded ? "Collapse sidebar" : "Expand sidebar"}
    aria-expanded={isExpanded}
    onclick={() => (isExpanded = !isExpanded)}
  >
    <IconPanelLeft class="icon" />
    <span class="label">
      {isExpanded ? "Collapse" : "Expand"}
    </span>
  </Button>
</aside>

<style>
  .label {
    overflow: hidden;
    text-overflow: ellipsis;
    line-height: 1.5;
    opacity: 0;
    transition: opacity 0.12s ease;
  }

  .root {
    display: flex;
    flex-direction: column;
    grid-area: aside;
    gap: var(--spacing-xs);
    padding: var(--spacing-sm);
    overflow: hidden auto;
    border-inline-end: 1px solid var(--border);

    &[data-expanded] .label {
      opacity: 1;
    }

    :global(.item) {
      justify-content: flex-start;
      padding-inline: 8px;
      overflow: hidden;

      :global(.icon) {
        flex-shrink: 0;
        font-size: var(--icon-md);
      }
    }

    :global(.toggle) {
      flex-shrink: 0;
      margin-block-start: auto;
    }
  }

  .list {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    list-style: none;
  }

  @media (width < 48rem) {
    .root {
      display: none;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .label {
      transition: none;
    }
  }
</style>
