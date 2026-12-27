<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { AlertDialog, Button } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    closedby?: "closerequest" | "none"
    onConfirm?: () => void
    attachments?: AttachmentLog
  }

  let { closedby = "closerequest", onConfirm, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`
</script>

<AlertDialog.Root {closedby}>
  <AlertDialog.Trigger
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="trigger"
    data-testid="trigger"
    {@attach attach("trigger")}
  >
    Delete
  </AlertDialog.Trigger>

  <AlertDialog.Popup
    aria-labelledby={titleId}
    aria-describedby={descriptionId}
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="popup"
    data-testid="popup"
    {@attach attach("popup")}
  >
    <AlertDialog.Title
      id={titleId}
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="title"
      data-testid="title"
      {@attach attach("title")}
    >
      Delete workspace?
    </AlertDialog.Title>
    <AlertDialog.Description
      id={descriptionId}
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="description"
      data-testid="description"
      {@attach attach("description")}
    >
      This action cannot be undone.
    </AlertDialog.Description>
    <AlertDialog.Close
      class={apiClass}
      style={SVELTE_API_STYLE}
      --test-api-token="close"
      data-testid="cancel"
      autofocus
      {@attach attach("close")}
    >
      Cancel
    </AlertDialog.Close>
    <Button data-testid="confirm" onclick={onConfirm}>Confirm</Button>
  </AlertDialog.Popup>
</AlertDialog.Root>
