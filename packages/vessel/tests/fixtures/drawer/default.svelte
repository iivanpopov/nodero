<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Drawer } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    side?: Drawer.Side
    open?: boolean
    attachments?: AttachmentLog
  }

  let { side = "left", open = $bindable(false), attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`
</script>

<div style="min-height: 100dvh; padding: 24px;">
  <Drawer.Root {side} bind:open>
    <Drawer.Trigger
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="trigger"
      data-testid="trigger"
      {@attach attach("trigger")}
    >
      Open drawer
    </Drawer.Trigger>

    <Drawer.Popup
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="popup"
      data-testid="popup"
      {@attach attach("popup")}
    >
      <Drawer.Title
        id={titleId}
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="title"
        data-testid="title"
        {@attach attach("title")}
      >
        Navigation
      </Drawer.Title>
      <Drawer.Close
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="close"
        data-testid="close"
        autofocus
        {@attach attach("close")}
      >
        Close
      </Drawer.Close>
      <Drawer.Description
        id={descriptionId}
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="description"
        data-testid="description"
        {@attach attach("description")}
      >
        Drawer navigation links.
      </Drawer.Description>
    </Drawer.Popup>
  </Drawer.Root>

  <button type="button" data-testid="external-toggle" onclick={() => (open = !open)}>
    Toggle
  </button>
</div>
