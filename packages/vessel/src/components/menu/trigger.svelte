<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { MenuTriggerProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { Trigger as PopoverTrigger } from "../popover"
  import { getPopoverContext } from "../popover/popover.svelte"

  let { id: externalId, render, children, ...external }: MenuTriggerProps = $props()

  const ctx = getPopoverContext()

  $effect(() => {
    const nextId = externalId ?? undefined
    ctx.customTriggerId = nextId
    return () => {
      if (ctx.customTriggerId === nextId) ctx.customTriggerId = undefined
    }
  })

  const handlePointerDown = () => {
    ctx.openByKeyboard = false
  }

  const handleKeyDown = (event: KeyboardEvent & { currentTarget: HTMLButtonElement }) => {
    if (event.defaultPrevented || isAriaDisabled(external["aria-disabled"])) return

    if (isActivationKey(event.key)) {
      ctx.openByKeyboard = true
      return
    }

    if (event.key !== "ArrowDown") return

    event.preventDefault()
    if (ctx.open) {
      const popup = document.querySelector(`#${CSS.escape(ctx.id)}`)
      const first = popup?.querySelector<HTMLElement>(
        '[role="menuitem"]:not(:disabled):not([aria-disabled="true"])',
      )
      first?.focus()
      return
    }

    ctx.openByKeyboard = true
    event.currentTarget.click()
  }

  const internal: HTMLButtonAttributes = $derived({
    id: ctx.triggerId,
    "aria-haspopup": "menu",
    "aria-expanded": ctx.open ? "true" : "false",
    onpointerdown: handlePointerDown,
    onkeydown: handleKeyDown,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  <PopoverTrigger {render} {...merged} />
{:else}
  <PopoverTrigger {...merged}>
    {@render children?.()}
  </PopoverTrigger>
{/if}
