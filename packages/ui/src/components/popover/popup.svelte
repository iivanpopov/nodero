<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { PopoverPopupProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getPopoverContext } from "./context"

  let {
    render,
    children,
    side = "bottom",
    align = "center",
    sideOffset,
    ...external
  }: PopoverPopupProps = $props()

  const ctx = getPopoverContext()

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    id: ctx.id,
    class: "nds-popover-popup",
    popover: ctx.mode,
    "data-side": side,
    "data-align": align,
    "aria-labelledby": ctx.hasTitle ? ctx.titleId : undefined,
    "aria-describedby": ctx.hasDescription ? ctx.descriptionId : undefined,
    style: sideOffset === undefined ? undefined : `--nds-popover-offset: ${sideOffset}px;`,
    ontoggle: (event: ToggleEvent) => {
      ctx.isOpen = event.newState === "open"
    },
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
    :global(.nds-popover-popup) {
      --nds-popover-offset: 6px;

      flex-direction: column;
      gap: var(--spacing-xs);
      max-width: min(calc(100dvw - var(--spacing-lg)), 24rem);
      max-height: calc(100dvh - var(--spacing-lg));
      padding: var(--spacing-md);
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
      transition-property: opacity, scale, overlay, display;
      transition-behavior: allow-discrete;

      @media (prefers-reduced-motion: no-preference) {
        scale: 0.97;
      }

      @supports (position-area: block-end) {
        position: fixed;
        inset: auto;
        margin: 0;
        position-try-fallbacks:
          flip-block,
          flip-inline,
          flip-block flip-inline;

        &[data-side="bottom"] {
          margin-top: var(--nds-popover-offset);
          transform-origin: top;

          &[data-align="start"] {
            justify-self: start;
            position-area: block-end span-inline-end;
          }

          &[data-align="center"] {
            justify-self: anchor-center;
            position-area: block-end;
            position-try-fallbacks: flip-block;
          }

          &[data-align="end"] {
            justify-self: end;
            position-area: block-end span-inline-start;
          }
        }

        &[data-side="top"] {
          margin-bottom: var(--nds-popover-offset);
          transform-origin: bottom;

          &[data-align="start"] {
            justify-self: start;
            position-area: block-start span-inline-end;
          }

          &[data-align="center"] {
            justify-self: anchor-center;
            position-area: block-start;
            position-try-fallbacks: flip-block;
          }

          &[data-align="end"] {
            justify-self: end;
            position-area: block-start span-inline-start;
          }
        }

        &[data-side="right"] {
          margin-inline-start: var(--nds-popover-offset);
          transform-origin: left;

          &[data-align="start"] {
            align-self: start;
            position-area: inline-end span-block-end;
          }

          &[data-align="center"] {
            align-self: anchor-center;
            position-area: inline-end;
            position-try-fallbacks: flip-inline;
          }

          &[data-align="end"] {
            align-self: end;
            position-area: inline-end span-block-start;
          }
        }

        &[data-side="left"] {
          margin-inline-end: var(--nds-popover-offset);
          transform-origin: right;

          &[data-align="start"] {
            align-self: start;
            position-area: inline-start span-block-end;
          }

          &[data-align="center"] {
            align-self: anchor-center;
            position-area: inline-start;
            position-try-fallbacks: flip-inline;
          }

          &[data-align="end"] {
            align-self: end;
            position-area: inline-start span-block-start;
          }
        }
      }

      &:focus-visible {
        outline: 2px solid var(--border-highlight);
        outline-offset: 2px;
      }

      &:popover-open {
        display: flex;
        opacity: 1;

        @starting-style {
          opacity: 0;
        }

        @media (prefers-reduced-motion: no-preference) {
          scale: 1;

          @starting-style {
            scale: 0.97;
          }
        }
      }
    }

    @media (prefers-reduced-motion: reduce) {
      :global(.nds-popover-popup) {
        transition-duration: 0.1s;
      }
    }
  }
</style>
