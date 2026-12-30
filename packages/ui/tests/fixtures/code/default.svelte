<script lang="ts">
  import type { CodeProps } from "../../../src/index"
  import type { AttachmentLog } from "../../contract"
  import { Code } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  interface Props {
    variant?: CodeProps["variant"]
    attachments?: AttachmentLog
  }

  let { variant = "default", attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Code
  {variant}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="code"
  data-testid="code"
  {@attach attach("code")}
>
  %OSDRIVE%
</Code>
