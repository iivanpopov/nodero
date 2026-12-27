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
    {#snippet render(props)}
      <Button {...props}>Delete</Button>
    {/snippet}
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
    {#snippet render(popupProps)}
      <dialog {...popupProps}>
        <AlertDialog.Title
          id={titleId}
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="title"
          data-testid="title"
          {@attach attach("title")}
        >
          {#snippet render(titleProps)}
            <h2 {...titleProps}>Delete workspace?</h2>
          {/snippet}
        </AlertDialog.Title>
        <AlertDialog.Description
          id={descriptionId}
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="description"
          data-testid="description"
          {@attach attach("description")}
        >
          {#snippet render(descriptionProps)}
            <div {...descriptionProps}>This action cannot be undone.</div>
          {/snippet}
        </AlertDialog.Description>
        <AlertDialog.Close
          class={apiClass}
          style={SVELTE_API_STYLE}
          --test-api-token="close"
          data-testid="cancel"
          {@attach attach("close")}
        >
          {#snippet render(closeProps)}
            <Button {...closeProps} autofocus>Cancel</Button>
          {/snippet}
        </AlertDialog.Close>
        <Button data-testid="confirm" onclick={onConfirm}>Confirm</Button>
      </dialog>
    {/snippet}
  </AlertDialog.Popup>
</AlertDialog.Root>
