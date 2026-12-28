<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { TabsTabProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { getTabsContext } from "./tabs.svelte"

  let { value, render, children, ...external }: TabsTabProps = $props()

  const ctx = getTabsContext()

  let selected = $derived(ctx.value === value)
  let disabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const internal: HTMLButtonAttributes = $derived({
    id: ctx.tabId(value),
    type: render ? undefined : "button",
    role: "tab",
    "aria-selected": selected,
    "aria-controls": ctx.panelId(value),
    tabindex: selected ? 0 : -1,
    "data-active": selected ? "" : undefined,
    onclick(event) {
      if (disabled) {
        event.preventDefault()
        return
      }
      ctx.select(value)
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
