<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { MenuItemProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../../internal/aria"
  import { mergeProps } from "../../../internal/merge-props"

  let {
    render,
    children,
    variant = "default",
    onclick: externalClick,
    onkeydown: externalKeyDown,
    ...external
  }: MenuItemProps = $props()

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleClick: NonNullable<MenuItemProps["onclick"]> = (event) => {
    if (ariaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<MenuItemProps["onkeydown"]> = (event) => {
    if (ariaDisabled && isActivationKey(event.key)) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const internal: HTMLButtonAttributes = $derived({
    type: render ? undefined : "button",
    role: "menuitem",
    class: "nds-menu-item",
    "data-variant": variant,
    onclick: handleClick,
    onkeydown: handleKeyDown,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <button {...merged}>
    {@render children?.()}
  </button>
{/if}

<style>
  @layer nds {
    :global(.nds-menu-item) {
      display: flex;
      gap: var(--spacing-sm);
      align-items: center;
      width: 100%;
      min-block-size: var(--control-sm);
      padding-inline: var(--spacing-sm);
      font-size: var(--typography-sm);
      line-height: 1;
      letter-spacing: 0.01em;
      color: var(--muted-foreground);
      text-align: start;
      white-space: nowrap;
      text-decoration: none;
      cursor: pointer;
      background: transparent;
      border: 1px solid transparent;
      border-radius: var(--rounded-md);
      transition:
        color var(--transition-fast),
        background-color var(--transition-fast),
        border-color var(--transition-fast);

      & :global([data-icon]) {
        font-size: var(--icon-sm);
      }

      &:hover:not(:disabled, [aria-disabled="true"]),
      &:focus-visible {
        color: var(--foreground);
        background-color: var(--hover-item);
      }

      &:active:not(:disabled, [aria-disabled="true"]) {
        background-color: var(--active-item);
      }

      &:focus-visible {
        outline: 2px solid var(--border-highlight);
        outline-offset: -2px;
      }

      &:disabled,
      &[aria-disabled="true"] {
        pointer-events: none;
        opacity: 0.5;
      }

      &[data-variant="danger"] {
        color: var(--danger);

        &:hover:not(:disabled, [aria-disabled="true"]),
        &:focus-visible {
          color: var(--danger);
          background-color: var(--danger-hover);
        }

        &:active:not(:disabled, [aria-disabled="true"]) {
          background-color: var(--danger-active);
        }
      }
    }
  }
</style>
