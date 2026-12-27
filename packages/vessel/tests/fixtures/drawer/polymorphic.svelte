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
      {#snippet render(props)}
        <Button {...props}>Open drawer</Button>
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
              <Drawer.Title
                id={titleId}
                class={apiClass}
                style={SVELTE_API_STYLE}
                --test-api-token="title"
                data-testid="title"
                {@attach attach("title")}
              >
                {#snippet render(titleProps)}
                  <h2 {...titleProps}>Navigation</h2>
                {/snippet}
              </Drawer.Title>
              <Drawer.Description
                id={descriptionId}
                class={apiClass}
                style={SVELTE_API_STYLE}
                --test-api-token="description"
                data-testid="description"
                {@attach attach("description")}
              >
                {#snippet render(descriptionProps)}
                  <div {...descriptionProps}>Drawer navigation links.</div>
                {/snippet}
              </Drawer.Description>
              <Drawer.Close
                class={apiClass}
                style={SVELTE_API_STYLE}
                --test-api-token="close"
                data-testid="close"
                {@attach attach("close")}
              >
                {#snippet render(closeProps)}
                  <Button {...closeProps} autofocus>Close</Button>
                {/snippet}
              </Drawer.Close>
            </div>
          </div>
        </dialog>
      {/snippet}
    </Drawer.Popup>
  </Drawer.Root>

  <button type="button" data-testid="external-toggle" onclick={() => (open = !open)}>
    Toggle
  </button>
</div>
