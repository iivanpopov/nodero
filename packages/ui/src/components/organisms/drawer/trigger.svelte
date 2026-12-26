<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { DrawerTriggerProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { getDrawerContext } from "./context"

  let { render, children, onclick: externalClick, ...external }: DrawerTriggerProps = $props()

  const ctx = getDrawerContext()

  const handleClick: NonNullable<DrawerTriggerProps["onclick"]> = (event) => {
    externalClick?.(event)
    if (event.defaultPrevented) return
    ctx.open()
  }

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    class: "nds-drawer-trigger",
    "aria-expanded": ctx.isOpen ? "true" : "false",
    "aria-controls": ctx.id,
    onclick: handleClick,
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
