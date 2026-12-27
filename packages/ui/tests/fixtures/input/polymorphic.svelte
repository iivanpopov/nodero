<script lang="ts">
  import type { InputProps } from "../../../src/index"
  import type { AttachmentLog } from "../../contract"
  import { Input } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    size?: InputProps["size"]
    disabled?: boolean
    invalid?: boolean
    placeholder?: string
    attachments?: AttachmentLog
  }

  let { size = "md", disabled = false, invalid = false, placeholder, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Input
  {size}
  {disabled}
  {placeholder}
  aria-label="Workspace name"
  aria-invalid={invalid ? "true" : undefined}
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="input"
  data-testid="input"
  {@attach attach("input")}
>
  {#snippet render(props)}
    <input {...props} />
  {/snippet}
</Input>
