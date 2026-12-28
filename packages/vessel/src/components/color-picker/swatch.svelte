<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ColorPickerSwatchProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { normalizeHex } from "./color"
  import { getColorPickerContext } from "./color-picker.svelte"

  let { value, render, children, ...external }: ColorPickerSwatchProps = $props()

  const ctx = getColorPickerContext()

  let normalized = $derived(normalizeHex(value))
  let selected = $derived(normalized !== null && ctx.value === normalized)
  let disabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const internal: HTMLButtonAttributes = $derived({
    type: render ? undefined : "button",
    "aria-pressed": selected,
    "data-active": selected ? "" : undefined,
    style: normalized ? `--color-picker-swatch: ${normalized};` : undefined,
    onclick(event) {
      if (disabled) {
        event.preventDefault()
        return
      }
      ctx.setHex(value)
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
