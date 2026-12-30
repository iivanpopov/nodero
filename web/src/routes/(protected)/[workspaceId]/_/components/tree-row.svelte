<script lang="ts">
  import type { Snippet } from "svelte"
  import { Tooltip } from "@nodero/ui"

  import IconChevron from "~icons/hugeicons/arrow-right-01"

  import type { IconDTO } from "#api"

  import RuleIcon from "./rule-icon.svelte"

  interface Props {
    depth: number
    name: string
    icon?: IconDTO
    hasChildren?: boolean
    expanded?: boolean
    disabled?: boolean
    dimmed?: boolean
    highlighted?: boolean
    tooltip?: string
    onToggle?: () => void
    onLabelClick?: () => void
    checkbox?: Snippet
    trailing?: Snippet
  }

  let {
    depth,
    name,
    icon,
    hasChildren = false,
    expanded = false,
    disabled = false,
    dimmed = false,
    highlighted = false,
    tooltip,
    onToggle,
    onLabelClick,
    checkbox,
    trailing,
  }: Props = $props()

  const guides = $derived(Array.from({ length: depth }, (_, index) => index))
</script>

<div
  class="root"
  style={`--depth: ${depth}`}
  data-dimmed={dimmed ? "" : undefined}
  data-highlighted={highlighted ? "" : undefined}
>
  {#each guides as guideDepth (guideDepth)}
    <span class="guide" aria-hidden="true" style={`--guide-depth: ${guideDepth}`}></span>
  {/each}

  <div class="chevronSlot">
    {#if hasChildren}
      <button
        type="button"
        class="chevronButton"
        aria-expanded={expanded}
        aria-label={`Toggle ${name}`}
        onclick={onToggle}
      >
        <IconChevron class="chevron" data-open={expanded ? "" : undefined} aria-hidden="true" />
      </button>
    {/if}
  </div>

  {#if checkbox}
    <div class="checkSlot">
      {@render checkbox()}
    </div>
  {/if}

  {#if onLabelClick}
    <button type="button" class="content" onclick={onLabelClick}>
      {#if icon}
        <span class="artwork" data-disabled={disabled ? "" : undefined}>
          <RuleIcon {icon} size="sm" />
        </span>
      {/if}
      <span class="name" data-disabled={disabled ? "" : undefined}>{name}</span>
    </button>
  {:else}
    <div class="content">
      {#if icon}
        <span class="artwork" data-disabled={disabled ? "" : undefined}>
          <RuleIcon {icon} size="sm" />
        </span>
      {/if}
      {#if tooltip}
        <Tooltip.Trigger content={tooltip}>
          {#snippet render(tooltipProps)}
            <span {...tooltipProps} class="name" data-disabled={disabled ? "" : undefined}>
              {name}
            </span>
          {/snippet}
        </Tooltip.Trigger>
      {:else}
        <span class="name" data-disabled={disabled ? "" : undefined}>{name}</span>
      {/if}
    </div>
  {/if}

  {#if trailing}
    <div class="trailing">
      {@render trailing()}
    </div>
  {/if}
</div>

<style>
  .root {
    --tree-indent: 16px;
    --tree-chevron: 16px;
    --tree-icon: 16px;
    --tree-gap: 6px;
    --tree-row-pad-x: 8px;
    --tree-tool-opacity: 0;

    position: relative;
    display: flex;
    gap: var(--tree-gap);
    align-items: center;
    inline-size: 100%;
    min-inline-size: 0;
    min-block-size: 32px;
    padding-inline: calc(var(--tree-row-pad-x) + var(--depth, 0) * var(--tree-indent))
      var(--tree-row-pad-x);
    border-radius: var(--radius-sm);
    transition:
      background-color var(--transition-fast) ease,
      opacity var(--transition-fast) ease;

    &:hover {
      background-color: var(--hover);
    }

    &[data-highlighted] {
      background-color: var(--brand-tint);
    }

    &[data-dimmed] {
      opacity: 0.35;

      &:hover {
        opacity: 0.8;
      }
    }

    &:hover,
    &:focus-within {
      --tree-tool-opacity: 1;
    }

    @media (width < 40rem) {
      --tree-indent: 14px;
    }
  }

  .guide {
    position: absolute;
    inset-block: 0;
    inset-inline-start: calc(
      var(--tree-row-pad-x) + var(--guide-depth, 0) * var(--tree-indent) + var(--tree-chevron) / 2
    );
    inline-size: 1px;
    pointer-events: none;
    background-color: var(--border);
  }

  .chevronSlot {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    inline-size: var(--tree-chevron);
    block-size: var(--tree-chevron);
  }

  .chevronButton {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    inline-size: 100%;
    block-size: 100%;
    padding: 0;
    color: var(--muted-foreground);
    cursor: pointer;
    background: transparent;
    border: 0;
    border-radius: var(--radius-sm);

    &:hover {
      color: var(--foreground);
    }

    &:focus-visible {
      outline: 2px solid transparent;
      box-shadow: var(--focus-ring);
    }

    :global(.chevron) {
      font-size: var(--icon-sm);
      transition: rotate var(--transition-fast) ease;

      &[data-open] {
        rotate: 90deg;
      }
    }
  }

  .checkSlot {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    inline-size: var(--tree-icon);
    block-size: var(--tree-icon);
  }

  .content {
    display: flex;
    flex: 1;
    gap: var(--tree-gap);
    align-items: center;
    min-inline-size: 0;
    padding: 0;
    font: inherit;
    color: var(--foreground);
    text-align: start;
    user-select: none;
    background: transparent;
    border: 0;
    border-radius: var(--radius-sm);

    &:is(button) {
      cursor: pointer;
    }

    &:is(button):focus-visible {
      outline: 2px solid transparent;
      box-shadow: var(--focus-ring);
    }
  }

  .artwork {
    display: inline-flex;
    flex-shrink: 0;
    align-items: center;
    justify-content: center;
    inline-size: var(--tree-icon);
    block-size: var(--tree-icon);

    &[data-disabled] {
      opacity: 0.45;
    }
  }

  .name {
    flex: 1;
    min-inline-size: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: var(--typography-sm);
    font-weight: 500;
    color: var(--foreground);
    white-space: nowrap;

    &[data-disabled] {
      color: var(--muted-foreground);
      text-decoration: line-through;
    }
  }

  .trailing {
    display: inline-flex;
    flex-shrink: 0;
    gap: var(--spacing-xs);
    align-items: center;
  }

  @media (prefers-reduced-motion: reduce) {
    .chevronButton :global(.chevron) {
      transition: none;
    }
  }
</style>
