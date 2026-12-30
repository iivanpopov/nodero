<script lang="ts">
  import type { Attachment } from "svelte/attachments"
  import type { HTMLDialogAttributes } from "svelte/elements"
  import { createAttachmentKey } from "svelte/attachments"

  import type { DrawerPopupProps } from "./types"
  import { stopPropagation } from "../../internal/events"
  import { mergeProps } from "../../internal/merge-props"
  import { getDrawerContext } from "./drawer.svelte"

  let {
    render,
    children,
    onclick: externalClick,
    oncancel: externalCancel,
    onclose: externalClose,
    ...external
  }: DrawerPopupProps = $props()

  const ctx = getDrawerContext()

  const dialogAttachmentKey = createAttachmentKey()

  const attachDialog: Attachment<HTMLDialogElement> = (node) => {
    ctx.dialog = node
    ctx.scroller = node.querySelector<HTMLElement>('[data-slot="scroller"]') ?? undefined
    ctx.sheet = node.querySelector<HTMLElement>('[data-slot="sheet"]') ?? undefined

    return () => {
      if (ctx.dialog === node) {
        ctx.dialog = undefined
        ctx.scroller = undefined
        ctx.sheet = undefined
      }
    }
  }

  $effect(() => {
    const root = ctx.dialog
    const sheet = ctx.sheet
    if (!root || !sheet) return
    const visibleThreshold = 1 / window.innerWidth
    // WHY: Ignore off-screen intersections until the drawer has fully opened so autofocus or early clicks during the opening scroll cannot close it.
    let hasOpened = false

    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries.at(-1)
        if (!entry) return
        if (entry.intersectionRatio === 1) {
          hasOpened = true
          ctx.setOpen(true)
        } else if (entry.intersectionRatio < visibleThreshold && hasOpened) {
          hasOpened = false
          if (root.open) root.close()
          ctx.setOpen(false)
        }
      },
      { root, threshold: [visibleThreshold, 1] },
    )

    observer.observe(sheet)
    return () => observer.disconnect()
  })

  const handleClick: NonNullable<DrawerPopupProps["onclick"]> = (event) => {
    event.stopPropagation()
    const clickedOutside = ctx.sheet
      ? event.target instanceof Node && !ctx.sheet.contains(event.target)
      : event.target === event.currentTarget

    externalClick?.(event)
    if (event.defaultPrevented) return
    // WHY: The viewport-sized dialog captures backdrop taps directly, so check containment before externalClick can unmount descendants.
    if (clickedOutside) {
      ctx.close()
    }
  }

  const handleCancel: NonNullable<DrawerPopupProps["oncancel"]> = (event) => {
    externalCancel?.(event)
    if (event.defaultPrevented) return
    if (event.cancelable) {
      event.preventDefault()
      ctx.close()
    }
  }

  const handleClose: NonNullable<DrawerPopupProps["onclose"]> = (event) => {
    ctx.setOpen(false)
    externalClose?.(event)
  }

  const internal: HTMLDialogAttributes & Record<symbol, Attachment<HTMLDialogElement>> = $derived({
    id: ctx.id,
    class: "vsl-drawer",
    "data-side": ctx.side,
    onpointerdown: stopPropagation,
    onmousedown: stopPropagation,
    onclick: handleClick,
    oncancel: handleCancel,
    onclose: handleClose,
    [dialogAttachmentKey]: attachDialog,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <dialog {...merged}>
    <div data-slot="scroller">
      <div data-slot="sheet">
        {@render children?.()}
      </div>
    </div>
  </dialog>
{/if}

<style>
  @layer vessel {
    :global {
      .vsl-drawer {
        --vessel-drawer-width: min(18rem, 80dvw, 100dvw - 24px);
        --vessel-drawer-backdrop: 0;

        inset: 0;
        width: auto;
        max-width: none;
        height: auto;
        max-height: none;
        padding: 0;
        margin: 0;
        overflow: visible;
        background: transparent;
        border: 0;

        & [data-slot="scroller"] {
          position: relative;
          display: grid;
          overflow-x: scroll;
          overscroll-behavior: none;
          scroll-snap-type: x mandatory;
          scrollbar-width: none;
        }

        @media (prefers-reduced-motion: no-preference) {
          & [data-slot="scroller"] {
            scroll-behavior: smooth;
          }
        }

        & [data-slot="sheet"] {
          display: flex;
          flex-direction: column;
          height: 100svh;
          overflow-y: auto;
          scrollbar-width: none;
        }

        &::backdrop {
          opacity: var(--vessel-drawer-backdrop);
        }

        &[data-side="left"] [data-slot="scroller"] {
          grid-template-columns: var(--vessel-drawer-width) 100%;

          &::after {
            content: "";
            scroll-snap-align: end;
            scroll-initial-target: nearest;
          }
        }

        &[data-side="left"] [data-slot="sheet"] {
          scroll-snap-align: start;
        }

        &[data-side="right"] [data-slot="scroller"] {
          grid-template-columns: 100% var(--vessel-drawer-width);

          &::before {
            content: "";
            scroll-snap-align: start;
            scroll-initial-target: nearest;
          }
        }

        &[data-side="right"] [data-slot="sheet"] {
          scroll-snap-align: end;
        }
      }

      @supports (animation-timeline: scroll()) {
        .vsl-drawer {
          animation-timing-function: linear;
          animation-fill-mode: both;
          timeline-scope: --vessel-drawer-fade;
          animation-timeline: --vessel-drawer-fade;

          & [data-slot="scroller"] {
            scroll-timeline: --vessel-drawer-fade x;
          }

          &[data-side="left"] {
            animation-name: vessel-drawer-backdrop-left;
          }

          &[data-side="right"] {
            animation-name: vessel-drawer-backdrop-right;
          }
        }

        @property --vessel-drawer-backdrop {
          syntax: "<number>";
          inherits: true;
          initial-value: 0;
        }

        @keyframes vessel-drawer-backdrop-left {
          0% {
            --vessel-drawer-backdrop: 1;
          }

          100% {
            --vessel-drawer-backdrop: 0;
          }
        }

        @keyframes vessel-drawer-backdrop-right {
          0% {
            --vessel-drawer-backdrop: 0;
          }

          100% {
            --vessel-drawer-backdrop: 1;
          }
        }
      }
    }
  }
</style>
