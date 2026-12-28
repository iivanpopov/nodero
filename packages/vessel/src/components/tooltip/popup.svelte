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
      "data-gliding": ctx.gliding ? "" : undefined,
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
      position: fixed;
      inset: 0 auto auto 0;
      margin: 0;
      pointer-events: none;
      transform: translate(-50%, -100%);
      translate: var(--tooltip-x, 0) var(--tooltip-y, 0);

      &[data-placement="bottom"] {
        transform: translate(-50%, 0);
      }
    }
  }
</style>
