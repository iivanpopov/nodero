<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { DrawerCloseProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getDrawerContext } from "./drawer.svelte"

  let { render, children, onclick: externalClick, ...external }: DrawerCloseProps = $props()

  const ctx = getDrawerContext()

  const handleClick: NonNullable<DrawerCloseProps["onclick"]> = (event) => {
    externalClick?.(event)
    if (event.defaultPrevented) return
    ctx.close()
  }

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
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
