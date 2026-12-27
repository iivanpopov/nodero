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
  <Field.Label
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="label"
    data-testid="label"
    {@attach attach("label")}
  >
    Workspace name
  </Field.Label>
  <Field.Control
    bind:value
    placeholder="My Team"
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="control"
    data-testid="control"
    {@attach attach("control")}
  />
  <Field.Description
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="description"
    data-testid="description"
    hidden={!showDescription || undefined}
    {@attach attach("description")}
  >
    Display name shown in the switcher.
  </Field.Description>
  <Field.Error
    {errors}
    class={apiClass}
    style={SVELTE_API_STYLE}
    --test-api-token="error"
    data-testid="error"
    {@attach attach("error")}
  />
</Field.Root>
