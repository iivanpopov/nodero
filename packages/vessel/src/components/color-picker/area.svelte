<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ColorPickerAreaProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { clamp } from "./color"
  import { getColorPickerContext } from "./color-picker.svelte"

  let { render, children, ...external }: ColorPickerAreaProps = $props()

  const ctx = getColorPickerContext()

  let dragging = $state(false)
  let disabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const updateFromPointer = (element: HTMLElement, clientX: number, clientY: number) => {
    const rect = element.getBoundingClientRect()
    if (rect.width === 0 || rect.height === 0) return
    const s = clamp(((clientX - rect.left) / rect.width) * 100, 0, 100)
    const v = clamp((1 - (clientY - rect.top) / rect.height) * 100, 0, 100)
    ctx.setHsv({ s, v })
  }

  const handlePointerDown = (event: PointerEvent) => {
    if (disabled || event.button !== 0) return
    const element = event.currentTarget as HTMLElement
    element.setPointerCapture(event.pointerId)
    element.focus()
    dragging = true
    updateFromPointer(element, event.clientX, event.clientY)
  }

  const handlePointerMove = (event: PointerEvent) => {
    if (!dragging || disabled) return
    updateFromPointer(event.currentTarget as HTMLElement, event.clientX, event.clientY)
  }

  const handlePointerEnd = (event: PointerEvent) => {
    if (!dragging) return
    const element = event.currentTarget as HTMLElement
    if (element.hasPointerCapture(event.pointerId)) {
      element.releasePointerCapture(event.pointerId)
    }
    dragging = false
  }

  const handleKeyDown = (event: KeyboardEvent) => {
    if (disabled) return
    const step = event.shiftKey ? 10 : 1
    switch (event.key) {
      case "ArrowRight":
        event.preventDefault()
        ctx.setHsv({ s: ctx.hsv.s + step })
        break
      case "ArrowLeft":
        event.preventDefault()
        ctx.setHsv({ s: ctx.hsv.s - step })
        break
      case "ArrowUp":
        event.preventDefault()
        ctx.setHsv({ v: ctx.hsv.v + step })
        break
      case "ArrowDown":
        event.preventDefault()
        ctx.setHsv({ v: ctx.hsv.v - step })
        break
      default:
        break
    }
  }

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "slider",
    tabindex: 0,
    "aria-label": "Color saturation and brightness",
    "aria-valuemin": 0,
    "aria-valuemax": 100,
    "aria-valuenow": ctx.saturation,
    "aria-valuetext": `Saturation ${ctx.saturation}%, brightness ${ctx.brightness}%`,
    "data-dragging": dragging ? "" : undefined,
    style: `--color-picker-x: ${ctx.hsv.s}%; --color-picker-y: ${100 - ctx.hsv.v}%;`,
    onpointerdown: handlePointerDown,
    onpointermove: handlePointerMove,
    onpointerup: handlePointerEnd,
    onpointercancel: handlePointerEnd,
    onkeydown: handleKeyDown,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}
