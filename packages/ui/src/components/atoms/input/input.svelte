<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { InputProps } from "./types"

  let {
    value = $bindable(""),
    size = "md",
    variant = "default",
    type = "text",
    render,
    ...external
  }: InputProps = $props()

  const internal: HTMLInputAttributes = $derived({
    type,
    class: "nds-input",
    "data-size": size,
    "data-variant": variant,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <input {...merged} bind:value />
{/if}

<style>
  @layer nds {
    :global(.nds-input) {
      width: 100%;
      min-block-size: var(--control-md);
      padding-inline: var(--spacing-md);
      font: inherit;
      font-size: var(--control-font);
      line-height: 1.5;
      color: var(--foreground);
      background-color: var(--control);
      border: 1px solid var(--border-control);
      border-radius: var(--radius-md);
      transition:
        border-color var(--transition-fast),
        background-color var(--transition-fast);

      &::placeholder {
        color: var(--muted-foreground);
      }

      &[data-size="sm"] {
        min-block-size: var(--control-sm);
        padding-inline: var(--spacing-sm);
        font-size: var(--typography-sm);
      }

      &[data-size="lg"] {
        min-block-size: var(--control-lg);
        padding-inline: var(--spacing-lg);
        font-size: var(--control-font);
      }

      &:hover:not(:disabled, [aria-disabled="true"], :focus-visible) {
        border-color: var(--border-highlight);
      }

      &:focus,
      &:focus-visible {
        outline: none;
        border-color: var(--focus-border);
        box-shadow: var(--focus-ring);
      }

      &:user-invalid,
      &[aria-invalid="true"] {
        border-color: var(--danger);
      }

      &[data-variant="ghost"] {
        background-color: transparent;
        border-color: transparent;

        &:focus,
        &:focus-visible {
          background-color: var(--hover-subtle);
          border-color: var(--focus-border);
          box-shadow: var(--focus-ring);
        }

        &:user-invalid,
        &[aria-invalid="true"] {
          border-color: var(--danger);
        }

        &:hover:not(:disabled, [aria-disabled="true"], :focus-visible) {
          background-color: var(--hover-subtle);
          border-color: transparent;
        }
      }

      &:disabled {
        pointer-events: none;
        opacity: 0.5;
      }

      &[aria-disabled="true"] {
        cursor: auto;
        opacity: 0.5;
      }

      @media (pointer: coarse) {
        font-size: max(1rem, 1em);
      }
    }
  }
</style>
