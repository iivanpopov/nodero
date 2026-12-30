<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ComboboxTriggerProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { Trigger as PopoverTrigger } from "../popover"
  import { getComboboxContext } from "./combobox.svelte"

  let { render, children, onkeydown: externalKeyDown, ...external }: ComboboxTriggerProps = $props()

  const ctx = getComboboxContext()

  const handleKeyDown: NonNullable<ComboboxTriggerProps["onkeydown"]> = (event) => {
    externalKeyDown?.(event)
    if (event.defaultPrevented || isAriaDisabled(external["aria-disabled"])) return

    if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return

    event.preventDefault()
    if (ctx.popover.open) {
      ctx.popover.popup?.querySelector<HTMLElement>(`#${CSS.escape(ctx.inputId)}`)?.focus()
      return
    }

    ctx.popover.show(event.currentTarget)
  }

  const internal: HTMLButtonAttributes = $derived({
    id: `${ctx.id}-trigger`,
    "aria-haspopup": "listbox",
    "aria-expanded": ctx.popover.open ? "true" : "false",
    "aria-controls": ctx.listId,
    "data-open": ctx.popover.open ? "" : undefined,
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
