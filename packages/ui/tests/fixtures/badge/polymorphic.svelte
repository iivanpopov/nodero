<script lang="ts">
  import type { BadgeProps } from "../../../src/index"
  import type { AttachmentLog } from "../../contract"
  import { Badge } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    variant?: BadgeProps["variant"]
    mono?: boolean
    attachments?: AttachmentLog
  }

  let { variant = "neutral", mono = false, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Badge
  {variant}
  {mono}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="badge"
  data-testid="badge"
  {@attach attach("badge")}
>
  {#snippet render(props)}
    <a {...props} href="#status">Online</a>
  {/snippet}
</Badge>
