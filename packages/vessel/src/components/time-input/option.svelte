<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { TimeInputOptionProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { getTimeInputContext, getTimeInputListContext } from "./time-input.svelte"

  let { value, render, children, ...external }: TimeInputOptionProps = $props()

  const ctx = getTimeInputContext()
  const list = getTimeInputListContext()

  let part = $derived(list.part())
  let selected = $derived(part === "hour" ? ctx.parts.hour === value : ctx.parts.minute === value)
  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleClick = (event: MouseEvent) => {
    if (event.defaultPrevented || ariaDisabled || ctx.pickerDisabled) return
    ctx.pickPart(part, value)
  }

  const internal: HTMLButtonAttributes = $derived({
    type: render ? undefined : "button",
    role: "option",
    "aria-selected": selected,
    disabled: render ? undefined : ctx.pickerDisabled || undefined,
    "aria-disabled": render && ctx.pickerDisabled ? "true" : undefined,
    onclick: handleClick,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <button {...merged}>
    {#if children}
      {@render children()}
    {:else}
      {value}
    {/if}
  </button>
{/if}
