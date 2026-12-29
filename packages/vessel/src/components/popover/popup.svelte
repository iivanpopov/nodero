<script lang="ts">
  import type { Attachment } from "svelte/attachments"
  import type { HTMLAttributes } from "svelte/elements"
  import { createAttachmentKey } from "svelte/attachments"

  import type { PopoverPopupProps } from "./types"
  import { stopPropagation } from "../../internal/events"
  import { mergeProps } from "../../internal/merge-props"
  import { getPopoverContext } from "./popover.svelte"

  let {
    render,
    children,
    side = "bottom",
    align = "center",
    ontoggle: externalToggle,
    ...external
  }: PopoverPopupProps = $props()

  const ctx = getPopoverContext()

  $effect(() => ctx.sync())

  const popupAttachmentKey = createAttachmentKey()

  const attachPopup: Attachment<HTMLElement> = (node) => {
    ctx.popup = node
    return () => {
      if (ctx.popup === node) ctx.popup = undefined
    }
  }

  const internal: HTMLAttributes<HTMLDivElement> & Record<symbol, Attachment<HTMLElement>> =
    $derived({
      id: ctx.id,
      class: "vsl-popover-popup",
      popover: ctx.mode,
      "data-open": ctx.open ? "" : undefined,
      "data-side": side,
      "data-align": align,
      onpointerdown: stopPropagation,
      onmousedown: stopPropagation,
      onclick: stopPropagation,
      ontoggle: (event) => {
        ctx.handleToggle(event)
        externalToggle?.(event)
      },
      [popupAttachmentKey]: attachPopup,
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
  @layer vessel {
    :global(.vsl-popover-popup) {
      --vessel-popover-offset: 6px;

      flex-direction: column;

      @supports (position-area: block-end) {
        position: fixed;
        inset: auto;
        margin: 0;
        position-try-fallbacks:
          flip-block,
          flip-inline,
          flip-block flip-inline;

        &[data-side="bottom"] {
          margin-top: var(--vessel-popover-offset);
          transform-origin: top;

          &[data-align="start"] {
            justify-self: start;
            position-area: block-end span-inline-end;
          }

          &[data-align="center"] {
            justify-self: anchor-center;
            position-area: block-end;
            position-try-fallbacks:
              flip-block,
              block-end span-inline-start,
              block-end span-inline-end,
              block-start span-inline-start,
              block-start span-inline-end;
          }

          &[data-align="end"] {
            justify-self: end;
            position-area: block-end span-inline-start;
          }
        }

        &[data-side="top"] {
          margin-bottom: var(--vessel-popover-offset);
          transform-origin: bottom;

          &[data-align="start"] {
            justify-self: start;
            position-area: block-start span-inline-end;
          }

          &[data-align="center"] {
            justify-self: anchor-center;
            position-area: block-start;
            position-try-fallbacks:
              flip-block,
              block-start span-inline-start,
              block-start span-inline-end,
              block-end span-inline-start,
              block-end span-inline-end;
          }

          &[data-align="end"] {
            justify-self: end;
            position-area: block-start span-inline-start;
          }
        }

        &[data-side="right"] {
          margin-inline-start: var(--vessel-popover-offset);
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
          margin-inline-end: var(--vessel-popover-offset);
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

      &:popover-open {
        display: flex;
      }
    }
  }
</style>
