<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Tooltip } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    hideDelay?: number
    attachments?: AttachmentLog
  }

  let { hideDelay = 80, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<Tooltip.Root {hideDelay}>
  <div style="display: flex; gap: 24px; padding: 64px;">
    <Tooltip.Trigger
      content="First action"
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="trigger-first"
      data-testid="trigger-first"
      {@attach attach("trigger-first")}
    >
      First
    </Tooltip.Trigger>
    <Tooltip.Trigger
      content="Second action"
      placement="bottom"
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="trigger-second"
      data-testid="trigger-second"
      {@attach attach("trigger-second")}
    >
      Second
    </Tooltip.Trigger>
  </div>
  <Tooltip.Popup
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="popup"
    data-testid="popup"
    {@attach attach("popup")}
  />
</Tooltip.Root>
