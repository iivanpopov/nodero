<script lang="ts">
  import { QueryClientProvider } from "@tanstack/svelte-query"

  import { queryClient } from "#common/lib/query-client.ts"

  import type { LayoutProps } from "./$types"

  import "@nodero/ui/styles.css"
  import "#assets/styles/global.css"

  let { children }: LayoutProps = $props()
</script>

<QueryClientProvider client={queryClient}>
  {@render children()}
</QueryClientProvider>
