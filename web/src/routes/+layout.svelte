<script lang="ts">
  import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query'

  import type { LayoutProps } from './$types'

  import '@nodero/ui/styles.css'
  import '../assets/styles/global.css'

  let { children }: LayoutProps = $props()

  const client = new QueryClient()
</script>

<QueryClientProvider {client}>
  {@render children()}
</QueryClientProvider>
