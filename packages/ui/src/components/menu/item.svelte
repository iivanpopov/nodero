<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { MenuItemProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let {
    render,
    children,
    variant = "default",
    onclick: externalClick,
    onkeydown: externalKeyDown,
    ...external
  }: MenuItemProps = $props()

  let isAriaDisabled = $derived(
    external["aria-disabled"] === true || external["aria-disabled"] === "true",
  )

  const handleClick: NonNullable<MenuItemProps["onclick"]> = (event) => {
    if (isAriaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<MenuItemProps["onkeydown"]> = (event) => {
    if (isAriaDisabled && (event.key === "Enter" || event.key === " ")) {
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
        color 0.15s,
        background-color 0.15s,
        border-color 0.15s;

      & :global([data-icon]) {
        font-size: var(--icon-sm);
      }

      &:hover:not(:disabled, [aria-disabled="true"]),
      &:focus-visible {
        color: var(--foreground);
        background-color: color-mix(in oklab, var(--foreground) 10%, transparent);
      }

      &:active:not(:disabled, [aria-disabled="true"]) {
        background-color: color-mix(in oklab, var(--foreground) 14%, transparent);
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
        &:hover:not(:disabled, [aria-disabled="true"]),
        &:focus-visible {
          color: var(--danger);
          background-color: color-mix(in oklab, var(--danger) 12%, transparent);
        }

        &:active:not(:disabled, [aria-disabled="true"]) {
          background-color: color-mix(in oklab, var(--danger) 18%, transparent);
        }
      }
    }
  }
</style>
