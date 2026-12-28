<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { CollapsibleTriggerProps } from "./types"
  import { isActivationKey, isAriaDisabled } from "../../internal/aria"
  import { mergeProps } from "../../internal/merge-props"
  import { getCollapsibleContext } from "./collapsible.svelte"

  let { render, children, ...external }: CollapsibleTriggerProps = $props()

  const ctx = getCollapsibleContext()

  let disabled = $derived(isAriaDisabled(external["aria-disabled"]))

  const internal: HTMLAttributes<HTMLElement> = $derived({
    "aria-disabled": disabled ? "true" : undefined,
    "data-open": ctx.open ? "" : undefined,
    "data-disabled": disabled ? "" : undefined,
    onclick(event) {
      if (disabled) {
        event.preventDefault()
      }
    },
    onkeydown(event) {
      if (disabled && isActivationKey(event.key)) {
        event.preventDefault()
      }
    },
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <summary {...merged}>
    {@render children?.()}
  </summary>
{/if}
