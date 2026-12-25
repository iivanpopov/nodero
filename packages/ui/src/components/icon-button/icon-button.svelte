<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { IconButtonProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let {
    render,
    children,
    variant = "ghost",
    size = "md",
    onclick: externalClick,
    onkeydown: externalKeyDown,
    ...external
  }: IconButtonProps = $props()

  let isAriaDisabled = $derived(
    external["aria-disabled"] === true || external["aria-disabled"] === "true",
  )

  const handleClick: NonNullable<IconButtonProps["onclick"]> = (event) => {
    if (isAriaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<IconButtonProps["onkeydown"]> = (event) => {
    if (isAriaDisabled && (event.key === "Enter" || event.key === " ")) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    class: "nds-icon-button",
    "data-variant": variant,
    "data-size": size,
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
    :global(.nds-icon-button) {
      display: inline-grid;
      flex-shrink: 0;
      place-items: center;
      min-inline-size: var(--control-md);
      min-block-size: var(--control-md);
      font-size: var(--icon-md);
      color: var(--foreground);
      text-decoration: none;
      cursor: pointer;
      background: transparent;
      border: 1px solid transparent;
      border-radius: var(--rounded-md);
      transition:
        color 0.15s,
        background-color 0.15s,
        border-color 0.15s,
        scale 0.15s;

      &[data-size="sm"] {
        min-inline-size: var(--control-sm);
        min-block-size: var(--control-sm);
        font-size: var(--icon-sm);
      }

      &[data-size="lg"] {
        min-inline-size: var(--control-lg);
        min-block-size: var(--control-lg);
        font-size: var(--icon-lg);
      }

      &:disabled,
      &[aria-disabled="true"] {
        pointer-events: none;
        opacity: 0.5;
      }

      &:active:not(:disabled, [aria-disabled="true"]) {
        @media (prefers-reduced-motion: no-preference) {
          scale: 0.96;
        }
      }

      &[data-variant="outline"] {
        color: var(--foreground);
        border-color: var(--border);

        &:hover:not(:disabled, [aria-disabled="true"]) {
          border-color: var(--border-highlight);
        }
      }

      &[data-variant="ghost"] {
        color: var(--muted-foreground);

        &:hover:not(:disabled, [aria-disabled="true"]),
        &[aria-current="page"],
        &[data-active] {
          color: var(--foreground);
        }

        &:hover:not(:disabled, [aria-disabled="true"]) {
          background-color: color-mix(in oklab, var(--foreground) 6%, transparent);
        }

        &[aria-current="page"],
        &[data-active] {
          background-color: var(--surface);
        }
      }
    }
  }
</style>
