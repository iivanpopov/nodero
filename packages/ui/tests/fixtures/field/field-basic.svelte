<script lang="ts">
  import { Field } from "../../../src/index"

  interface Props {
    value?: string
    errors?: ReadonlyArray<string | { message?: string }>
    disabled?: boolean
    invalid?: boolean
    showDescription?: boolean
  }

  let {
    value = $bindable(""),
    errors = [],
    disabled = false,
    invalid = false,
    showDescription = true,
  }: Props = $props()

  const descriptionId = $props.id()
</script>

<Field.Root {disabled} {invalid} data-testid="root">
  <Field.Label data-testid="label">Workspace name</Field.Label>
  <Field.Control
    aria-describedby={descriptionId}
    bind:value
    placeholder="My Team"
    data-testid="control"
  />
  <Field.Description
    id={descriptionId}
    data-testid="description"
    hidden={!showDescription || undefined}
  >
    Display name shown in the switcher.
  </Field.Description>
  <Field.Error {errors} data-testid="error" />
</Field.Root>
