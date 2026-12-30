<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { TimeInput } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  interface Props {
    value?: string
    disabled?: boolean
    readonly?: boolean
    onValueChange?: (value: string) => void
    attachments?: AttachmentLog
  }

  let {
    value = $bindable(""),
    disabled = false,
    readonly = false,
    onValueChange,
    attachments,
  }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<TimeInput.Root bind:value {disabled} {readonly} {onValueChange}>
  <TimeInput.Input
    aria-label="Start time"
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="input"
    data-testid="input"
    {@attach attach("input")}
  />
  <TimeInput.Trigger
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="trigger"
    data-testid="trigger"
    {@attach attach("trigger")}
  >
    Choose time
  </TimeInput.Trigger>
  <TimeInput.Popup
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="popup"
    data-testid="popup"
    {@attach attach("popup")}
  >
    <TimeInput.List
      part="hour"
      class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
      style={SVELTE_API_STYLE}
      --test-api-token="hour-list"
      data-testid="hour-list"
      {@attach attach("hour-list")}
    >
      <TimeInput.Option
        value="14"
        class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
        style={SVELTE_API_STYLE}
        --test-api-token="hour-option"
        data-testid="hour-option"
        {@attach attach("hour-option")}
      />
    </TimeInput.List>
    <TimeInput.List
      part="minute"
      class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
      style={SVELTE_API_STYLE}
      --test-api-token="minute-list"
      data-testid="minute-list"
      {@attach attach("minute-list")}
    >
      <TimeInput.Option
        value="45"
        class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
        style={SVELTE_API_STYLE}
        --test-api-token="minute-option"
        data-testid="minute-option"
        {@attach attach("minute-option")}
      />
    </TimeInput.List>
  </TimeInput.Popup>
</TimeInput.Root>
