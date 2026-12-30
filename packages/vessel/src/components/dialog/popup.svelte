<script lang="ts">
  import type { HTMLDialogAttributes } from "svelte/elements"

  import type { DialogPopupProps } from "./types"
  import { stopPropagation } from "../../internal/events"
  import { mergeProps } from "../../internal/merge-props"
  import { getDialogContext } from "./dialog.svelte"

  let { render, children, ...external }: DialogPopupProps = $props()

  const ctx = getDialogContext()

  const internal: HTMLDialogAttributes = $derived({
    id: ctx.id,
    closedby: ctx.closedby,
    onpointerdown: stopPropagation,
    onmousedown: stopPropagation,
    onclick: stopPropagation,
  })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <dialog {...merged}>
    {@render children?.()}
  </dialog>
{/if}
