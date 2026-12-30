<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ComboboxClearProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { getComboboxContext } from "./combobox.svelte"

  let {
    render,
    children,
    label = "Clear search",
    onclick: externalClick,
    ...external
  }: ComboboxClearProps = $props()

  const ctx = getComboboxContext()

  const handleClick: NonNullable<ComboboxClearProps["onclick"]> = (event) => {
    if (isAriaDisabled(external["aria-disabled"])) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
    if (event.defaultPrevented) return
    ctx.query = ""
    ctx.popover.popup?.querySelector<HTMLInputElement>(`#${CSS.escape(ctx.inputId)}`)?.focus()
  }

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    "aria-label": external["aria-label"] ?? label,
    onclick: handleClick,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if ctx.query.length > 0}
  {#if render}
    {@render render(merged)}
  {:else}
    <button {...merged}>
      {@render children?.()}
    </button>
  {/if}
{/if}
