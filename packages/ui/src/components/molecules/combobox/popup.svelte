<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxPopupProps } from "./types"
  import { getNextListIndex } from "../../../internal/list-navigation"
  import { mergeProps } from "../../../internal/merge-props"
  import { Popup as PopoverPopup } from "../popover"
  import { getPopoverContext } from "../popover/context"
  import { getComboboxContext, getVisibleEnabledOptions } from "./context"

  let {
    render,
    children,
    side = "bottom",
    align = "start",
    sideOffset,
    ontoggle: externalToggle,
    onkeydown: externalKeyDown,
    ...external
  }: ComboboxPopupProps = $props()

  const ctx = getComboboxContext()
  const popoverCtx = getPopoverContext()

  const handleToggle: NonNullable<ComboboxPopupProps["ontoggle"]> = (event) => {
    const popup = event.currentTarget
    if (event.newState === "open") {
      popoverCtx.openByKeyboard = false
      const input = popup.querySelector<HTMLInputElement>(`#${CSS.escape(ctx.inputId)}`)
      const options = getVisibleEnabledOptions(popup)
      const selected = options.find((el) => el.getAttribute("aria-selected") === "true")
      ctx.activeItemId = (selected ?? options[0])?.id
      if (input) {
        input.focus()
      } else {
        ;(selected ?? options[0])?.focus()
      }
    } else {
      ctx.query = ""
      ctx.activeItemId = undefined
    }
    externalToggle?.(event)
  }

  const handleKeyDown: NonNullable<ComboboxPopupProps["onkeydown"]> = (event) => {
    externalKeyDown?.(event)
    if (event.defaultPrevented) return

    // WHY: Input manages aria-activedescendant navigation so typing stays uninterrupted.
    if (event.target instanceof HTMLInputElement && event.target.id === ctx.inputId) return

    const options = getVisibleEnabledOptions(event.currentTarget)
    const currentIndex = options.findIndex((el) => el === document.activeElement)
    const nextIndex = getNextListIndex(event, currentIndex, options.length)
    if (nextIndex === undefined) return

    const next = options[nextIndex]
    ctx.activeItemId = next?.id
    next?.focus()
  }

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    class: "nds-combobox-popup",
    ontoggle: handleToggle,
    onkeydown: handleKeyDown,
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
    :global(.nds-popover-popup.nds-combobox-popup) {
      gap: var(--spacing-xs);
      min-width: 14rem;
      padding: var(--spacing-xs);

      &:focus-visible {
        outline: none;
      }
    }
  }
</style>
