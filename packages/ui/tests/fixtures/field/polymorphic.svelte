<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Field } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    errors?: ReadonlyArray<string | { message?: string }>
    attachments?: AttachmentLog
  }

  let { errors = [], attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<Field.Root
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="root"
  data-testid="root"
  {@attach attach("root")}
>
  {#snippet render(rootProps)}
    <section {...rootProps}>
      <Field.Label
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="label"
        data-testid="label"
        {@attach attach("label")}
      >
        {#snippet render(labelProps)}
          <label {...labelProps}>Workspace name</label>
        {/snippet}
      </Field.Label>
      <Field.Control
        placeholder="My Team"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="control"
        data-testid="control"
        {@attach attach("control")}
      >
        {#snippet render(controlProps)}
          <textarea {...controlProps}></textarea>
        {/snippet}
      </Field.Control>
      <Field.Description
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="description"
        data-testid="description"
        {@attach attach("description")}
      >
        {#snippet render(descriptionProps)}
          <div {...descriptionProps}>Display name shown in the switcher.</div>
        {/snippet}
      </Field.Description>
      <Field.Error
        {errors}
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="error"
        data-testid="error"
        {@attach attach("error")}
      >
        {#snippet render(errorProps)}
          <div {...errorProps}>Required</div>
        {/snippet}
      </Field.Error>
    </section>
  {/snippet}
</Field.Root>
