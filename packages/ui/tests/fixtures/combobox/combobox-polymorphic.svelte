<script lang="ts">
  import { Button, Combobox } from "../../../src/index"
</script>

<Combobox.Root value="alpha">
  <Combobox.Trigger class="custom-trigger" style="letter-spacing: 0.02em;" data-testid="trigger">
    {#snippet render(props)}
      <Button {...props} variant="ghost">
        <Combobox.Value data-testid="value" />
      </Button>
    {/snippet}
  </Combobox.Trigger>

  <Combobox.Popup class="custom-popup" data-testid="popup">
    <Combobox.Input class="custom-input" data-testid="input" />
    <Combobox.List data-testid="list">
      <Combobox.Item value="alpha" label="Alpha Team" class="custom-item" data-testid="item-alpha">
        Alpha Team
      </Combobox.Item>
    </Combobox.List>
  </Combobox.Popup>
</Combobox.Root>
