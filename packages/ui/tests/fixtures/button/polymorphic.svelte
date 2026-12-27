<script lang="ts">
  import type { ButtonProps } from "../../../src/index"
  import type { AttachmentLog } from "../../contract"
  import { Button } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    variant?: ButtonProps["variant"]
    ariaDisabled?: boolean
    onClick?: () => void
    attachments?: AttachmentLog
  }

  let { variant = "outline", ariaDisabled = false, onClick, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Button
  {variant}
  aria-disabled={ariaDisabled ? "true" : undefined}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="button"
  onclick={() => onClick?.()}
  data-testid="button"
  {@attach attach("button")}
>
  {#snippet render(props)}
    <a {...props} href="#action">Continue</a>
  {/snippet}
</Button>
