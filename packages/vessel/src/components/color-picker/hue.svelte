<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"

  import type { ColorPickerHueProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { getColorPickerContext } from "./color-picker.svelte"

  let { render, ...external }: ColorPickerHueProps = $props()

  const ctx = getColorPickerContext()

  let disabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleInput = (event: Event) => {
    if (disabled) return
    const input = event.currentTarget as HTMLInputElement
    ctx.setHsv({ h: Number(input.value) })
  }

  const internal: HTMLInputAttributes = $derived({
    type: "range",
    min: 0,
    max: 360,
    step: 1,
    value: ctx.hue,
    "aria-label": "Hue",
    "aria-valuetext": `${ctx.hue} degrees`,
    style: `--color-picker-hue: ${ctx.hueColor};`,
    oninput: handleInput,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <input {...merged} />
{/if}
