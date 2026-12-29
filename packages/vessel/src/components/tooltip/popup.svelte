<script lang="ts">
  import type { Attachment } from "svelte/attachments"
  import type { HTMLAttributes } from "svelte/elements"
  import { createAttachmentKey } from "svelte/attachments"

  import type { TooltipPopupProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getTooltipContext } from "./tooltip.svelte"

  let { render, children, ...external }: TooltipPopupProps = $props()

  const ctx = getTooltipContext()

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
      class: "vsl-tooltip",
      popover: "hint",
      role: "tooltip",
      "data-open": ctx.open ? "" : undefined,
      "data-placement": ctx.placement,
      ontoggle: (event: ToggleEvent) => {
        ctx.handleToggle(event.newState === "open")
      },
      [popupAttachmentKey]: attachPopup,
    })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {#if children}
      {@render children()}
    {:else}
      {ctx.text}
    {/if}
  </div>
{/if}

<style>
  @layer vessel {
    :global(.vsl-tooltip) {
      --vessel-tooltip-offset: 6px;

      max-inline-size: calc(100dvw - 16px);
      pointer-events: none;

      @supports (position-area: block-start) {
        position: fixed;
        inset: auto;
        margin: 0;
        margin-block-end: var(--vessel-tooltip-offset);
        position-area: block-start;
        position-try-fallbacks:
          flip-block,
          block-start span-inline-start,
          block-start span-inline-end,
          block-end span-inline-start,
          block-end span-inline-end;

        &[data-placement="bottom"] {
          margin-block: var(--vessel-tooltip-offset) 0;
          position-area: block-end;
          position-try-fallbacks:
            flip-block,
            block-end span-inline-start,
            block-end span-inline-end,
            block-start span-inline-start,
            block-start span-inline-end;
        }
      }
    }
  }
</style>
