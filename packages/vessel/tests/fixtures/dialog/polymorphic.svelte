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
    closedby?: Dialog.ClosedBy
    closeCommand?: "close" | "request-close"
    closeValue?: string
    onCancel?: (event: Event) => void
    onClose?: (returnValue: string) => void
    attachments?: AttachmentLog
  }

  let {
    closedby,
    closeCommand = "close",
    closeValue,
    onCancel,
    onClose,
    attachments,
  }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`
</script>

<Dialog.Root {closedby}>
  <Dialog.Trigger
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="trigger"
    data-testid="trigger"
    {@attach attach("trigger")}
  >
    {#snippet render(props)}
      <Button {...props}>Open dialog</Button>
    {/snippet}
  </Dialog.Trigger>

  <Dialog.Popup
    aria-labelledby={titleId}
    aria-describedby={descriptionId}
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="popup"
    data-testid="popup"
    oncancel={(event) => onCancel?.(event)}
    onclose={(event) => onClose?.((event.currentTarget as HTMLDialogElement).returnValue)}
    {@attach attach("popup")}
  >
    {#snippet render(popupProps)}
      <dialog {...popupProps}>
        <Dialog.Title
          id={titleId}
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="title"
          data-testid="title"
          {@attach attach("title")}
        >
          {#snippet render(titleProps)}
            <h2 {...titleProps}>Dialog title</h2>
          {/snippet}
        </Dialog.Title>
        <Dialog.Description
          id={descriptionId}
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="description"
          data-testid="description"
          {@attach attach("description")}
        >
          {#snippet render(descriptionProps)}
            <div {...descriptionProps}>Dialog description</div>
          {/snippet}
        </Dialog.Description>
        <Dialog.Close
          command={closeCommand}
          value={closeValue}
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="close"
          data-testid="close"
          {@attach attach("close")}
        >
          {#snippet render(props)}
            <Button {...props}>Close dialog</Button>
          {/snippet}
        </Dialog.Close>
      </dialog>
    {/snippet}
  </Dialog.Popup>
</Dialog.Root>
