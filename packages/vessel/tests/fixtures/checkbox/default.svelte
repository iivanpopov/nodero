<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Checkbox } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    checked?: boolean
    indeterminate?: boolean
    ariaDisabled?: boolean
    onChange?: () => void
    attachments?: AttachmentLog
  }

  let {
    checked = $bindable(false),
    indeterminate = $bindable(false),
    ariaDisabled = false,
    onChange,
    attachments,
  }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<Checkbox
  aria-label="Enable rule group"
  aria-disabled={ariaDisabled ? "true" : undefined}
  bind:checked
  bind:indeterminate
  class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
  style={SVELTE_API_STYLE}
  --test-api-token="checkbox"
  onchange={() => onChange?.()}
  data-testid="checkbox"
  {@attach attach("checkbox")}
/>
