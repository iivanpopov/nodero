<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Switch } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    ariaDisabled?: boolean
    onChange?: () => void
    attachments?: AttachmentLog
  }

  let { ariaDisabled = false, onChange, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Switch
  aria-label="Disable animations"
  aria-disabled={ariaDisabled ? "true" : undefined}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="switch"
  onchange={() => onChange?.()}
  data-testid="switch"
  {@attach attach("switch")}
/>
