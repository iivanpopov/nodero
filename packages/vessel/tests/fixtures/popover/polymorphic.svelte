<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Button, Popover } from "../../../src/index"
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
      {#snippet render(props)}
        <Button {...props}>Open popover</Button>
      {/snippet}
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
      {#snippet render(popupProps)}
        <section {...popupProps}>
          <Popover.Title
            id={titleId}
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="title"
            data-testid="title"
            {@attach attach("title")}
          >
            {#snippet render(titleProps)}
              <h3 {...titleProps}>Popover title</h3>
            {/snippet}
          </Popover.Title>
          <Popover.Description
            id={descriptionId}
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="description"
            data-testid="description"
            {@attach attach("description")}
          >
            {#snippet render(descriptionProps)}
              <div {...descriptionProps}>
                Popover content with enough width to test alignment cleanly.
              </div>
            {/snippet}
          </Popover.Description>
          <Popover.Close
            class={apiClass}
            style={SVELTE_API_STYLE}
            --test-api-token="close"
            data-testid="close"
            {@attach attach("close")}
          >
            {#snippet render(props)}
              <Button {...props}>Close popover</Button>
            {/snippet}
          </Popover.Close>
        </section>
      {/snippet}
    </Popover.Popup>
  </Popover.Root>
</div>
