<script lang="ts">
  import { Tabs } from "@iivanpopov/vessel"

  let { class: className, ...external }: Tabs.TabsPanelProps = $props()
</script>

<Tabs.Panel {...external} class={["nds-tabs-panel", className]} />
