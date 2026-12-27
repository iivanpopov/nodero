<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Button, Drawer } from "../../../src/index"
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

<Drawer.Root>
  <Drawer.Trigger>
    {#snippet render(props)}
      <Button {...props} variant="ghost" data-testid="trigger">Open drawer</Button>
    {/snippet}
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
    {#snippet render(popupProps)}
      <dialog {...popupProps}>
        <div data-slot="scroller">
          <div data-slot="sheet">
            <Drawer.Title id={titleId} data-testid="title">Navigation</Drawer.Title>
            <Drawer.Description id={descriptionId} data-testid="description">
              Drawer description
            </Drawer.Description>
            <Drawer.Close>
              {#snippet render(closeProps)}
                <Button {...closeProps} variant="ghost" data-testid="close" autofocus>Close</Button>
              {/snippet}
            </Drawer.Close>
          </div>
        </div>
      </dialog>
    {/snippet}
  </Drawer.Popup>
</Drawer.Root>
