<script lang="ts">
  import type { HTMLDialogAttributes } from "svelte/elements"

  import type { AlertDialogPopupProps } from "./types"
  import { mergeProps } from "../../../internal/merge-props"
  import { Popup as DialogPopup } from "../dialog"

  let { render, children, ...external }: AlertDialogPopupProps = $props()

  const internal: HTMLDialogAttributes = {
    role: "alertdialog",
  }

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  <DialogPopup {render} {...merged} />
{:else}
  <DialogPopup {...merged}>
    {@render children?.()}
  </DialogPopup>
{/if}
