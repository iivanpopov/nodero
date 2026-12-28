<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TabsListProps } from "./types"
  import { isAriaDisabled } from "../../internal/aria"
  import { getNextListIndex } from "../../internal/list-navigation"
  import { mergeProps } from "../../internal/merge-props"

  let { render, children, ...external }: TabsListProps = $props()

  const internal: HTMLAttributes<HTMLDivElement> = {
    role: "tablist",
    onkeydown(event) {
      const list = event.currentTarget as HTMLElement
      const tabs = [...list.querySelectorAll<HTMLElement>('[role="tab"]')].filter(
        (tab) => !isAriaDisabled(tab.getAttribute("aria-disabled")),
      )
      const current = tabs.indexOf(document.activeElement as HTMLElement)
      if (current === -1) return

      const nextIndex = getNextListIndex(event, current, tabs.length, {
        orientation: "horizontal",
      })
      if (nextIndex === undefined) return

      const target = tabs[nextIndex]
      target?.focus()
      target?.click()
    },
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}
