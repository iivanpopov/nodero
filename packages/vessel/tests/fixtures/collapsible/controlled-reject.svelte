<script lang="ts">
  import { Collapsible } from "../../../src/index"
</script>

<Collapsible.Root data-testid="root" bind:open={() => false, () => {}}>
  <Collapsible.Trigger data-testid="trigger">Empty</Collapsible.Trigger>
  <Collapsible.Content data-testid="content">Body</Collapsible.Content>
</Collapsible.Root>
