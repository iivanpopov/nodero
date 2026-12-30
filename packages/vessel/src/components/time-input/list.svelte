<script lang="ts">
  import type { Attachment } from "svelte/attachments"
  import type { HTMLAttributes } from "svelte/elements"
  import { createAttachmentKey } from "svelte/attachments"

  import type { TimeInputListProps } from "./types"
  import { mergeProps } from "../../internal/merge-props"
  import { getTimeInputContext, setTimeInputListContext } from "./time-input.svelte"

  let { part, render, children, ...external }: TimeInputListProps = $props()

  const ctx = getTimeInputContext()

  setTimeInputListContext({ part: () => part })

  const listAttachmentKey = createAttachmentKey()

  const attachList: Attachment<HTMLElement> = (node) => ctx.registerList(part, node)

  const internal: HTMLAttributes<HTMLDivElement> & Record<symbol, Attachment<HTMLElement>> =
    $derived({
      role: "listbox",
      "aria-label": part === "hour" ? "Hour" : "Minute",
      [listAttachmentKey]: attachList,
    })

  let merged = $derived(mergeProps(internal, external))
</script>

{#if render}
  {@render render(merged)}
{:else}
  <div {...merged}>
    {@render children?.()}
  </div>
{/if}
