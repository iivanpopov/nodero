<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Popover } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    mode?: Popover.Mode
    action?: "toggle" | "show" | "hide"
    side?: Popover.Side
    align?: Popover.Align
    popupStyle?: string
    triggerStyle?: string
    attachments?: AttachmentLog
  }

  let { mode, action, side, align, popupStyle, triggerStyle, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`
</script>

<div
  data-testid="parent"
  style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;"
>
  <Popover.Root {mode}>
    <Popover.Trigger
      {action}
      class={apiClass}
      style={triggerStyle ? `${triggerStyle}; ${SVELTE_API_STYLE}` : SVELTE_API_STYLE}
      --test-api-token="trigger"
      data-testid="trigger"
      {@attach attach("trigger")}
    >
      Open popover
    </Popover.Trigger>

    <Popover.Popup
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
      {side}
      {align}
      class={apiClass}
      style={popupStyle ? `${popupStyle}; ${SVELTE_API_STYLE}` : SVELTE_API_STYLE}
      --test-api-token="popup"
      data-testid="popup"
      {@attach attach("popup")}
    >
      <Popover.Title
        id={titleId}
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="title"
        data-testid="title"
        {@attach attach("title")}
      >
        Popover title
      </Popover.Title>
      <Popover.Description
        id={descriptionId}
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="description"
        data-testid="description"
        {@attach attach("description")}
      >
        Popover content with enough width to test alignment cleanly.
      </Popover.Description>
      <Popover.Close
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="close"
        data-testid="close"
        {@attach attach("close")}
      >
        Close popover
      </Popover.Close>
    </Popover.Popup>
  </Popover.Root>
</div>
