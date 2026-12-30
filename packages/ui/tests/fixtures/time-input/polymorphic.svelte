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
    {#snippet render(groupProps)}
      <div {...groupProps}>
        <TimeInput.Input
          aria-label="Start time"
          aria-invalid={invalid ? "true" : undefined}
          class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
          style={SVELTE_API_STYLE}
          --test-api-token="input"
          data-testid="input"
          {@attach attach("input")}
        >
          {#snippet render(props)}
            <input {...props} />
          {/snippet}
        </TimeInput.Input>
        <TimeInput.Trigger
          class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
          style={SVELTE_API_STYLE}
          --test-api-token="trigger"
          data-testid="trigger"
          {@attach attach("trigger")}
        >
          {#snippet render(props)}
            <button {...props}>Choose time</button>
          {/snippet}
        </TimeInput.Trigger>
      </div>
    {/snippet}
  </TimeInput.Group>
  <TimeInput.Popup
    class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
    style={SVELTE_API_STYLE}
    --test-api-token="popup"
    data-testid="popup"
    {@attach attach("popup")}
  >
    {#snippet render(props)}
      <section {...props}>
        <TimeInput.List
          part="hour"
          class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
          style={SVELTE_API_STYLE}
          --test-api-token="hour-list"
          data-testid="hour-list"
          {@attach attach("hour-list")}
        >
          {#snippet render(listProps)}
            <section {...listProps}>
              <TimeInput.Option
                value="14"
                class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
                style={SVELTE_API_STYLE}
                --test-api-token="hour-option"
                data-testid="hour-option"
                {@attach attach("hour-option")}
              >
                {#snippet render(optionProps)}
                  <div {...optionProps}>14</div>
                {/snippet}
              </TimeInput.Option>
            </section>
          {/snippet}
        </TimeInput.List>
        <TimeInput.List
          part="minute"
          class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
          style={SVELTE_API_STYLE}
          --test-api-token="minute-list"
          data-testid="minute-list"
          {@attach attach("minute-list")}
        >
          {#snippet render(listProps)}
            <section {...listProps}>
              <TimeInput.Option
                value="45"
                class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}
                style={SVELTE_API_STYLE}
                --test-api-token="minute-option"
                data-testid="minute-option"
                {@attach attach("minute-option")}
              >
                {#snippet render(optionProps)}
                  <div {...optionProps}>45</div>
                {/snippet}
              </TimeInput.Option>
            </section>
          {/snippet}
        </TimeInput.List>
      </section>
    {/snippet}
  </TimeInput.Popup>
</TimeInput.Root>
