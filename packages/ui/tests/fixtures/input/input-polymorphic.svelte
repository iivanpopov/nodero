<script lang="ts">
  import { Input } from "../../../src/index"
</script>

<Input
  aria-label="Workspace name"
  class="custom-input"
  style="letter-spacing: 0.02em;"
  data-testid="input"
>
  {#snippet render(props)}
    <input {...props} />
  {/snippet}
</Input>
