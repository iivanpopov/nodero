<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { MenuPopupProps } from "./types"
  import { moveListFocus } from "../../internal/list-navigation"
  import { mergeProps } from "../../internal/merge-props"
  import { Popup as PopoverPopup } from "../popover"
  import { getPopoverContext } from "../popover/context"

  let {
    render,
    children,
    side = "bottom",
    align = "start",
    sideOffset,
    ...external
  }: MenuPopupProps = $props()

  const ctx = getPopoverContext()

  const getEnabledItems = (popup: HTMLElement) => [
    ...popup.querySelectorAll<HTMLElement>(
      '[role="menuitem"]:not(:disabled):not([aria-disabled="true"])',
    ),
  ]

  const handleToggle = (event: ToggleEvent & { currentTarget: HTMLDivElement }) => {
    if (event.newState !== "open" || !ctx.openByKeyboard) return
    ctx.openByKeyboard = false
    getEnabledItems(event.currentTarget)[0]?.focus()
  }

  const handleKeyDown = (event: KeyboardEvent & { currentTarget: HTMLDivElement }) => {
    moveListFocus(event, getEnabledItems(event.currentTarget))
  }

  const handleClick = (event: MouseEvent & { currentTarget: HTMLDivElement }) => {
    if (event.defaultPrevented || !(event.target instanceof Element)) return
    const item = event.target.closest<HTMLElement>('[role="menuitem"]')
    if (!item || item.matches(':disabled, [aria-disabled="true"]')) return
    event.currentTarget.hidePopover()
  }

  const labelledBy = $derived.by(() => {
    if (external["aria-label"]) return
    if (ctx.hasTitle) return ctx.titleId
    return ctx.triggerId
  })

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "menu",
    tabindex: -1,
    class: "nds-menu-popup",
    "aria-labelledby": labelledBy,
    ontoggle: handleToggle,
    onkeydown: handleKeyDown,
    onclick: handleClick,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  <PopoverPopup {side} {align} {sideOffset} {render} {...merged} />
{:else}
  <PopoverPopup {side} {align} {sideOffset} {...merged}>
    {@render children?.()}
  </PopoverPopup>
{/if}

<style>
  @layer nds {
    :global(.nds-popover-popup.nds-menu-popup) {
      gap: 2px;
      min-width: 12rem;
      padding: var(--spacing-xs);

      &:focus-visible {
        outline: none;
      }
    }
  }
</style>
