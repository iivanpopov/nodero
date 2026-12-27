<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { InputGroup } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    invalid?: boolean
    disabled?: boolean
    attachments?: AttachmentLog
  }

  let { invalid = false, disabled = false, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<InputGroup.Root
  aria-label="Host input"
  {invalid}
  {disabled}
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="group"
  data-testid="group"
  {@attach attach("group")}
>
  <InputGroup.Addon
    align="start"
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="addon"
    data-testid="addon"
    {@attach attach("addon")}
  >
    https://
  </InputGroup.Addon>
  <InputGroup.Control
    placeholder="Enter host"
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="control"
    data-testid="control"
    {@attach attach("control")}
  />
  <InputGroup.Text
    mono
    selectable
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="text"
    data-testid="text"
    {@attach attach("text")}
  >
    .local
  </InputGroup.Text>
</InputGroup.Root>
