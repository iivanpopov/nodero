<script lang="ts">
  import { Button } from '@nodero/ui'
</script>

<div class="wrapper">
  <div class="hero"></div>
  <div class="auth">
    <p>Authorization</p>
    <Button>
      <span data-text="ti" class="i-logos:google-icon"></span>
      Continue with Google
    </Button>
  </div>
</div>

<style>
  .wrapper {
    height: 100%;
    display: flex;
  }

  .hero {
    height: 100%;
    flex-grow: 2;
  }

  .auth {
    display: flex;
    height: 100%;
    flex-grow: 1;
    justify-content: center;
    padding-top: var(--spacing-5xl);
  }
</style>
