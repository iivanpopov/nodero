<script lang="ts">
  import type { IconButtonProps } from "../../../src/index"
  import type { AttachmentLog } from "../../contract"
  import { IconButton } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    variant?: IconButtonProps["variant"]
    ariaDisabled?: boolean
    onClick?: () => void
    attachments?: AttachmentLog
  }

  let { variant = "ghost", ariaDisabled = false, onClick, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<IconButton
  {variant}
  aria-label="Open link"
  aria-disabled={ariaDisabled ? "true" : undefined}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="icon-button"
  onclick={() => onClick?.()}
  data-testid="icon-button"
  {@attach attach("icon-button")}
>
  {#snippet render(props)}
    <a {...props} href="#icon">×</a>
  {/snippet}
</IconButton>
