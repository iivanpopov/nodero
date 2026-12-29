<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { DialogTriggerProps } from "./types"
  import { stopPropagation } from "../../internal/events"
  import { mergeProps } from "../../internal/merge-props"
  import { getDialogContext } from "./dialog.svelte"

  let { render, children, ...external }: DialogTriggerProps = $props()

  const ctx = getDialogContext()

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    commandfor: ctx.id,
    command: "show-modal",
    onpointerdown: stopPropagation,
    onmousedown: stopPropagation,
    onclick: stopPropagation,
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
