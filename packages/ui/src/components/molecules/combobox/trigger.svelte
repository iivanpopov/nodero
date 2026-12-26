<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ComboboxTriggerProps } from "./types"
  import { isActivationKey } from "../../../internal/aria"
  import { mergeProps } from "../../../internal/merge-props"
  import { Trigger as PopoverTrigger } from "../popover"
  import { getPopoverContext } from "../popover/context"
  import { getComboboxContext } from "./context"

  let {
    render,
    children,
    onkeydown: externalKeyDown,
    onpointerdown: externalPointerDown,
    ...external
  }: ComboboxTriggerProps = $props()

  const ctx = getComboboxContext()
  const popoverCtx = getPopoverContext()

  const handlePointerDown: NonNullable<ComboboxTriggerProps["onpointerdown"]> = (event) => {
    popoverCtx.openByKeyboard = false
    externalPointerDown?.(event)
  }

  const handleKeyDown: NonNullable<ComboboxTriggerProps["onkeydown"]> = (event) => {
    externalKeyDown?.(event)
    if (event.defaultPrevented) return

    if (isActivationKey(event.key)) {
      popoverCtx.openByKeyboard = true
      return
    }

    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return

    event.preventDefault()
    if (ctx.isOpen) {
      document.querySelector<HTMLElement>(`#${CSS.escape(ctx.inputId)}`)?.focus()
      return
    }

    popoverCtx.openByKeyboard = true
    event.currentTarget.click()
  }

  const internal: HTMLButtonAttributes = $derived({
    id: ctx.triggerId,
    class: "nds-combobox-trigger",
    "aria-haspopup": "listbox",
    "aria-expanded": ctx.isOpen ? "true" : "false",
    "aria-controls": ctx.listId,
    "data-open": ctx.isOpen ? "" : undefined,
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

<style>
  @layer nds {
    :global(.nds-combobox-trigger [data-slot="combobox-chevron"]) {
      flex-shrink: 0;
      transition: rotate var(--transition-fast) ease;
    }

    :global(.nds-combobox-trigger[aria-expanded="true"] [data-slot="combobox-chevron"]) {
      rotate: -180deg;
    }

    @media (prefers-reduced-motion: reduce) {
      :global(.nds-combobox-trigger [data-slot="combobox-chevron"]) {
        transition: none;
      }
    }
  }
</style>
