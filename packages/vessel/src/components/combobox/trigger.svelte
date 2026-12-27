<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ComboboxTriggerProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { Trigger as PopoverTrigger } from "../popover"
  import { getPopoverContext } from "../popover/popover.svelte"
  import { getComboboxContext } from "./combobox.svelte"

  let {
    id: externalId,
    render,
    children,
    onkeydown: externalKeyDown,
    ...external
  }: ComboboxTriggerProps = $props()

  const ctx = getComboboxContext()
  const popoverCtx = getPopoverContext()

  $effect(() => {
    const nextId = externalId ?? undefined
    ctx.customTriggerId = nextId
    popoverCtx.customTriggerId = nextId
    return () => {
      if (ctx.customTriggerId === nextId) ctx.customTriggerId = undefined
      if (popoverCtx.customTriggerId === nextId) popoverCtx.customTriggerId = undefined
    }
  })

  const handleKeyDown: NonNullable<ComboboxTriggerProps["onkeydown"]> = (event) => {
    externalKeyDown?.(event)
    if (event.defaultPrevented || isAriaDisabled(external["aria-disabled"])) return

    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return

    event.preventDefault()
    if (ctx.open) {
      document.querySelector<HTMLElement>(`#${CSS.escape(ctx.inputId)}`)?.focus()
      return
    }

    event.currentTarget.click()
  }

  const internal: HTMLButtonAttributes = $derived({
    id: ctx.triggerId,
    "aria-haspopup": "listbox",
    "aria-expanded": ctx.open ? "true" : "false",
    "aria-controls": ctx.listId,
    "data-open": ctx.open ? "" : undefined,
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
