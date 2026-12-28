<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Collapsible } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    open?: boolean
    disabled?: boolean
    attachments?: AttachmentLog
  }

  let { open = $bindable(false), disabled = false, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<Collapsible.Root
  bind:open
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="root"
  data-testid="root"
  {@attach attach("root")}
>
  {#snippet render(rootProps)}
    <details {...rootProps}>
      <Collapsible.Trigger
        aria-disabled={disabled ? "true" : undefined}
        class={apiClass}
        style={`${SVELTE_API_STYLE}; --test-api-token: trigger`}
        data-testid="trigger"
        {@attach attach("trigger")}
      >
        {#snippet render(triggerProps)}
          <summary {...triggerProps}>Browsers</summary>
        {/snippet}
      </Collapsible.Trigger>
      <Collapsible.Content
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="content"
        data-testid="content"
        {@attach attach("content")}
      >
        {#snippet render(contentProps)}
          <section {...contentProps}>Chrome rule</section>
        {/snippet}
      </Collapsible.Content>
    </details>
  {/snippet}
</Collapsible.Root>
