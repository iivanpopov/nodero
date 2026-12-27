<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { ComboboxGroupProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { ComboboxGroupState, setComboboxGroupContext } from "./combobox.svelte"

  let { render, children, ...external }: ComboboxGroupProps = $props()

  const groupState = new ComboboxGroupState()
  setComboboxGroupContext(groupState)

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    role: "group",
    "aria-labelledby": groupState.labelId,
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
