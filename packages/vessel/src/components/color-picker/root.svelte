<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ColorPickerRootProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { ColorPickerRootState, setColorPickerContext } from "./color-picker.svelte"

  let {
    value = $bindable("#34d59a"),
    onValueChange,
    render,
    children,
    ...external
  }: ColorPickerRootProps = $props()

  const state = new ColorPickerRootState({
    value: () => value,
    setValue: (next) => {
      if (next === value) return
      value = next
      onValueChange?.(next)
    },
  })

  setColorPickerContext(state)

  $effect(() => {
    state.syncFromExternal(value)
  })

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "group",
    "data-value": state.value,
    style: `--color-picker-hue: ${state.hueColor}; --color-picker-value: ${state.value};`,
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
