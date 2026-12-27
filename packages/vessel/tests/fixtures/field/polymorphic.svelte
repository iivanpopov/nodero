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
    value?: string
    errors?: ReadonlyArray<string | { message?: string }>
    disabled?: boolean
    invalid?: boolean
    showDescription?: boolean
    attachments?: AttachmentLog
  }

  let {
    value = $bindable(""),
    errors = [],
    disabled = false,
    invalid = false,
    showDescription = true,
    attachments,
  }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]

  const firstMessage = $derived.by(() => {
    for (const item of errors) {
      const text = typeof item === "string" ? item : (item?.message ?? "")
      if (text.length > 0) return text
    }
    return ""
  })
</script>

<Field.Root
  {disabled}
  {invalid}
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
        id="custom-control"
        placeholder="My Team"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="control"
        data-testid="control"
        {@attach attach("control")}
      >
        {#snippet render(controlProps)}
          <textarea {...controlProps} bind:value></textarea>
        {/snippet}
      </Field.Control>
      <Field.Description
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="description"
        data-testid="description"
        hidden={!showDescription || undefined}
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
          <div {...errorProps}>{firstMessage}</div>
        {/snippet}
      </Field.Error>
    </section>
  {/snippet}
</Field.Root>
