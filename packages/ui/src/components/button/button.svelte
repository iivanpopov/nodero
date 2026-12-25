<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ButtonProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"

  let {
    render,
    children,
    variant = "outline",
    size = "md",
    onclick: externalClick,
    onkeydown: externalKeyDown,
    ...external
  }: ButtonProps = $props()

  let isAriaDisabled = $derived(
    external["aria-disabled"] === true || external["aria-disabled"] === "true",
  )

  const handleClick: NonNullable<ButtonProps["onclick"]> = (event) => {
    if (isAriaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<ButtonProps["onkeydown"]> = (event) => {
    if (isAriaDisabled && (event.key === "Enter" || event.key === " ")) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    class: "nds-button",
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
    :global(.nds-button) {
      display: flex;
      gap: var(--spacing-sm);
      align-items: center;
      justify-content: center;
      width: 100%;
      max-width: 18rem;
      min-block-size: var(--control-md);
      padding-inline: var(--spacing-md);
      font-size: 0.875rem;
      line-height: 1;
      color: var(--foreground);
      white-space: nowrap;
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

      & :global([data-icon]) {
        font-size: 1rem;
      }

      & :global([data-variant]) {
        color: inherit;
      }

      &[data-size="sm"] {
        gap: var(--spacing-xs);
        min-block-size: var(--control-sm);
        padding-inline: var(--spacing-sm);
        font-size: var(--typography-sm);

        & :global([data-icon]) {
          font-size: var(--icon-sm);
        }
      }

      &[data-size="lg"] {
        min-block-size: var(--control-lg);
        padding-inline: var(--spacing-lg);
        font-size: var(--typography-md);

        & :global([data-icon]) {
          font-size: var(--icon-md);
        }
      }

      &:disabled,
      &[aria-disabled="true"] {
        pointer-events: none;
        opacity: 0.5;
      }

      &:active:not(:disabled, [aria-disabled="true"]) {
        @media (prefers-reduced-motion: no-preference) {
          scale: 0.98;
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
