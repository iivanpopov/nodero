<script lang="ts">
  import type { SpinnerProps } from "../../../src/index"
  import type { AttachmentLog } from "../../contract"
  import { Spinner } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    size?: SpinnerProps["size"]
    ariaLabel?: string
    ariaLabelledBy?: string
    attachments?: AttachmentLog
  }

  let { size = "sm", ariaLabel, ariaLabelledBy, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

{#if ariaLabelledBy}
  <span id={ariaLabelledBy}>Saving</span>
{/if}
<Spinner
  {size}
  aria-label={ariaLabel}
  aria-labelledby={ariaLabelledBy}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="spinner"
  data-testid="spinner"
  {@attach attach("spinner")}
/>
