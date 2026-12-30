<script lang="ts">
  import type { TypographyProps } from "../../../src/index"
  import type { AttachmentLog } from "../../contract"
  import { Typography } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  interface Props {
    variant?: TypographyProps["variant"]
    attachments?: AttachmentLog
  }

  let { variant, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Typography
  {variant}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="typography"
  data-testid="typography"
  {@attach attach("typography")}
>
  {#snippet render(props)}
    <h1 {...props}>Welcome back</h1>
  {/snippet}
</Typography>
