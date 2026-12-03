<script lang="ts">
  import { Typography } from '@nodero/ui'

  import type { PageProps } from './$types'

  let { data }: PageProps = $props()
</script>

<main>
  <Typography variant="title">Dashboard</Typography>
  <Typography>{data.user.email}</Typography>
</main>
