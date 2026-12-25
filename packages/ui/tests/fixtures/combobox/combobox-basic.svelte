<script lang="ts">
  import { Button, Combobox } from "../../../src/index"

  interface Props {
    value?: string
    onValueChange?: (value: string) => void
    onSelectItem?: (value: string) => void
  }

  let { value = $bindable("alpha"), onValueChange, onSelectItem }: Props = $props()

  const groupLabelId = $props.id()
</script>

<div style="display: grid; place-items: center; min-height: 100dvh; padding: 24px;">
  <Combobox.Root bind:value {onValueChange}>
    <Combobox.Trigger>
      {#snippet render(props)}
        <Button {...props} variant="ghost" data-testid="trigger">
          <Combobox.Value placeholder="Select workspace" data-testid="value" />
          <span data-slot="combobox-chevron" data-testid="chevron" aria-hidden="true">v</span>
        </Button>
      {/snippet}
    </Combobox.Trigger>

    <Combobox.Popup side="bottom" align="start" data-testid="popup">
      <div style="display: flex; gap: 4px; align-items: center;">
        <Combobox.Input placeholder="Find workspace..." data-testid="input" />
        <Combobox.Clear data-testid="clear">x</Combobox.Clear>
      </div>
      <Combobox.List data-testid="list">
        <Combobox.Empty data-testid="empty">No workspaces found.</Combobox.Empty>
        <Combobox.Group aria-labelledby={groupLabelId} data-testid="group">
          <Combobox.GroupLabel id={groupLabelId} data-testid="group-label">
            Workspaces
          </Combobox.GroupLabel>
          <Combobox.Item
            value="alpha"
            label="Alpha Team"
            keywords={["primary"]}
            data-testid="item-alpha"
            onSelect={onSelectItem}
          >
            <span>Alpha Team</span>
            <Combobox.ItemIndicator data-testid="check-alpha">✓</Combobox.ItemIndicator>
          </Combobox.Item>
          <Combobox.Item
            value="beta"
            label="Beta Labs"
            keywords={["staging"]}
            data-testid="item-beta"
            onSelect={onSelectItem}
          >
            <span>Beta Labs</span>
            <Combobox.ItemIndicator data-testid="check-beta">✓</Combobox.ItemIndicator>
          </Combobox.Item>
          <Combobox.Item
            value="gamma"
            label="Gamma Corp"
            disabled
            data-testid="item-gamma"
            onSelect={onSelectItem}
          >
            <span>Gamma Corp</span>
            <Combobox.ItemIndicator data-testid="check-gamma">✓</Combobox.ItemIndicator>
          </Combobox.Item>
        </Combobox.Group>
      </Combobox.List>
      <Combobox.Separator data-testid="separator" />
    </Combobox.Popup>
  </Combobox.Root>
</div>
