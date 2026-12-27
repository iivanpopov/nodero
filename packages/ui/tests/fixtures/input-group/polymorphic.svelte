<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { InputGroup } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    invalid?: boolean
    disabled?: boolean
    attachments?: AttachmentLog
  }

  let { invalid = false, disabled = false, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<InputGroup.Root
  aria-label="Host input"
  {invalid}
  {disabled}
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="group"
  data-testid="group"
  {@attach attach("group")}
>
  {#snippet render(rootProps)}
    <section {...rootProps}>
      <InputGroup.Addon
        align="start"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="addon"
        data-testid="addon"
        {@attach attach("addon")}
      >
        {#snippet render(addonProps)}
          <span {...addonProps}>https://</span>
        {/snippet}
      </InputGroup.Addon>
      <InputGroup.Control
        placeholder="Enter host"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="control"
        data-testid="control"
        {@attach attach("control")}
      >
        {#snippet render(controlProps)}
          <input {...controlProps} />
        {/snippet}
      </InputGroup.Control>
      <InputGroup.Text
        mono
        selectable
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="text"
        data-testid="text"
        {@attach attach("text")}
      >
        {#snippet render(textProps)}
          <code {...textProps}>.local</code>
        {/snippet}
      </InputGroup.Text>
    </section>
  {/snippet}
</InputGroup.Root>
