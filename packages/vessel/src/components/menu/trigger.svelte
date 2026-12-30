<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { MenuTriggerProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { Trigger as PopoverTrigger } from "../popover"
  import { getPopoverContext } from "../popover/popover.svelte"

  let { render, children, ...external }: MenuTriggerProps = $props()

  const ctx = getPopoverContext()

  const handleKeyDown = (event: KeyboardEvent & { currentTarget: HTMLButtonElement }) => {
    if (event.defaultPrevented || isAriaDisabled(external["aria-disabled"])) return

    if (event.key !== "ArrowDown") return

    event.preventDefault()
    if (ctx.open) {
      const popup = ctx.popup
      const first = popup?.querySelector<HTMLElement>(
        '[role="menuitem"]:not(:disabled):not([aria-disabled="true"])',
      )
      first?.focus()
      return
    }

    ctx.show(event.currentTarget)
  }

  const internal: HTMLButtonAttributes = $derived({
    id: `${ctx.id}-trigger`,
    "aria-haspopup": "menu",
    "aria-expanded": ctx.open ? "true" : "false",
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
