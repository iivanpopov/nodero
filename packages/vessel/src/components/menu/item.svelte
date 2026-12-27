<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { MenuItemProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"

  let {
    render,
    children,
    onclick: externalClick,
    onkeydown: externalKeyDown,
    ...external
  }: MenuItemProps = $props()

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleClick: NonNullable<MenuItemProps["onclick"]> = (event) => {
    if (ariaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<MenuItemProps["onkeydown"]> = (event) => {
    if (ariaDisabled && isActivationKey(event.key)) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const internal: HTMLButtonAttributes = $derived({
    type: render ? undefined : "button",
    role: "menuitem",
    onclick: handleClick,
    onkeydown: handleKeyDown,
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
