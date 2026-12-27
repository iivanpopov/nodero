<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Button, Dialog } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    attachments?: AttachmentLog
  }

  let { attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`
</script>

<Dialog.Root>
  <Dialog.Trigger>
    {#snippet render(props)}
      <Button {...props} data-testid="trigger">Open dialog</Button>
    {/snippet}
  </Dialog.Trigger>

  <Dialog.Popup
    aria-labelledby={titleId}
    aria-describedby={descriptionId}
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="popup"
    data-testid="popup"
    {@attach attach("popup")}
  >
    <Dialog.Title
      id={titleId}
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="title"
      data-testid="title"
      {@attach attach("title")}
    >
      Dialog title
    </Dialog.Title>
    <Dialog.Description
      id={descriptionId}
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="description"
      data-testid="description"
      {@attach attach("description")}
    >
      Dialog description
    </Dialog.Description>
    <Dialog.Close>
      {#snippet render(props)}
        <Button {...props} variant="ghost" data-testid="close">Close dialog</Button>
      {/snippet}
    </Dialog.Close>
  </Dialog.Popup>
</Dialog.Root>
