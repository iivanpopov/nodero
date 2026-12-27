<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Button, Empty } from "../../../src/index"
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
</script>

<Empty.Root
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="empty"
  data-testid="empty"
  {@attach attach("empty")}
>
  {#snippet render(props)}
    <section {...props}>
      <Empty.Icon
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="icon"
        data-testid="icon"
        {@attach attach("icon")}
      >
        *
      </Empty.Icon>
      <Empty.Title
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="title"
        data-testid="title"
        {@attach attach("title")}
      >
        {#snippet render(titleProps)}
          <h3 {...titleProps}>No device groups</h3>
        {/snippet}
      </Empty.Title>
      <Empty.Description
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="description"
        data-testid="description"
        {@attach attach("description")}
      >
        {#snippet render(descriptionProps)}
          <div {...descriptionProps}>Create a group to organize devices and API keys.</div>
        {/snippet}
      </Empty.Description>
      <Empty.Actions
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="actions"
        data-testid="actions"
        {@attach attach("actions")}
      >
        <Button variant="brand">Create device group</Button>
      </Empty.Actions>
    </section>
  {/snippet}
</Empty.Root>
