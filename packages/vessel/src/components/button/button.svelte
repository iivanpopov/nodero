<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { ButtonProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"

  let {
    render,
    children,
    onclick: externalClick,
    onkeydown: externalKeyDown,
    ...external
  }: ButtonProps = $props()

  let ariaDisabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const handleClick: NonNullable<ButtonProps["onclick"]> = (event) => {
    if (ariaDisabled) {
      event.preventDefault()
      return
    }
    externalClick?.(event)
  }

  const handleKeyDown: NonNullable<ButtonProps["onkeydown"]> = (event) => {
    if (ariaDisabled && isActivationKey(event.key)) {
      event.preventDefault()
      return
    }
    externalKeyDown?.(event)
  }

  const internal: HTMLButtonAttributes = $derived({
    ...(render ? {} : { type: "button" }),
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
