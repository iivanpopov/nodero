<script lang="ts">
  import type { HTMLInputAttributes } from "svelte/elements"

  import type { ColorPickerInputProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { parseCssColorToHex } from "./color"
  import { getColorPickerContext } from "./color-picker.svelte"

  let { render, ...external }: ColorPickerInputProps = $props()

  const ctx = getColorPickerContext()

  let draft = $state<string | null>(null)
  let invalid = $state(false)
  let disabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleInput = (event: Event) => {
    if (disabled) return
    const input = event.currentTarget as HTMLInputElement
    const next = input.value
    draft = next
    if (parseCssColorToHex(next)) {
      ctx.setHex(next)
      invalid = false
    } else {
      invalid = next.trim().length > 0
    }
  }

  const handleBlur = () => {
    if (draft !== null && !ctx.setHex(draft)) {
      invalid = false
    }
    draft = null
  }

  const handleKeyDown = (event: KeyboardEvent) => {
    if (event.key === "Enter" && draft !== null) {
      if (ctx.setHex(draft)) {
        invalid = false
        draft = null
      } else {
        invalid = true
      }
    } else if (event.key === "Escape") {
      draft = null
      invalid = false
    }
  }

  const internal: HTMLInputAttributes = $derived({
    type: "text",
    value: draft ?? ctx.value,
    placeholder: "#rrggbb, rgb(...)",
    spellcheck: false,
    autocomplete: "off",
    "aria-label": "Color value",
    "aria-invalid": invalid || undefined,
    oninput: handleInput,
    onblur: handleBlur,
    onkeydown: handleKeyDown,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <input {...merged} />
{/if}
