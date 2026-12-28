<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TabsPanelProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getTabsContext } from "./tabs.svelte"

  let { value, render, children, ...external }: TabsPanelProps = $props()

  const ctx = getTabsContext()

  let selected = $derived(ctx.value === value)

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    id: ctx.panelId(value),
    role: "tabpanel",
    "aria-labelledby": ctx.tabId(value),
    hidden: !selected || undefined,
    "data-active": selected ? "" : undefined,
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
