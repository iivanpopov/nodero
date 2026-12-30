<script lang="ts">
  import type { HTMLAttributes } from "svelte/elements"

  import type { TimeInputPopupProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { Popup as PopoverPopup } from "../popover"
  import { getTimeInputContext } from "./time-input.svelte"

  let {
    render,
    children,
    side = "bottom",
    align = "end",
    ontoggle: externalToggle,
    ...external
  }: TimeInputPopupProps = $props()

  const ctx = getTimeInputContext()

  const handleToggle: NonNullable<TimeInputPopupProps["ontoggle"]> = (event) => {
    if (event.newState === "open") {
      ctx.scrollSelectedIntoView()
    }
    externalToggle?.(event)
  }

  const internal: HTMLAttributes<HTMLDivElement> = $derived({
    "aria-label": "Choose time",
    ontoggle: handleToggle,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  <PopoverPopup {side} {align} {render} {...merged} />
{:else}
  <PopoverPopup {side} {align} {...merged}>
    {@render children?.()}
  </PopoverPopup>
{/if}
