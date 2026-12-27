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
    attachments?: AttachmentLog
  }

  let { attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Switch
  aria-label="Disable animations"
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="switch"
  data-testid="switch"
  {@attach attach("switch")}
/>
