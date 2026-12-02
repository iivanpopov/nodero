<script lang="ts">
  import type { LayoutProps } from './$types'

  import 'virtual:uno.css'
  import '@nodero/ui/styles.css'
  import '../assets/styles/global.css'

  let { children }: LayoutProps = $props()
</script>

{@render children()}
