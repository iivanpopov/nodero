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
    attachments?: AttachmentLog
  }

  let { attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const uid = $props.id()
  const titleId = `${uid}-title`
  const descriptionId = `${uid}-description`
</script>

<Popover.Root>
  <Popover.Trigger>
    {#snippet render(props)}
      <Button {...props} data-testid="trigger">Open popover</Button>
    {/snippet}
  </Popover.Trigger>

  <Popover.Popup
    aria-labelledby={titleId}
    aria-describedby={descriptionId}
    class={apiClass}
    style={SVELTE_API_STYLE}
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
            <div {...descriptionProps}>Popover description</div>
          {/snippet}
        </Popover.Description>
        <Popover.Close>
          {#snippet render(props)}
            <Button {...props} variant="ghost" data-testid="close">Close popover</Button>
          {/snippet}
        </Popover.Close>
      </section>
    {/snippet}
  </Popover.Popup>
</Popover.Root>
