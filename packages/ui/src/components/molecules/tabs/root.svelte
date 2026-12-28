<script lang="ts">
  import { Tabs } from "@iivanpopov/vessel"

  let { value = $bindable(""), class: className, ...external }: Tabs.TabsRootProps = $props()
</script>

<Tabs.Root {...external} class={["nds-tabs", className]} bind:value />

<style>
  @layer nds {
    :global {
      .nds-tabs {
        display: flex;
        flex-direction: column;
        gap: var(--spacing-lg);
      }
    }
  }
</style>
