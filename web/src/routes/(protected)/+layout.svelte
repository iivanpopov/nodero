<script lang="ts">
  import { page } from '$app/state'
  import { Button, IconButton, Typography } from '@nodero/ui'

  import type { LayoutProps } from './$types'

  let { children, data }: LayoutProps = $props()

  const navItems = [
    { href: '/', label: 'Home', icon: 'i-hugeicons:home-09' },
    { href: '/devices', label: 'Device groups', icon: 'i-hugeicons:laptop' },
    { href: '/rules', label: 'Rule groups', icon: 'i-hugeicons:ban' },
  ] as const

  const [left, right] = $derived(data.user.email.split('@'))
  const masked = $derived(
    left.at(0) + '*'.repeat(Math.max(1, left.length - 2)) + left.at(left.length - 1) + '@' + right,
  )
  let shouldShowEmail = $state(false)
  let timeout: ReturnType<typeof setTimeout> | undefined

  const handleShowEmail = () => {
    shouldShowEmail = !shouldShowEmail
    clearTimeout(timeout)

    if (shouldShowEmail) {
      timeout = setTimeout(() => {
        shouldShowEmail = false
      }, 1000)
    }
  }
</script>

<div class="layout">
  <header>
    <a href="/" class="logo" aria-label="Nodero Home">
      <img src="/favicon.svg" alt="Nodero logo" width="18" height="18" />
    </a>

    <div class="right">
      <Button variant="ghost" onclick={handleShowEmail} title="Toggle email visibility">
        <Typography muted variant="caption">{shouldShowEmail ? data.user.email : masked}</Typography
        >
      </Button>
    </div>
  </header>

  <aside>
    <nav>
      {#each navItems as item (item.href)}
        <IconButton>
          {#snippet render(props)}
            <a
              {...props}
              href={item.href}
              title={item.label}
              aria-label={item.label}
              aria-current={page.url.pathname === item.href ? 'page' : null}
            >
              <span class={item.icon}></span>
            </a>
          {/snippet}
        </IconButton>
      {/each}
    </nav>

    <IconButton variant="ghost" title="Toggle sidebar">
      <span class="i-hugeicons:panel-left"></span>
    </IconButton>
  </aside>

  <main>
    {@render children()}
  </main>
</div>

<style>
  .layout {
    --sidebar-width: 52px;

    display: grid;
    grid-template-columns: var(--sidebar-width) 1fr;
    grid-template-rows: auto minmax(0, 1fr);
    grid-template-areas:
      'header header'
      'aside main';
    height: 100dvh;
    overflow: hidden;
  }

  header {
    grid-area: header;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--border);
    padding-block: var(--spacing-sm);
    padding-right: var(--spacing-sm);

    .logo {
      width: var(--sidebar-width);
      display: grid;
      place-items: center;
      flex-shrink: 0;
    }

    .right {
      display: flex;
      align-items: center;
      gap: var(--spacing-md);
    }
  }

  aside {
    grid-area: aside;
    border-right: 1px solid var(--border);
    padding-block: var(--spacing-sm);
    padding-bottom: var(--spacing-md);
    overflow-y: auto;
    display: flex;
    justify-content: space-between;
    flex-direction: column;

    nav {
      display: flex;
      flex-direction: column;
      align-items: center;
      gap: var(--spacing-xs);
    }
  }

  main {
    grid-area: main;
    padding: var(--spacing-lg);
    overflow-y: auto;
    min-width: 0;
  }
</style>
