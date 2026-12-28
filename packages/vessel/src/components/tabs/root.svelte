<script lang="ts">
  import type { TabsRootProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { setTabsContext, TabsRootState } from "./tabs.svelte"

  const idPrefix = $props.id()

  let {
    value = $bindable(""),
    onValueChange,
    render,
    children,
    ...external
  }: TabsRootProps = $props()

  const state = new TabsRootState({
    idPrefix,
    value: () => value,
    setValue: (next) => {
      if (next === value) return
      value = next
      onValueChange?.(next)
    },
  })

  setTabsContext(state)

  let merged = $derived(mergeProps({}, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}
