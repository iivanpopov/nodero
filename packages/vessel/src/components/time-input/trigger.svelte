<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { TimeInputTriggerProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { Trigger as PopoverTrigger } from "../popover"
  import { getTimeInputContext } from "./time-input.svelte"

  let { render, children, ...external }: TimeInputTriggerProps = $props()

  const ctx = getTimeInputContext()

  const internal: HTMLButtonAttributes = $derived({
    "aria-label": "Choose time",
    "aria-haspopup": "dialog",
    "aria-expanded": ctx.popover.open ? "true" : "false",
    "data-open": ctx.popover.open ? "" : undefined,
    disabled: ctx.pickerDisabled || undefined,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  <PopoverTrigger {render} {...merged} />
{:else}
  <PopoverTrigger {...merged}>
    {@render children?.()}
  </PopoverTrigger>
{/if}
