<script lang="ts">
  import type { HTMLDialogAttributes } from "svelte/elements"

  import type { DrawerPopupProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getDrawerContext } from "./context"

  let {
    render,
    children,
    onclick: externalClick,
    oncancel: externalCancel,
    ...external
  }: DrawerPopupProps = $props()

  const drawerCtx = getDrawerContext()

  let dialog = $state<HTMLDialogElement>()
  let scroller = $state<HTMLDivElement>()
  let sheet = $state<HTMLDivElement>()

  const open = () => {
    if (!dialog || !scroller || dialog.open) return
    dialog.showModal()
    const targetLeft = drawerCtx.side === "left" ? 0 : scroller.offsetWidth
    scroller.scrollTo({ left: targetLeft, behavior: "auto" })
  }

  const close = () => {
    if (!scroller || !dialog?.open) return
    const targetLeft = drawerCtx.side === "left" ? scroller.offsetWidth : 0
    scroller.scrollTo({ left: targetLeft, behavior: "auto" })
  }

  $effect(() => drawerCtx.registerHandlers({ open, close }))

  $effect(() => {
    if (!dialog || !sheet) return
    const root = dialog
    const visibleThreshold = 1 / window.innerWidth

    const observer = new IntersectionObserver(
      (entries) => {
        const entry = entries.at(-1)
        if (!entry) return
        if (entry.intersectionRatio < visibleThreshold) {
          if (root.open) root.close()
          drawerCtx.setOpenState(false)
        }
        if (entry.intersectionRatio === 1) {
          drawerCtx.setOpenState(true)
        }
      },
      { root, threshold: [visibleThreshold, 1] },
    )

    observer.observe(sheet)
    return () => observer.disconnect()
  })

  const handleClick: NonNullable<DrawerPopupProps["onclick"]> = (event) => {
    externalClick?.(event)
    if (event.defaultPrevented) return
    // WHY: The viewport-sized dialog captures backdrop taps directly, so check containment to preserve the slide-out close animation.
    if (event.target instanceof Node && !sheet?.contains(event.target)) {
      close()
    }
  }

  const handleCancel: NonNullable<DrawerPopupProps["oncancel"]> = (event) => {
    externalCancel?.(event)
    if (event.defaultPrevented) return
    if (event.cancelable) {
      event.preventDefault()
      close()
    }
  }

  const internal: HTMLDialogAttributes = $derived({
    id: drawerCtx.id,
    class: "nds-drawer",
    "data-side": drawerCtx.side,
    onclick: handleClick,
    oncancel: handleCancel,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <dialog {...merged} bind:this={dialog}>
    <div bind:this={scroller} class="nds-drawer-scroller">
      <div bind:this={sheet} class="nds-drawer-sheet">
        {@render children?.()}
      </div>
    </div>
  </dialog>
{/if}

<style>
  @layer nds {
    :global(.nds-drawer) {
      --nds-drawer-width: min(18rem, 80dvw, 100dvw - 24px);
      --nds-drawer-backdrop: 0;

      inset: 0;
      width: auto;
      height: auto;
      max-width: none;
      max-height: none;
      padding: 0;
      margin: 0;
      overflow: visible;
      background: transparent;
      border: 0;

      &::backdrop {
        background: var(--backdrop);
        opacity: var(--nds-drawer-backdrop);
      }

      &[data-side="left"] {
        .nds-drawer-scroller {
          grid-template-columns: var(--nds-drawer-width) 100%;

          &::after {
            content: "";
            scroll-snap-align: end;
            scroll-initial-target: nearest;
          }
        }

        .nds-drawer-sheet {
          border-inline-end: 1px solid var(--border);
          scroll-snap-align: start;
        }
      }

      &[data-side="right"] {
        .nds-drawer-scroller {
          grid-template-columns: 100% var(--nds-drawer-width);

          &::before {
            content: "";
            scroll-snap-align: start;
            scroll-initial-target: nearest;
          }
        }

        .nds-drawer-sheet {
          border-inline-start: 1px solid var(--border);
          scroll-snap-align: end;
        }
      }
    }

    .nds-drawer-scroller {
      position: relative;
      display: grid;
      overflow-x: scroll;
      overscroll-behavior: none;
      scrollbar-width: none;
      scroll-snap-type: x mandatory;
    }

    @media (prefers-reduced-motion: no-preference) {
      .nds-drawer-scroller {
        scroll-behavior: smooth;
      }
    }

    .nds-drawer-sheet {
      display: flex;
      flex-direction: column;
      height: 100svh;
      overflow-y: auto;
      color: var(--foreground);
      background: var(--background);
      scrollbar-width: none;
    }

    @supports (animation-timeline: scroll()) {
      :global(.nds-drawer) {
        timeline-scope: --nds-drawer-fade;
        animation-timing-function: linear;
        animation-fill-mode: both;
        animation-timeline: --nds-drawer-fade;

        &[data-side="left"] {
          animation-name: nds-drawer-backdrop-left;
        }

        &[data-side="right"] {
          animation-name: nds-drawer-backdrop-right;
        }
      }

      .nds-drawer-scroller {
        scroll-timeline: --nds-drawer-fade x;
      }

      @property --nds-drawer-backdrop {
        syntax: "<number>";
        inherits: true;
        initial-value: 0;
      }

      @keyframes nds-drawer-backdrop-left {
        0% {
          --nds-drawer-backdrop: 1;
        }

        100% {
          --nds-drawer-backdrop: 0;
        }
      }

      @keyframes nds-drawer-backdrop-right {
        0% {
          --nds-drawer-backdrop: 0;
        }

        100% {
          --nds-drawer-backdrop: 1;
        }
      }
    }
  }
</style>
