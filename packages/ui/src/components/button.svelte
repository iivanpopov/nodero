<script module lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { PolymorphicProps } from "../internal/types"

  export type ButtonProps = HTMLButtonAttributes &
    PolymorphicProps & {
      variant?: "outline" | "ghost"
      size?: "sm" | "md" | "lg"
    }
</script>

<script lang="ts">
  import { mergeProps } from "../internal/merge-props"

  let { render, children, variant = "outline", size = "md", ...external }: ButtonProps = $props()

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    class: "nds-button",
    "data-variant": variant,
    "data-size": size,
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
      height: var(--control-md);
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
        border-color 0.15s;

      & :global([data-icon]) {
        font-size: 1rem;
      }

      &[data-size="sm"] {
        gap: var(--spacing-xs);
        height: var(--control-sm);
        padding-inline: var(--spacing-sm);
        font-size: var(--typography-sm);

        & :global([data-icon]) {
          font-size: var(--icon-sm);
        }
      }

      &[data-size="lg"] {
        height: var(--control-lg);
        padding-inline: var(--spacing-lg);
        font-size: var(--typography-md);

        & :global([data-icon]) {
          font-size: var(--icon-md);
        }
      }

      &[data-variant="outline"] {
        color: var(--foreground);
        border-color: var(--border);

        &:hover {
          border-color: var(--border-highlight);
        }
      }

      &[data-variant="ghost"] {
        color: var(--muted-foreground);

        &:hover,
        &[aria-current="page"],
        &[data-active] {
          color: var(--foreground);
        }

        &[aria-current="page"],
        &[data-active] {
          background-color: var(--surface);
        }
      }
    }
  }
</style>
