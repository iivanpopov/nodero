<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"
  import { mergeProps } from "@iivanpopov/vessel"

  import type { InputGroupRootProps } from "./types"

  let {
    size = "md",
    variant = "outline",
    invalid = false,
    disabled = false,
    render,
    children,
    ...external
  }: InputGroupRootProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "group",
    class: "nds-input-group",
    "data-size": size,
    "data-variant": variant,
    "data-invalid": invalid ? "" : undefined,
    "data-disabled": disabled ? "" : undefined,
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
    :global {
      .nds-input-group {
        --input-group-height: var(--control-md);
        --input-group-font: var(--control-font);
        --input-group-px: var(--spacing-md);

        display: flex;
        gap: var(--spacing-sm);
        align-items: center;
        width: 100%;
        min-block-size: var(--input-group-height);
        padding-inline: var(--input-group-px);
        font-size: var(--input-group-font);
        color: var(--foreground);
        background-color: var(--background);
        border: 1px solid var(--border);
        border-radius: var(--rounded-md);
        transition:
          border-color var(--transition-fast),
          background-color var(--transition-fast);

        &[data-size="sm"] {
          --input-group-height: var(--control-sm);
          --input-group-font: var(--typography-sm);
          --input-group-px: var(--spacing-sm);
        }

        &[data-size="lg"] {
          --input-group-height: var(--control-lg);
          --input-group-font: var(--typography-md);
          --input-group-px: var(--spacing-lg);
        }

        &:has(> .nds-input-group-addon[data-align="start"]) {
          padding-inline-start: var(--spacing-xs);
        }

        &:has(> .nds-input-group-addon[data-align="end"]) {
          padding-inline-end: var(--spacing-xs);
        }

        &:hover:not([data-disabled], :has(:focus-visible)) {
          border-color: var(--border-highlight);
        }

        &:has(.nds-input-group-control:focus-visible) {
          outline: 2px solid transparent;
          background-color: var(--hover-subtle);
          border-color: var(--foreground);
        }

        &[data-invalid],
        &:has([aria-invalid="true"], :user-invalid) {
          border-color: var(--danger);
        }

        &[data-variant="ghost"] {
          background-color: transparent;
          border-color: transparent;

          &[data-invalid],
          &:has([aria-invalid="true"], :user-invalid) {
            border-color: var(--danger);
          }

          &:has(.nds-input-group-control:focus-visible) {
            background-color: var(--hover-subtle);
            border-color: var(--foreground);
          }

          &:hover:not([data-disabled], :has(:focus-visible)) {
            background-color: var(--hover-subtle);
            border-color: transparent;
          }
        }

        &[data-disabled] {
          cursor: auto;
          opacity: 0.5;
        }
      }
    }
  }
</style>
