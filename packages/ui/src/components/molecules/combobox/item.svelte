<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxItemProps } from "./types"
  import { isActivationKey } from "../../../internal/aria"
  import { mergeProps } from "../../../internal/merge-props"
  import { getComboboxContext, setComboboxItemContext } from "./context"

  const itemId = $props.id()

  let {
    value,
    label,
    keywords = [],
    disabled = false,
    onSelect,
    render,
    children,
    onclick: externalClick,
    onkeydown: externalKeyDown,
    onpointermove: externalPointerMove,
    onmousedown: externalMouseDown,
    ...external
  }: ComboboxItemProps = $props()

  const ctx = getComboboxContext()

  const resolvedLabel = $derived(label ?? value)
  const isSelected = $derived(ctx.value === value)
  const isHighlighted = $derived(ctx.activeItemId === itemId)
  const isVisible = $derived(ctx.matchesItem({ value, label: resolvedLabel, keywords }))

  $effect(() => {
    ctx.registerItem({
      id: itemId,
      value,
      label: resolvedLabel,
      keywords,
      disabled,
    })

    return () => {
      ctx.unregisterItem(itemId)
    }
  })

  setComboboxItemContext({
    get isSelected() {
      return isSelected
    },
  })

  const handleMouseDown: NonNullable<ComboboxItemProps["onmousedown"]> = (event) => {
    // WHY: Keep focus on the search input until click completes so pointer selection does not flicker blur.
    event.preventDefault()
    externalMouseDown?.(event)
  }

  const handlePointerMove: NonNullable<ComboboxItemProps["onpointermove"]> = (event) => {
    if (!disabled) {
      ctx.activeItemId = itemId
    }
    externalPointerMove?.(event)
  }

  const handleClick: NonNullable<ComboboxItemProps["onclick"]> = (event) => {
    if (disabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
    if (event.defaultPrevented) return
    onSelect?.(value)
    ctx.select(value)
  }

  const handleKeyDown: NonNullable<ComboboxItemProps["onkeydown"]> = (event) => {
    if (disabled) {
      if (isActivationKey(event.key)) event.preventDefault()
      return
    }
    externalKeyDown?.(event)
    if (event.defaultPrevented) return
    if (isActivationKey(event.key)) {
      event.preventDefault()
      onSelect?.(value)
      ctx.select(value)
    }
  }

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    id: itemId,
    role: "option",
    tabindex: -1,
    class: "nds-combobox-item",
    hidden: !isVisible || undefined,
    "aria-selected": isSelected ? "true" : "false",
    "aria-disabled": disabled ? "true" : undefined,
    "data-value": value,
    "data-selected": isSelected ? "" : undefined,
    "data-highlighted": isHighlighted ? "" : undefined,
    onmousedown: handleMouseDown,
    onpointermove: handlePointerMove,
    onkeydown: handleKeyDown,
    onclick: handleClick,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}

<style>
  @layer nds {
    :global(.nds-combobox-item) {
      display: flex;
      gap: var(--spacing-sm);
      align-items: center;
      justify-content: space-between;
      width: 100%;
      min-block-size: var(--control-sm);
      padding-inline: var(--spacing-sm);
      font-size: var(--typography-sm);
      line-height: 1;
      letter-spacing: 0.01em;
      color: var(--muted-foreground);
      text-align: start;
      white-space: nowrap;
      cursor: pointer;
      user-select: none;
      background: transparent;
      border: 1px solid transparent;
      border-radius: var(--rounded-md);
      transition:
        color var(--transition-fast),
        background-color var(--transition-fast);

      &[hidden] {
        display: none;
      }

      & :global([data-icon]) {
        flex-shrink: 0;
        font-size: var(--icon-sm);
      }

      &[data-selected] {
        color: var(--foreground);
      }

      &[data-highlighted]:not([aria-disabled="true"]),
      &:focus-visible {
        color: var(--foreground);
        background-color: var(--hover-item);
      }

      &:active:not([aria-disabled="true"]) {
        background-color: var(--active-item);
      }

      &:focus-visible {
        outline: 2px solid var(--border-highlight);
        outline-offset: -2px;
      }

      &[aria-disabled="true"] {
        pointer-events: none;
        opacity: 0.5;
      }
    }
  }
</style>
