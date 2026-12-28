<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Tabs } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    value?: string
    disableSecond?: boolean
    attachments?: AttachmentLog
  }

  let { value = $bindable("rules"), disableSecond = false, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<Tabs.Root
  bind:value
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="root"
  data-testid="root"
  {@attach attach("root")}
>
  {#snippet render(rootProps)}
    <section {...rootProps}>
      <Tabs.List
        aria-label="Rules sections"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="list"
        data-testid="list"
        {@attach attach("list")}
      >
        {#snippet render(listProps)}
          <nav {...listProps}>
            <Tabs.Tab
              value="rules"
              class={apiClass}
              style={SVELTE_API_STYLE}
              --test-api-token="tab-rules"
              data-testid="tab-rules"
              {@attach attach("tab-rules")}
            >
              {#snippet render(tabProps)}
                <a {...tabProps} href="#rules">Rules</a>
              {/snippet}
            </Tabs.Tab>
            <Tabs.Tab
              value="variables"
              aria-disabled={disableSecond ? "true" : undefined}
              class={apiClass}
              style={SVELTE_API_STYLE}
              --test-api-token="tab-variables"
              data-testid="tab-variables"
              {@attach attach("tab-variables")}
            >
              {#snippet render(tabProps)}
                <a {...tabProps} href="#variables">Variables</a>
              {/snippet}
            </Tabs.Tab>
          </nav>
        {/snippet}
      </Tabs.List>

      <Tabs.Panel
        value="rules"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="panel-rules"
        data-testid="panel-rules"
        {@attach attach("panel-rules")}
      >
        {#snippet render(panelProps)}
          <article {...panelProps}>Rules body</article>
        {/snippet}
      </Tabs.Panel>
      <Tabs.Panel
        value="variables"
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="panel-variables"
        data-testid="panel-variables"
        {@attach attach("panel-variables")}
      >
        {#snippet render(panelProps)}
          <article {...panelProps}>Variables body</article>
        {/snippet}
      </Tabs.Panel>
    </section>
  {/snippet}
</Tabs.Root>
