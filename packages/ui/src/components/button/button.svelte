<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ButtonProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { Spinner } from "../spinner"

  let {
    render,
    children,
    variant = "outline",
    size = "md",
    loading = false,
    disabled,
    onclick: externalClick,
    onkeydown: externalKeyDown,
    ...external
  }: ButtonProps = $props()

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleClick: NonNullable<ButtonProps["onclick"]> = (event) => {
    if (ariaDisabled || loading) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<ButtonProps["onkeydown"]> = (event) => {
    if ((ariaDisabled || loading) && isActivationKey(event.key)) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    class: "nds-button",
    disabled: disabled || loading || undefined,
    "aria-busy": loading ? "true" : undefined,
    "data-variant": variant,
    "data-size": size,
    "data-loading": loading ? "" : undefined,
    onclick: handleClick,
    onkeydown: handleKeyDown,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <button {...merged}>
    {#if loading}
      <span class="nds-button-spinner">
        <Spinner size={size === "lg" ? "md" : "sm"} />
      </span>
    {/if}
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
      font-size: var(--control-font);
      line-height: 1;
      color: var(--foreground);
      white-space: nowrap;
      text-decoration: none;
      cursor: pointer;
      background: transparent;
      border: 1px solid transparent;
      border-radius: var(--rounded-md);
      transition:
        color var(--transition-fast),
        background-color var(--transition-fast),
        border-color var(--transition-fast),
        scale var(--transition-fast);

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

      &:focus-visible {
        outline: 2px solid var(--border-highlight);
        outline-offset: 2px;
      }

      &:disabled,
      &[aria-disabled="true"] {
        pointer-events: none;
        opacity: 0.5;
      }

      &[data-loading] {
        opacity: 0.8;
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

      &[data-variant="danger"] {
        color: var(--danger);
        border-color: var(--danger-border);

        &:hover:not(:disabled, [aria-disabled="true"]),
        &:focus-visible {
          color: var(--danger);
          background-color: var(--danger-hover);
          border-color: var(--danger);
        }

        &:active:not(:disabled, [aria-disabled="true"]) {
          background-color: var(--danger-active);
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
          background-color: var(--hover-subtle);
        }

        &[aria-current="page"],
        &[data-active] {
          background-color: var(--surface);
        }
      }
    }

    .nds-button-spinner {
      display: inline-flex;
      flex-shrink: 0;
      align-items: center;
      opacity: 1;
      transition:
        opacity var(--transition-fast) ease,
        scale var(--transition-fast) ease;

      @starting-style {
        opacity: 0;
        scale: 0.7;
      }
    }

    @media (prefers-reduced-motion: reduce) {
      .nds-button-spinner {
        transition: none;
      }
    }
  }
</style>
