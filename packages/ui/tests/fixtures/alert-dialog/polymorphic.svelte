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
    attachments?: AttachmentLog
  }

  let { attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`
</script>

<AlertDialog.Root>
  <AlertDialog.Trigger>
    {#snippet render(props)}
      <Button {...props} variant="danger" data-testid="trigger">Delete</Button>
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
            <h2 {...titleProps}>Delete item?</h2>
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
            <div {...descriptionProps}>This cannot be undone.</div>
          {/snippet}
        </AlertDialog.Description>
        <AlertDialog.Close>
          {#snippet render(closeProps)}
            <Button {...closeProps} variant="ghost" data-testid="cancel" autofocus>Cancel</Button>
          {/snippet}
        </AlertDialog.Close>
      </dialog>
    {/snippet}
  </AlertDialog.Popup>
</AlertDialog.Root>
