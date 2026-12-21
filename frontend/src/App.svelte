<script lang="ts">
  import { onMount } from 'svelte';
  import { ModeWatcher } from 'mode-watcher';
  import { Toaster } from '$lib/components/ui/sonner';
  import { auth } from '$lib/auth.svelte';
  import { router } from '$lib/router.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import AppShell from '$lib/components/AppShell.svelte';
  import LandingPage from './routes/LandingPage.svelte';
  import LoginPage from './routes/LoginPage.svelte';
  import DashboardPage from './routes/DashboardPage.svelte';
  import PostsPage from './routes/PostsPage.svelte';
  import PostEditorPage from './routes/PostEditorPage.svelte';
  import ComposerPage from './routes/ComposerPage.svelte';
  import MediaPage from './routes/MediaPage.svelte';
  import SchedulePage from './routes/SchedulePage.svelte';
  import AnalyticsPage from './routes/AnalyticsPage.svelte';
  import SettingsPage from './routes/SettingsPage.svelte';
  import IdeasPage from './routes/IdeasPage.svelte';
  import RepliesPage from './routes/RepliesPage.svelte';
  import CampaignsPage from './routes/CampaignsPage.svelte';
  import CampaignDetailPage from './routes/CampaignDetailPage.svelte';
  import ShareReportPage from './routes/ShareReportPage.svelte';
  import { inbox } from '$lib/inbox.svelte';
  import { Button } from '$lib/components/ui/button';

  onMount(async () => {
    const [user] = await Promise.all([auth.init(), auth.loadProviders()]);
    if (user) {
      appSettings.load();
    }
  });

  $effect(() => {
    if (!auth.initialized) return;
    if (auth.isAuthenticated) inbox.start();
    else inbox.stop();
    const routeName = router.route.name;
    const isGuestAllowed = routeName === 'login' || routeName === 'home' || routeName === 'share-campaign';
    if (!auth.isAuthenticated && !isGuestAllowed) {
      const target = router.pathname + router.search;
      router.navigate(`/login?redirect=${encodeURIComponent(target)}`, { replace: true });
    } else if (auth.isAuthenticated && routeName === 'login') {
      const redirectTo = router.query.get('redirect');
      router.navigate(redirectTo && redirectTo.startsWith('/') ? redirectTo : '/', { replace: true });
    }
  });
</script>

<ModeWatcher />
<Toaster richColors position="top-center" />

{#if router.route.name === 'share-campaign'}
  {#key router.route.params.token}
    <ShareReportPage token={router.route.params.token} />
  {/key}
{:else if !auth.initialized}
  <div class="min-h-dvh flex items-center justify-center bg-background">
    <div class="flex items-center gap-2.5 text-sm text-muted-foreground">
      <span class="size-2.5 rounded-full bg-brand animate-pulse" aria-hidden="true"></span>
      <span>Memuat Utas...</span>
    </div>
  </div>
{:else if router.route.name === 'login'}
  <LoginPage />
{:else if !auth.isAuthenticated}
  <LandingPage />
{:else}
  <AppShell>
    {#if router.route.name === 'home'}
      <DashboardPage />
    {:else if router.route.name === 'posts'}
      <PostsPage />
    {:else if router.route.name === 'post-new'}
      <PostEditorPage postId={null} />
    {:else if router.route.name === 'post-edit'}
      {#key router.route.params.id}
        <PostEditorPage postId={router.route.params.id} />
      {/key}
    {:else if router.route.name === 'composer'}
      <ComposerPage />
    {:else if router.route.name === 'media'}
      <MediaPage />
    {:else if router.route.name === 'schedule'}
      <SchedulePage />
    {:else if router.route.name === 'analytics'}
      <AnalyticsPage />
    {:else if router.route.name === 'settings'}
      <SettingsPage />
    {:else if router.route.name === 'ideas'}
      <IdeasPage />
    {:else if router.route.name === 'replies'}
      <RepliesPage />
    {:else if router.route.name === 'campaigns'}
      <CampaignsPage />
    {:else if router.route.name === 'campaign-detail'}
      {#key router.route.params.id}
        <CampaignDetailPage campaignId={router.route.params.id} />
      {/key}
    {:else}
      <div class="py-16 text-center space-y-3">
        <h1 class="text-xl font-semibold">Halaman tidak ditemukan</h1>
        <p class="text-sm text-muted-foreground">Alamat yang Anda buka tidak tersedia.</p>
        <Button
          href="/"
          onclick={(e: MouseEvent) => {
            e.preventDefault();
            router.navigate('/');
          }}
        >
          Kembali ke Beranda
        </Button>
      </div>
    {/if}
  </AppShell>
{/if}
