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
    invalid?: boolean
    onValueChange?: (value: string) => void
    attachments?: AttachmentLog
  }

  let {
    value = $bindable(""),
    disabled = false,
    invalid = false,
    onValueChange,
    attachments,
  }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
</script>

<TimeInput.Root bind:value {disabled} {onValueChange}>
  <TimeInput.Group
    {disabled}
    {invalid}
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="group"
    data-testid="group"
    {@attach attach("group")}
  >
    <TimeInput.Input
      aria-label="Start time"
      aria-invalid={invalid ? "true" : undefined}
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
    />
  </TimeInput.Group>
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
      {#each TimeInput.HOURS as hour (hour)}
        {#if hour === "14"}
          <TimeInput.Option
            value={hour}
            class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
            style={SVELTE_API_STYLE}
            --test-api-token="hour-option"
            data-testid="hour-option"
            {@attach attach("hour-option")}
          />
        {:else}
          <TimeInput.Option value={hour} />
        {/if}
      {/each}
    </TimeInput.List>
    <TimeInput.List
      part="minute"
      class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
      style={SVELTE_API_STYLE}
      --test-api-token="minute-list"
      data-testid="minute-list"
      {@attach attach("minute-list")}
    >
      {#each TimeInput.MINUTES as minute (minute)}
        {#if minute === "45"}
          <TimeInput.Option
            value={minute}
            class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
            style={SVELTE_API_STYLE}
            --test-api-token="minute-option"
            data-testid="minute-option"
            {@attach attach("minute-option")}
          />
        {:else}
          <TimeInput.Option value={minute} />
        {/if}
      {/each}
    </TimeInput.List>
  </TimeInput.Popup>
</TimeInput.Root>
