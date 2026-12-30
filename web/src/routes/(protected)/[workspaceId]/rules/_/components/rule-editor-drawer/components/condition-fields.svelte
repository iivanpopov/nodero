<script lang="ts">
  import { Code, Field } from "@nodero/ui"

  import type { BuiltinVariableDTO, RulePayloadDTO, VariableDTO } from "#api"

  import type { ConditionDraft } from "../lib/condition.ts"
  import VarPatternInput from "./var-pattern-input.svelte"

  interface Props {
    conditionType: RulePayloadDTO["condition_type"]
    draft: ConditionDraft
    builtins: BuiltinVariableDTO[]
    variables: VariableDTO[]
  }

  let { conditionType, draft = $bindable(), builtins, variables }: Props = $props()
</script>

{#if conditionType === "path"}
  <div class="field">
    <label class="label" for="rule-pattern">Path pattern</label>
    <VarPatternInput
      id="rule-pattern"
      value={draft.pattern}
      {builtins}
      {variables}
      onValueChange={(next) => (draft.pattern = next)}
    />
    <span class="caption">
      Type <Code>{`{{`}</Code> for autocomplete. Wildcards <Code>*</Code> allowed.
    </span>
  </div>
{:else if conditionType === "publisher"}
  <div class="stack">
    <Field.Root>
      <Field.Label>Publisher</Field.Label>
      <Field.Control
        bind:value={draft.publisher.publisher}
        placeholder="O=GOOGLE LLC, L=MOUNTAIN VIEW, S=CALIFORNIA, C=US"
      />
    </Field.Root>
    <div class="pair">
      <Field.Root>
        <Field.Label>Product</Field.Label>
        <Field.Control bind:value={draft.publisher.product} placeholder="*" />
      </Field.Root>
      <Field.Root>
        <Field.Label>Binary</Field.Label>
        <Field.Control bind:value={draft.publisher.binary} placeholder="*" />
      </Field.Root>
    </div>
    <div class="pair">
      <Field.Root>
        <Field.Label>Min version</Field.Label>
        <Field.Control bind:value={draft.publisher.min_version} placeholder="0.0.0.0" />
      </Field.Root>
      <Field.Root>
        <Field.Label>Max version</Field.Label>
        <Field.Control bind:value={draft.publisher.max_version} placeholder="*" />
      </Field.Root>
    </div>
  </div>
{:else}
  <div class="stack">
    <Field.Root>
      <Field.Label>SHA256 hash</Field.Label>
      <Field.Control bind:value={draft.hash.hash} placeholder="0x..." />
    </Field.Root>
    <div class="pair">
      <Field.Root>
        <Field.Label>Source file name</Field.Label>
        <Field.Control bind:value={draft.hash.file_name} placeholder="tool.exe" />
      </Field.Root>
      <Field.Root>
        <Field.Label>File length (bytes)</Field.Label>
        <Field.Control type="number" min="0" bind:value={draft.hash.file_length} />
      </Field.Root>
    </div>
  </div>
{/if}

<style>
  .field {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-xs);
    min-inline-size: 0;
  }

  .label {
    font-size: var(--typography-sm);
    font-weight: 500;
    line-height: 1.4;
    color: var(--foreground);
  }

  .caption {
    margin: 0;
    font-size: var(--typography-sm);
    color: var(--muted-foreground);
  }

  .pair {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: var(--spacing-sm);
  }

  .stack {
    display: flex;
    flex-direction: column;
    gap: var(--spacing-sm);
  }

  @media (width < 48rem) {
    .pair {
      grid-template-columns: 1fr;
    }
  }
</style>
