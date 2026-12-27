<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { CopyButton } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    value?: string
    timeout?: number
    ariaDisabled?: boolean
    attachments?: AttachmentLog
  }

  let { value = "ndr_secret_123", timeout, ariaDisabled = false, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<CopyButton
  {value}
  {timeout}
  label="Copy API key"
  aria-disabled={ariaDisabled ? "true" : undefined}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="copy"
  data-testid="copy"
  {@attach attach("copy")}
>
  {#snippet render(props)}
    <a {...props} href="#copy">Copy</a>
  {/snippet}
</CopyButton>
