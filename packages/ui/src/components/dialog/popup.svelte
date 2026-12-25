<script lang="ts">
  import type { HTMLDialogAttributes } from "svelte/elements"

  import type { DialogPopupProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getDialogContext } from "./context"

  let { render, children, ...external }: DialogPopupProps = $props()

  const ctx = getDialogContext()

  const internal: HTMLDialogAttributes = $derived({
    id: ctx.id,
    class: "nds-dialog-popup",
    closedby: ctx.closedby,
    "aria-labelledby": ctx.hasTitle ? ctx.titleId : undefined,
    "aria-describedby": ctx.hasDescription ? ctx.descriptionId : undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <dialog {...merged}>
    {@render children?.()}
  </dialog>
{/if}

<style>
  @layer nds {
    :global(.nds-dialog-popup) {
      flex-direction: column;
      gap: var(--spacing-md);
      width: min(calc(100% - var(--spacing-2xl)), 28rem);
      max-height: calc(100dvh - var(--spacing-2xl));
      padding: var(--spacing-lg);
      margin: auto;
      overflow-y: auto;
      overscroll-behavior: contain;
      color: var(--foreground);
      background-color: var(--surface);
      border: 1px solid var(--border);
      border-radius: var(--rounded-lg);
      box-shadow: var(--shadow-overlay);
      opacity: 0;
      transition-timing-function: ease-out;
      transition-duration: 0.15s;
      transition-property: opacity, translate, scale, overlay, display;
      transition-behavior: allow-discrete;

      @media (prefers-reduced-motion: no-preference) {
        translate: 0 var(--spacing-sm);
        scale: 0.98;
      }

      &[open] {
        display: flex;
        opacity: 1;

        @starting-style {
          opacity: 0;
        }

        @media (prefers-reduced-motion: no-preference) {
          translate: 0 0;
          scale: 1;

          @starting-style {
            translate: 0 var(--spacing-sm);
            scale: 0.98;
          }
        }
      }

      &:focus-visible {
        outline: 2px solid var(--border-highlight);
        outline-offset: 2px;
      }

      &::backdrop {
        overflow: hidden;
        overscroll-behavior: contain;
        background-color: rgb(0 0 0 / 0);
        transition-timing-function: ease-out;
        transition-duration: 0.15s;
        transition-property: background-color, overlay, display;
        transition-behavior: allow-discrete;
      }

      &:modal::backdrop {
        background-color: rgb(0 0 0 / 0.5);

        @starting-style {
          background-color: rgb(0 0 0 / 0);
        }
      }
    }

    @media (prefers-reduced-motion: reduce) {
      :global(.nds-dialog-popup),
      :global(.nds-dialog-popup::backdrop) {
        transition-duration: 0.1s;
      }
    }
  }
</style>
