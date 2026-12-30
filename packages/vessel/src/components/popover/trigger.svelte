<script lang="ts">
  import type { Attachment } from "svelte/attachments"
  import type { HTMLButtonAttributes } from "svelte/elements"
  import { createAttachmentKey } from "svelte/attachments"

  import type { PopoverTriggerProps } from "./types"
  import { stopPropagation } from "../../internal/events"
  import { mergeProps } from "../../internal/merge-props"
  import { getPopoverContext } from "./popover.svelte"

  let { render, children, action = "toggle", ...external }: PopoverTriggerProps = $props()

  const ctx = getPopoverContext()

  const triggerAttachmentKey = createAttachmentKey()
  const attachTrigger: Attachment<HTMLElement> = (node) => {
    ctx.trigger = node
    ctx.customTriggerId = external.id ?? undefined
    return () => {
      if (ctx.trigger !== node) return
      ctx.trigger = undefined
      ctx.customTriggerId = undefined
    }
  }

  const internal: HTMLButtonAttributes & Record<symbol, Attachment<HTMLElement>> = $derived({
    [triggerAttachmentKey]: attachTrigger,
    type: "button",
    popovertarget: ctx.id,
    popovertargetaction: action,
    onpointerdown: stopPropagation,
    onmousedown: stopPropagation,
    onclick: stopPropagation,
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
