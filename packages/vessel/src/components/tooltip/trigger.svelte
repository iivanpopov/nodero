<script lang="ts">
  import type { Attachment } from "svelte/attachments"
  import type { HTMLButtonAttributes } from "svelte/elements"
  import { createAttachmentKey } from "svelte/attachments"

  import type { TooltipTriggerProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getTooltipContext } from "./tooltip.svelte"

  let {
    content,
    placement,
    render,
    children,
    onpointerenter: externalPointerEnter,
    onpointerleave: externalPointerLeave,
    onfocus: externalFocus,
    onblur: externalBlur,
    ...external
  }: TooltipTriggerProps = $props()

  const ctx = getTooltipContext()

  const triggerAttachmentKey = createAttachmentKey()
  const attachTrigger: Attachment<HTMLElement> = (node) => () => ctx.hideImmediately(node)

  const internal: HTMLButtonAttributes & Record<symbol, Attachment<HTMLElement>> = $derived({
    [triggerAttachmentKey]: attachTrigger,
    ...(render ? {} : { type: "button" }),
    "aria-describedby": ctx.popover.id,
    onpointerenter: (event: PointerEvent & { currentTarget: HTMLButtonElement }) => {
      externalPointerEnter?.(event)
      if (event.defaultPrevented) return
      ctx.show(event.currentTarget, content, placement)
    },
    onpointerleave: (event: PointerEvent & { currentTarget: HTMLButtonElement }) => {
      externalPointerLeave?.(event)
      if (event.defaultPrevented) return
      ctx.hide(event.currentTarget)
    },
    onfocus: (event: FocusEvent & { currentTarget: HTMLButtonElement }) => {
      externalFocus?.(event)
      if (event.defaultPrevented) return
      ctx.show(event.currentTarget, content, placement, event.relatedTarget)
    },
    onblur: (event: FocusEvent & { currentTarget: HTMLButtonElement }) => {
      externalBlur?.(event)
      if (event.defaultPrevented) return
      ctx.hide(event.currentTarget)
    },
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
