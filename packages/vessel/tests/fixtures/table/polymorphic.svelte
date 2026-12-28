<script lang="ts">
  import type { AttachmentLog } from "../../contract"
  import { Table } from "../../../src/index"
  import {
    createAttachmentTracker,
    SVELTE_API_CLASS,
    SVELTE_API_CONDITIONAL_CLASS,
    SVELTE_API_STYLE,
  } from "../../contract"

  export interface Props {
    label?: string
    attachments?: AttachmentLog
  }

  let { label, attachments }: Props = $props()

  const attach = $derived(createAttachmentTracker(attachments))
  const apiClass = [SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]
</script>

<Table.Root
  {label}
  class={apiClass}
  style={SVELTE_API_STYLE}
  --test-api-token="root"
  data-testid="root"
  {@attach attach("root")}
>
  {#snippet render(rootProps)}
    <section {...rootProps}>
      <Table.Content
        class={apiClass}
        style={SVELTE_API_STYLE}
        --test-api-token="content"
        data-testid="content"
        {@attach attach("content")}
      >
        {#snippet render(contentProps)}
          <!-- WHY: Svelte compiles `--*` props into `<svelte-css-wrapper>`, which the HTML parser foster-parents out of literal `<table>`/`<thead>`/`<tbody>`/`<tfoot>`/`<tr>` tags. -->
          <table {...contentProps}>
            <Table.Caption
              class={apiClass}
              style={`${SVELTE_API_STYLE}; --test-api-token: caption`}
              data-testid="caption"
              {@attach attach("caption")}
            >
              {#snippet render(captionProps)}
                <caption {...captionProps}>
                  Keys
                </caption>
              {/snippet}
            </Table.Caption>
            <Table.Header
              class={apiClass}
              style={`${SVELTE_API_STYLE}; --test-api-token: header`}
              data-testid="header"
              {@attach attach("header")}
            >
              {#snippet render(headerProps)}
                <thead {...headerProps}>
                  <Table.Row
                    class={apiClass}
                    style={`${SVELTE_API_STYLE}; --test-api-token: row`}
                    data-testid="row"
                    {@attach attach("row")}
                  >
                    {#snippet render(rowProps)}
                      <tr {...rowProps}>
                        <Table.Head
                          align="end"
                          class={apiClass}
                          style={`${SVELTE_API_STYLE}; --test-api-token: head`}
                          data-testid="head"
                          {@attach attach("head")}
                        >
                          {#snippet render(headProps)}
                            <th {...headProps}>Key</th>
                          {/snippet}
                        </Table.Head>
                      </tr>
                    {/snippet}
                  </Table.Row>
                </thead>
              {/snippet}
            </Table.Header>
            <Table.Body
              class={apiClass}
              style={`${SVELTE_API_STYLE}; --test-api-token: body`}
              data-testid="body"
              {@attach attach("body")}
            >
              {#snippet render(bodyProps)}
                <tbody {...bodyProps}>
                  <Table.Row>
                    <Table.Cell
                      align="center"
                      class={apiClass}
                      style={`${SVELTE_API_STYLE}; --test-api-token: cell`}
                      data-testid="cell"
                      {@attach attach("cell")}
                    >
                      {#snippet render(cellProps)}
                        <td {...cellProps}>ndr_12345678</td>
                      {/snippet}
                    </Table.Cell>
                  </Table.Row>
                </tbody>
              {/snippet}
            </Table.Body>
            <Table.Footer
              class={apiClass}
              style={`${SVELTE_API_STYLE}; --test-api-token: footer`}
              data-testid="footer"
              {@attach attach("footer")}
            >
              {#snippet render(footerProps)}
                <tfoot {...footerProps}>
                  <Table.Row>
                    <Table.Cell>1 key</Table.Cell>
                  </Table.Row>
                </tfoot>
              {/snippet}
            </Table.Footer>
          </table>
        {/snippet}
      </Table.Content>
    </section>
  {/snippet}
</Table.Root>
