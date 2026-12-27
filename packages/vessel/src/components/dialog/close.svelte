<script lang="ts">
  import type { HTMLButtonAttributes } from "svelte/elements"

  import type { DialogCloseProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getDialogContext } from "./dialog.svelte"

  let { render, children, command = "close", ...external }: DialogCloseProps = $props()

  const ctx = getDialogContext()

  const internal: HTMLButtonAttributes = $derived({
    type: "button",
    commandfor: ctx.id,
    command,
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
