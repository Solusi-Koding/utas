<script lang="ts">
  import { onMount } from 'svelte';
  import {
    RefreshCw,
    ExternalLink,
    Loader2,
    Download,
    Sparkles,
    Search,
    X,
    Eye,
    TrendingUp,
    TrendingDown,
    Heart,
    Users,
    Activity,
    Clock,
    Tag,
    Flame,
    FolderKanban
  } from '@lucide/svelte';
  import { AreaChart, BarChart, LineChart } from 'layerchart';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { formatDateShort, formatDateTime, formatNumber } from '$lib/format';
  import type {
    AnalyticsPostRow,
    AnalyticsPostsResponse,
    AnalyticsSummaryResponse,
    PaginationMeta,
    Post
  } from '$lib/types';
  import * as Chart from '$lib/components/ui/chart';
  import * as Card from '$lib/components/ui/card';
  import * as Tabs from '$lib/components/ui/tabs';
  import * as Dialog from '$lib/components/ui/dialog';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Label } from '$lib/components/ui/label';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import Pagination from '$lib/components/Pagination.svelte';

  let days = $state<'7' | '30' | '90'>('30');
  let sort = $state<'views' | 'likes' | 'replies' | 'reposts' | 'engagement' | 'published_at'>('views');
  let dailyMode = $state<'views' | 'interactions'>('views');
  let searchInput = $state('');
  let page = $state(1);
  let perPage = $state(20);
  let meta = $state<PaginationMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let remixingId = $state<number | null>(null);
  let remixDialogPost = $state<Post | null>(null);
  let remixAngle = $state('');
  let remixCount = $state(5);
  let debounceTimer: ReturnType<typeof setTimeout> | null = null;

  const remixAnglePresets = [
    'Sudut pandang kontra / opini tegas',
    'Lebih singkat & padat (3–4 poin)',
    'Fokus ke angka, fakta & studi kasus',
    'Cerita personal / pengalaman langsung'
  ];

  let loading = $state(true);
  let refreshing = $state(false);
  let error = $state<string | null>(null);
  let summary = $state<AnalyticsSummaryResponse | null>(null);
  let postRows = $state<AnalyticsPostRow[]>([]);

  const tz = $derived(appSettings.timezone);

  function postsQuery() {
    const params = new URLSearchParams({ days, sort, page: String(page), per_page: String(perPage) });
    if (searchInput.trim()) params.set('q', searchInput.trim());
    return params.toString();
  }

  async function fetchAnalytics() {
    loading = true;
    error = null;
    try {
      const [sumRes, postsRes] = await Promise.all([
        api.get<AnalyticsSummaryResponse>(`/api/analytics/summary?days=${days}`),
        api.get<AnalyticsPostsResponse>(`/api/analytics/posts?${postsQuery()}`)
      ]);
      summary = sumRes;
      postRows = postsRes.data;
      if (postsRes.meta) meta = postsRes.meta;
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Gagal memuat analitik.';
    } finally {
      loading = false;
    }
  }

  async function fetchPostsOnly() {
    try {
      const res = await api.get<AnalyticsPostsResponse>(`/api/analytics/posts?${postsQuery()}`);
      postRows = res.data;
      if (res.meta) meta = res.meta;
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengurutkan data.');
    }
  }

  function onSearchInput() {
    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      page = 1;
      fetchPostsOnly();
    }, 300);
  }

  function filterByTopic(topic: string) {
    searchInput = searchInput === topic ? '' : topic;
    page = 1;
    fetchPostsOnly();
  }

  function openRemixDialog(p: Post) {
    remixDialogPost = p;
    remixAngle = '';
    remixCount = Math.min(10, Math.max(2, p.items.length || 5));
  }

  async function submitRemix(e: SubmitEvent) {
    e.preventDefault();
    if (!remixDialogPost) return;
    const postId = remixDialogPost.id;
    remixingId = postId;
    try {
      const res = await api.post<{ post: Post }>('/api/ai/remix', {
        post_id: postId,
        angle: remixAngle.trim(),
        count: Math.min(10, Math.max(2, Number(remixCount) || 5))
      });
      remixDialogPost = null;
      toast.success('Draf remix AI siap diedit.');
      router.navigate(`/posts/${res.post.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membuat remix AI.');
    } finally {
      remixingId = null;
    }
  }

  const heatmapGrid = $derived.by(() => {
    const cells = summary?.heatmap ?? [];
    const map = new Map<string, { posts: number; avg_views: number }>();
    let maxAvg = 1;
    for (const c of cells) {
      map.set(`${c.day}-${c.hour}`, { posts: c.posts, avg_views: c.avg_views });
      if (c.avg_views > maxAvg) maxAvg = c.avg_views;
    }
    return { map, maxAvg };
  });

  const dayShortNames = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

  async function handleRefresh() {
    refreshing = true;
    try {
      await api.post('/api/analytics/refresh');
      toast.success('Data analitik diperbarui.');
      await fetchAnalytics();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperbarui data.');
    } finally {
      refreshing = false;
    }
  }

  async function syncAnalyticsInBackground() {
    try {
      const res = await api.post<{ updated: boolean }>('/api/sync/context', { context: 'analytics' });
      if (res?.updated) {
        await fetchAnalytics();
      }
    } catch {
      // silent background sync
    }
  }

  onMount(() => {
    fetchAnalytics().then(() => syncAnalyticsInBackground());
  });

  function pctDelta(curr: number, prev: number): { text: string; positive: boolean | null } {
    if (prev <= 0) {
      if (curr <= 0) return { text: '0%', positive: null };
      return { text: '+100%', positive: true };
    }
    const diff = ((curr - prev) / prev) * 100;
    const rounded = Math.round(diff);
    return {
      text: `${rounded >= 0 ? '+' : ''}${rounded}%`,
      positive: rounded > 0 ? true : rounded < 0 ? false : null
    };
  }

  function postThumb(post: Post): string | null {
    for (const it of post.items) {
      if (it.media.length > 0) return it.media[0].url;
    }
    return null;
  }

  const viewsChartConfig = {
    views: { label: 'Tayangan', color: 'var(--brand)' }
  } satisfies Chart.ChartConfig;

  const interactionsChartConfig = {
    likes: { label: 'Suka', color: '#ea580c' },
    replies: { label: 'Balasan', color: '#0d9488' },
    reposts: { label: 'Repost', color: '#4f46e5' }
  } satisfies Chart.ChartConfig;

  const followersChartConfig = {
    followers: { label: 'Pengikut', color: '#10b981' }
  } satisfies Chart.ChartConfig;

  const bestHoursChartConfig = {
    avg_views: { label: 'Rata-rata tayangan', color: 'var(--brand)' }
  } satisfies Chart.ChartConfig;

  const dailyChartData = $derived.by(() => {
    return (summary?.daily ?? []).map((d) => ({
      ...d,
      label: formatDateShort(d.date + 'T00:00:00Z', tz)
    }));
  });

  const hasDailyViews = $derived(dailyChartData.some((d) => (d.views ?? 0) > 0));
  const hasDailyInteractions = $derived(
    dailyChartData.some((d) => (d.likes ?? 0) > 0 || (d.replies ?? 0) > 0 || (d.reposts ?? 0) > 0)
  );
  const followerDays = $derived(dailyChartData.filter((d) => (d.followers ?? 0) > 0).length);
  const hasFollowers = $derived(followerDays >= 2);
  const followerChartData = $derived(dailyChartData.filter((d) => (d.followers ?? 0) > 0));
  const followerDomain = $derived.by((): [number, number] => {
    const vals = dailyChartData.map((d) => d.followers ?? 0).filter((v) => v > 0);
    if (vals.length === 0) return [0, 1];
    const lo = Math.min(...vals);
    const hi = Math.max(...vals);
    const pad = Math.max(5, Math.round((hi - lo) * 0.15));
    return [Math.max(0, lo - pad), hi + pad];
  });
  const axisProps = { xAxis: { tickOcclusion: { priority: 'start-end' as const, padding: 12 } } };

  const bestHoursData = $derived.by(() => {
    return (summary?.best_hours ?? [])
      .slice()
      .sort((a, b) => a.hour - b.hour)
      .map((h) => ({
        ...h,
        label: `${String(h.hour).padStart(2, '0')}:00`
      }));
  });

  const topHour = $derived.by(() => {
    const list = summary?.best_hours ?? [];
    if (list.length === 0) return null;
    return list.reduce((best, cur) => (cur.avg_views > best.avg_views ? cur : best), list[0]);
  });

  const peakDay = $derived.by(() => {
    if (dailyChartData.length === 0) return null;
    const best = dailyChartData.reduce((a, b) => (b.views > a.views ? b : a), dailyChartData[0]);
    return best.views > 0 ? best : null;
  });

  const topTopic = $derived(summary?.topics?.[0] ?? null);
  const maxTopicViews = $derived(Math.max(1, ...(summary?.topics ?? []).map((t) => t.views)));
  const maxRowViews = $derived(Math.max(1, ...postRows.map((r) => r.metrics.views)));

  const currInteractions = $derived(
    summary
      ? summary.totals.likes + summary.totals.replies + summary.totals.reposts + summary.totals.quotes
      : 0
  );
  const prevInteractions = $derived(
    summary
      ? summary.previous.likes +
          summary.previous.replies +
          summary.previous.reposts +
          summary.previous.quotes
      : 0
  );
  const currER = $derived(
    summary && summary.totals.views > 0 ? (currInteractions / summary.totals.views) * 100 : 0
  );
  const prevER = $derived(
    summary && summary.previous.views > 0 ? (prevInteractions / summary.previous.views) * 100 : 0
  );
</script>

<div class="space-y-6">
  <!-- Header -->
  <div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Analitik</h1>
      <p class="text-sm text-muted-foreground mt-0.5">
        {#if summary?.refreshed_at}
          Terakhir diperbarui {formatDateTime(summary.refreshed_at, tz)}
        {:else}
          Statistik performa utas, topik, dan pertumbuhan pengikut.
        {/if}
      </p>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Tabs.Root
        value={days}
        onValueChange={(v) => {
          days = v as '7' | '30' | '90';
          page = 1;
          fetchAnalytics();
        }}
      >
        <Tabs.List class="h-9">
          <Tabs.Trigger value="7" class="h-full px-3 text-xs sm:text-sm">7 hari</Tabs.Trigger>
          <Tabs.Trigger value="30" class="h-full px-3 text-xs sm:text-sm">30 hari</Tabs.Trigger>
          <Tabs.Trigger value="90" class="h-full px-3 text-xs sm:text-sm">90 hari</Tabs.Trigger>
        </Tabs.List>
      </Tabs.Root>

      <Button
        variant="outline"
        size="sm"
        href={`/api/analytics/export?days=${days}&sort=${sort}`}
        download
        class="h-9 gap-1.5"
      >
        <Download class="size-3.5" aria-hidden="true" />
        <span class="hidden sm:inline">Ekspor CSV</span>
      </Button>

      <Button variant="outline" size="sm" onclick={handleRefresh} disabled={refreshing} class="h-9 gap-1.5">
        {#if refreshing}
          <Loader2 class="size-4 animate-spin" aria-hidden="true" />
        {:else}
          <RefreshCw class="size-4" aria-hidden="true" />
        {/if}
        Perbarui
      </Button>
    </div>
  </div>

  {#if loading}
    <div class="space-y-4">
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
        <Skeleton class="h-28 rounded-xl" />
        <Skeleton class="h-28 rounded-xl" />
        <Skeleton class="h-28 rounded-xl" />
        <Skeleton class="h-28 rounded-xl" />
      </div>
      <Skeleton class="h-72 w-full rounded-xl" />
      <div class="grid gap-4 lg:grid-cols-2">
        <Skeleton class="h-64 rounded-xl" />
        <Skeleton class="h-64 rounded-xl" />
      </div>
    </div>
  {:else if error}
    <Card.Root>
      <Card.Content class="py-10 text-center space-y-3">
        <p class="text-sm text-destructive">{error}</p>
        <Button variant="outline" size="sm" onclick={fetchAnalytics} class="gap-2">
          <RefreshCw class="size-4" aria-hidden="true" />
          Coba lagi
        </Button>
      </Card.Content>
    </Card.Root>
  {:else if summary}
    {@const dViews = pctDelta(summary.totals.views, summary.previous.views)}
    {@const dInter = pctDelta(currInteractions, prevInteractions)}
    {@const dER = pctDelta(Math.round(currER * 100), Math.round(prevER * 100))}

    <!-- KPI Cards -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
      <Card.Root class="border-border/80">
        <Card.Content class="p-4 space-y-2">
          <div class="flex items-center justify-between text-xs text-muted-foreground">
            <span class="font-medium">Total tayangan</span>
            <Eye class="size-4 text-muted-foreground/70" aria-hidden="true" />
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <p class="text-2xl sm:text-3xl font-semibold tracking-tight tabular-nums">
              {formatNumber(summary.totals.views)}
            </p>
            <span
              class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium tabular-nums {dViews.positive === true
                ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
                : dViews.positive === false
                  ? 'bg-destructive/10 text-destructive'
                  : 'bg-muted text-muted-foreground'}"
            >
              {#if dViews.positive === true}
                <TrendingUp class="size-3" aria-hidden="true" />
              {:else if dViews.positive === false}
                <TrendingDown class="size-3" aria-hidden="true" />
              {/if}
              {dViews.text}
            </span>
          </div>
          <p class="text-xs text-muted-foreground tabular-nums">
            {formatNumber(summary.previous.views)} pada {days} hari sebelumnya
          </p>
        </Card.Content>
      </Card.Root>

      <Card.Root class="border-border/80">
        <Card.Content class="p-4 space-y-2">
          <div class="flex items-center justify-between text-xs text-muted-foreground">
            <span class="font-medium">Engagement rate</span>
            <Activity class="size-4 text-muted-foreground/70" aria-hidden="true" />
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <p class="text-2xl sm:text-3xl font-semibold tracking-tight tabular-nums">
              {currER.toFixed(1)}%
            </p>
            <span
              class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium tabular-nums {dER.positive === true
                ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
                : dER.positive === false
                  ? 'bg-destructive/10 text-destructive'
                  : 'bg-muted text-muted-foreground'}"
            >
              {dER.text}
            </span>
          </div>
          <p class="text-xs text-muted-foreground tabular-nums">
            {prevER.toFixed(1)}% pada periode sebelumnya
          </p>
        </Card.Content>
      </Card.Root>

      <Card.Root class="border-border/80">
        <Card.Content class="p-4 space-y-2">
          <div class="flex items-center justify-between text-xs text-muted-foreground">
            <span class="font-medium">Total interaksi</span>
            <Heart class="size-4 text-muted-foreground/70" aria-hidden="true" />
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <p class="text-2xl sm:text-3xl font-semibold tracking-tight tabular-nums">
              {formatNumber(currInteractions)}
            </p>
            <span
              class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium tabular-nums {dInter.positive === true
                ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
                : dInter.positive === false
                  ? 'bg-destructive/10 text-destructive'
                  : 'bg-muted text-muted-foreground'}"
            >
              {dInter.text}
            </span>
          </div>
          <p class="text-xs text-muted-foreground tabular-nums truncate">
            {formatNumber(summary.totals.likes)} suka · {formatNumber(summary.totals.replies)} balasan · {formatNumber(summary.totals.reposts)} repost
          </p>
        </Card.Content>
      </Card.Root>

      <Card.Root class="border-border/80">
        <Card.Content class="p-4 space-y-2">
          <div class="flex items-center justify-between text-xs text-muted-foreground">
            <span class="font-medium">Pengikut</span>
            <Users class="size-4 text-muted-foreground/70" aria-hidden="true" />
          </div>
          <div class="flex items-baseline justify-between gap-2">
            <p class="text-2xl sm:text-3xl font-semibold tracking-tight tabular-nums">
              {formatNumber(summary.followers.current)}
            </p>
            <span
              class="inline-flex items-center gap-0.5 rounded-full px-2 py-0.5 text-[11px] font-medium tabular-nums {summary.followers.change > 0
                ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
                : summary.followers.change < 0
                  ? 'bg-destructive/10 text-destructive'
                  : 'bg-muted text-muted-foreground'}"
            >
              {summary.followers.change >= 0 ? '+' : ''}{formatNumber(summary.followers.change)}
            </span>
          </div>
          <p class="text-xs text-muted-foreground">
            Perubahan bersih dalam {days} hari
          </p>
        </Card.Content>
      </Card.Root>
    </div>

    <!-- Actionable Highlights Strip -->
    {#if peakDay || topHour || topTopic}
      <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
        {#if peakDay}
          <div class="flex items-center gap-3 rounded-xl border border-border bg-card px-4 py-3">
            <span class="size-8 rounded-lg bg-brand/20 text-foreground flex items-center justify-center shrink-0">
              <Flame class="size-4" aria-hidden="true" />
            </span>
            <div class="min-w-0">
              <p class="text-[11px] text-muted-foreground">Hari puncak</p>
              <p class="text-sm font-semibold truncate tabular-nums">
                {peakDay.label} · {formatNumber(peakDay.views)} tayangan
              </p>
            </div>
          </div>
        {/if}
        {#if topHour}
          <div class="flex items-center gap-3 rounded-xl border border-border bg-card px-4 py-3">
            <span class="size-8 rounded-lg bg-muted text-foreground flex items-center justify-center shrink-0">
              <Clock class="size-4" aria-hidden="true" />
            </span>
            <div class="min-w-0">
              <p class="text-[11px] text-muted-foreground">Jam terbaik</p>
              <p class="text-sm font-semibold truncate tabular-nums">
                {String(topHour.hour).padStart(2, '0')}:00 · rata-rata {formatNumber(topHour.avg_views)}
              </p>
            </div>
          </div>
        {/if}
        {#if topTopic}
          <button
            type="button"
            onclick={() => filterByTopic(topTopic.topic)}
            class="flex items-center gap-3 rounded-xl border border-border bg-card px-4 py-3 text-left hover:border-foreground/30 transition-colors"
          >
            <span class="size-8 rounded-lg bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 flex items-center justify-center shrink-0">
              <Tag class="size-4" aria-hidden="true" />
            </span>
            <div class="min-w-0">
              <p class="text-[11px] text-muted-foreground">Topik juara</p>
              <p class="text-sm font-semibold truncate tabular-nums">
                {topTopic.topic} · {topTopic.engagement_rate.toFixed(1)}% ER
              </p>
            </div>
          </button>
        {/if}
      </div>
    {/if}

    <!-- Daily Chart with Mode Toggle -->
    <Card.Root>
      <Card.Header class="pb-3">
        <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <Card.Title class="text-base">
              {dailyMode === 'views' ? 'Tayangan harian' : 'Interaksi harian'} ({days} hari terakhir)
            </Card.Title>
            <Card.Description class="text-xs">
              {dailyMode === 'views'
                ? 'Volume jangkauan akun Threads per hari.'
                : 'Suka, balasan, dan repost dari utas yang terbit per hari.'}
            </Card.Description>
          </div>
          <div class="inline-flex rounded-lg bg-muted p-0.5 self-start sm:self-auto">
            <button
              type="button"
              onclick={() => (dailyMode = 'views')}
              class="rounded-md px-3 py-1 text-xs font-medium transition-colors {dailyMode === 'views'
                ? 'bg-background text-foreground shadow-sm'
                : 'text-muted-foreground hover:text-foreground'}"
            >
              Tayangan
            </button>
            <button
              type="button"
              onclick={() => (dailyMode = 'interactions')}
              class="rounded-md px-3 py-1 text-xs font-medium transition-colors {dailyMode === 'interactions'
                ? 'bg-background text-foreground shadow-sm'
                : 'text-muted-foreground hover:text-foreground'}"
            >
              Interaksi
            </button>
          </div>
        </div>
      </Card.Header>
      <Card.Content>
        {#if dailyMode === 'views'}
          {#if !hasDailyViews}
            <div class="py-12 text-center space-y-1">
              <p class="text-sm font-medium">Belum ada tayangan di rentang ini</p>
              <p class="text-xs text-muted-foreground">Grafik terisi setelah utas terbit dan data tersinkron (otomatis tiap 3 jam, atau tekan Perbarui).</p>
            </div>
          {:else}
            <Chart.Container config={viewsChartConfig} class="h-64 w-full">
              <AreaChart
                data={dailyChartData}
                padding={{ left: 44, bottom: 24, top: 8, right: 12 }}
                x="label"
                props={axisProps}
                series={[{ key: 'views', label: 'Tayangan', color: 'var(--color-views)' }]}
              >
                {#snippet tooltip()}
                  <Chart.Tooltip />
                {/snippet}
              </AreaChart>
            </Chart.Container>
          {/if}
        {:else if !hasDailyInteractions}
          <div class="py-12 text-center space-y-1">
            <p class="text-sm font-medium">Belum ada interaksi di rentang ini</p>
            <p class="text-xs text-muted-foreground">Data suka, balasan, dan repost muncul setelah utas terbit mendapatkan respons.</p>
          </div>
        {:else}
          <Chart.Container config={interactionsChartConfig} class="h-64 w-full">
            <AreaChart
              data={dailyChartData}
              padding={{ left: 36, bottom: 24, top: 8, right: 12 }}
              x="label"
              props={axisProps}
              series={[
                { key: 'likes', label: 'Suka', color: 'var(--color-likes)' },
                { key: 'replies', label: 'Balasan', color: 'var(--color-replies)' },
                { key: 'reposts', label: 'Repost', color: 'var(--color-reposts)' }
              ]}
            >
              {#snippet tooltip()}
                <Chart.Tooltip />
              {/snippet}
            </AreaChart>
          </Chart.Container>
        {/if}
      </Card.Content>
    </Card.Root>

    <!-- Followers & Best Hours -->
    <div class="grid gap-4 lg:grid-cols-2">
      <Card.Root>
        <Card.Header class="pb-2">
          <div class="flex items-start justify-between gap-2">
            <div>
              <Card.Title class="text-base">Pertumbuhan pengikut</Card.Title>
              <Card.Description class="text-xs">Tren total pengikut akun dalam {days} hari.</Card.Description>
            </div>
            {#if hasFollowers}
              <Badge variant="outline" class="tabular-nums text-xs font-medium">
                {summary.followers.change >= 0 ? '+' : ''}{formatNumber(summary.followers.change)}
              </Badge>
            {/if}
          </div>
        </Card.Header>
        <Card.Content>
          {#if !hasFollowers}
            <div class="py-10 text-center">
              {#if followerDays === 1}
                <p class="text-3xl font-semibold tabular-nums">{formatNumber(summary.followers.current)}</p>
                <p class="mt-1 text-sm text-muted-foreground">pengikut hari ini</p>
              {/if}
              <p class="mx-auto mt-3 max-w-xs text-xs text-muted-foreground">
                Threads tidak menyediakan riwayat pengikut. Utas mencatatnya sekali sehari mulai akun terhubung, jadi grafik muncul setelah ada data 2 hari.
              </p>
            </div>
          {:else}
            <Chart.Container config={followersChartConfig} class="h-56 w-full">
              <LineChart
                data={followerChartData}
                padding={{ left: 48, bottom: 24, top: 8, right: 12 }}
                yDomain={followerDomain}
                x="label"
                props={axisProps}
                series={[{ key: 'followers', label: 'Pengikut', color: 'var(--color-followers)' }]}
              >
                {#snippet tooltip()}
                  <Chart.Tooltip />
                {/snippet}
              </LineChart>
            </Chart.Container>
          {/if}
        </Card.Content>
      </Card.Root>

      <Card.Root>
        <Card.Header class="pb-2">
          <div class="flex items-start justify-between gap-2">
            <div>
              <Card.Title class="text-base">Jam terbaik terbit</Card.Title>
              <Card.Description class="text-xs">Rata-rata tayangan per jam terbit (90 hari terakhir).</Card.Description>
            </div>
            {#if topHour}
              <Badge class="bg-brand/20 text-foreground border-transparent tabular-nums text-xs">
                Puncak {String(topHour.hour).padStart(2, '0')}:00
              </Badge>
            {/if}
          </div>
        </Card.Header>
        <Card.Content>
          {#if bestHoursData.length === 0}
            <p class="text-sm text-muted-foreground py-10 text-center">Belum ada data jam terbaik.</p>
          {:else}
            <Chart.Container config={bestHoursChartConfig} class="h-56 w-full">
              <BarChart
                data={bestHoursData}
                padding={{ left: 44, bottom: 24, top: 8, right: 8 }}
                x="label"
                series={[
                  { key: 'avg_views', label: 'Rata-rata tayangan', color: 'var(--color-avg_views)' }
                ]}
              >
                {#snippet tooltip()}
                  <Chart.Tooltip />
                {/snippet}
              </BarChart>
            </Chart.Container>
          {/if}
        </Card.Content>
      </Card.Root>
    </div>

    <!-- Heatmap & Length Insights -->
    {#if (summary.heatmap?.length ?? 0) > 0 || (summary.length_stats ?? []).some((s) => s.posts > 0)}
      <div class="grid gap-4 lg:grid-cols-3">
        {#if (summary.heatmap?.length ?? 0) > 0}
          <Card.Root class="lg:col-span-2">
            <Card.Header class="pb-2">
              <Card.Title class="text-base">Peta waktu terbaik (Hari × Jam)</Card.Title>
              <Card.Description class="text-xs">Rata-rata tayangan per hari dan jam terbit (90 hari terakhir).</Card.Description>
            </Card.Header>
            <Card.Content class="overflow-x-auto">
              <div class="min-w-[520px] space-y-1">
                <div class="grid grid-cols-[36px_repeat(24,minmax(0,1fr))] gap-1 text-[10px] text-muted-foreground font-mono text-center pb-1">
                  <span></span>
                  {#each Array(24) as _, h}
                    <span>{h % 3 === 0 ? String(h).padStart(2, '0') : ''}</span>
                  {/each}
                </div>
                {#each dayShortNames as dName, dIdx}
                  <div class="grid grid-cols-[36px_repeat(24,minmax(0,1fr))] gap-1 items-center">
                    <span class="text-[11px] font-medium text-muted-foreground">{dName}</span>
                    {#each Array(24) as _, h}
                      {@const cell = heatmapGrid.map.get(`${dIdx}-${h}`)}
                      {@const intensity = cell ? Math.max(0.18, cell.avg_views / heatmapGrid.maxAvg) : 0}
                      <div
                        class="h-4 rounded-[3px] border border-border/40 transition-colors {cell ? 'bg-amber-400 dark:bg-amber-400' : 'bg-muted/30'}"
                        style={cell ? `opacity: ${intensity}` : ''}
                        title={cell ? `${dName} ${String(h).padStart(2, '0')}:00 · ${cell.posts} utas · rata-rata ${formatNumber(cell.avg_views)} views` : `${dName} ${String(h).padStart(2, '0')}:00`}
                      ></div>
                    {/each}
                  </div>
                {/each}
              </div>
            </Card.Content>
          </Card.Root>
        {/if}

        {#if (summary.length_stats ?? []).some((s) => s.posts > 0)}
          {@const maxLenViews = Math.max(...(summary.length_stats ?? []).map((l) => l.avg_views), 1)}
          <Card.Root>
            <Card.Header class="pb-2">
              <Card.Title class="text-base">Panjang utas vs Tayangan</Card.Title>
              <Card.Description class="text-xs">Rata-rata tayangan berdasarkan jumlah item per utas.</Card.Description>
            </Card.Header>
            <Card.Content class="space-y-3 pt-2">
              {#each summary.length_stats ?? [] as ls (ls.bucket)}
                {@const pct = ls.posts > 0 ? Math.max(6, Math.round((ls.avg_views / maxLenViews) * 100)) : 0}
                <div class="space-y-1">
                  <div class="flex items-center justify-between text-xs">
                    <span class="font-medium">{ls.label}</span>
                    <span class="text-muted-foreground tabular-nums">{ls.posts} utas · {formatNumber(ls.avg_views)} avg</span>
                  </div>
                  <div class="h-2 rounded-full bg-muted overflow-hidden">
                    <div class="h-full rounded-full bg-brand" style="width: {pct}%"></div>
                  </div>
                </div>
              {/each}
            </Card.Content>
          </Card.Root>
        {/if}
      </div>
    {/if}

    <!-- Campaigns Breakdown -->
    {#if (summary.campaigns?.length ?? 0) > 0}
      {@const maxCampViews = Math.max(...(summary.campaigns ?? []).map((c) => c.views), 1)}
      <Card.Root>
        <Card.Header class="pb-3">
          <div class="flex items-center justify-between gap-2">
            <div>
              <Card.Title class="text-base flex items-center gap-1.5">
                <FolderKanban class="size-4 text-muted-foreground" />
                Performa per Campaign
              </Card.Title>
              <Card.Description class="text-xs">Klik campaign untuk melihat detail & laporan share agency.</Card.Description>
            </div>
          </div>
        </Card.Header>
        <Card.Content>
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {#each summary.campaigns ?? [] as c (c.id)}
              {@const widthPct = Math.max(8, Math.round((c.views / maxCampViews) * 100))}
              <button
                type="button"
                onclick={() => router.navigate(`/campaigns/${c.id}`)}
                class="text-left rounded-xl border border-border p-3.5 space-y-2 transition-colors hover:border-foreground/30"
              >
                <div class="flex items-center justify-between gap-2">
                  <div class="min-w-0">
                    <span class="font-semibold text-sm truncate block">{c.name}</span>
                    {#if c.client_name}
                      <span class="text-[11px] text-muted-foreground truncate block">{c.client_name}</span>
                    {/if}
                  </div>
                  <span class="text-[11px] text-muted-foreground shrink-0 tabular-nums">{c.posts} utas</span>
                </div>
                <div class="h-1.5 w-full rounded-full bg-muted overflow-hidden">
                  <div class="h-full rounded-full bg-brand transition-all" style="width: {widthPct}%"></div>
                </div>
                <div class="flex items-baseline justify-between text-xs tabular-nums">
                  <span class="font-semibold">{formatNumber(c.views)} <span class="font-normal text-muted-foreground">tayangan</span></span>
                  <span class="font-medium text-emerald-600 dark:text-emerald-400">{c.engagement_rate.toFixed(1)}% ER</span>
                </div>
              </button>
            {/each}
          </div>
        </Card.Content>
      </Card.Root>
    {/if}

    <!-- Topics Breakdown -->
    {#if (summary.topics?.length ?? 0) > 0}
      <Card.Root>
        <Card.Header class="pb-3">
          <div class="flex items-center justify-between gap-2">
            <div>
              <Card.Title class="text-base">Performa per topik</Card.Title>
              <Card.Description class="text-xs">Klik topik untuk memfilter tabel utas di bawah.</Card.Description>
            </div>
            {#if searchInput}
              <Button variant="ghost" size="sm" class="h-7 text-xs" onclick={() => { searchInput = ''; page = 1; fetchPostsOnly(); }}>
                Reset filter
              </Button>
            {/if}
          </div>
        </Card.Header>
        <Card.Content>
          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {#each summary.topics ?? [] as t (t.topic)}
              {@const widthPct = Math.max(8, Math.round((t.views / maxTopicViews) * 100))}
              {@const active = searchInput.toLowerCase() === t.topic.toLowerCase()}
              <button
                type="button"
                onclick={() => filterByTopic(t.topic)}
                class="text-left rounded-xl border p-3.5 space-y-2 transition-colors {active
                  ? 'border-brand bg-brand/5 ring-1 ring-brand/40'
                  : 'border-border hover:border-foreground/30'}"
              >
                <div class="flex items-center justify-between gap-2">
                  <span class="font-semibold text-sm truncate">{t.topic}</span>
                  <span class="text-[11px] text-muted-foreground shrink-0 tabular-nums">{t.posts} utas</span>
                </div>
                <div class="h-1.5 w-full rounded-full bg-muted overflow-hidden">
                  <div class="h-full rounded-full bg-brand transition-all" style="width: {widthPct}%"></div>
                </div>
                <div class="flex items-baseline justify-between text-xs tabular-nums">
                  <span class="font-semibold">{formatNumber(t.views)} <span class="font-normal text-muted-foreground">tayangan</span></span>
                  <span class="font-medium text-emerald-600 dark:text-emerald-400">{t.engagement_rate.toFixed(1)}% ER</span>
                </div>
              </button>
            {/each}
          </div>
        </Card.Content>
      </Card.Root>
    {/if}

    <!-- Posts Table / Mobile Cards -->
    <Card.Root>
      <Card.Header class="pb-3">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <Card.Title class="text-base">Performa per utas</Card.Title>
            <Card.Description class="text-xs">Urutkan berdasarkan jangkauan atau tingkat interaksi.</Card.Description>
          </div>
          <div class="flex flex-wrap items-center gap-2">
            <div class="relative flex-1 sm:w-52">
              <Search class="size-3.5 text-muted-foreground absolute left-2.5 top-1/2 -translate-y-1/2 pointer-events-none" aria-hidden="true" />
              <Input
                type="search"
                placeholder="Cari judul/topik..."
                bind:value={searchInput}
                oninput={onSearchInput}
                class="h-8 pl-8 pr-7 text-xs"
                aria-label="Cari performa utas"
              />
              {#if searchInput}
                <button
                  type="button"
                  onclick={() => { searchInput = ''; page = 1; fetchPostsOnly(); }}
                  class="absolute right-1.5 top-1/2 -translate-y-1/2 size-5 rounded flex items-center justify-center text-muted-foreground hover:text-foreground"
                  aria-label="Hapus pencarian"
                >
                  <X class="size-3" aria-hidden="true" />
                </button>
              {/if}
            </div>
            <select
              id="analytics-sort"
              bind:value={sort}
              onchange={() => { page = 1; fetchPostsOnly(); }}
              class="h-8 rounded-md border border-input bg-background px-2.5 text-xs"
              aria-label="Urutkan performa utas"
            >
              <option value="views">Tayangan terbanyak</option>
              <option value="engagement">Engagement Rate</option>
              <option value="likes">Suka terbanyak</option>
              <option value="replies">Balasan terbanyak</option>
              <option value="reposts">Repost terbanyak</option>
              <option value="published_at">Terbaru terbit</option>
            </select>
          </div>
        </div>
      </Card.Header>
      <Card.Content>
        {#if postRows.length === 0}
          <p class="text-sm text-muted-foreground py-8 text-center">
            {searchInput.trim() ? 'Tidak ada utas yang cocok.' : 'Belum ada utas terbit pada rentang ini.'}
          </p>
        {:else}
          <!-- Desktop Table -->
          <div class="hidden md:block overflow-x-auto">
            <table class="w-full text-sm">
              <thead>
                <tr class="border-b border-border text-left text-xs text-muted-foreground">
                  <th class="pb-2.5 pr-4 font-medium">Utas</th>
                  <th class="pb-2.5 px-2 font-medium text-right w-32">Tayangan</th>
                  <th class="pb-2.5 px-2 font-medium text-right">ER</th>
                  <th class="pb-2.5 px-2 font-medium text-right">Suka</th>
                  <th class="pb-2.5 px-2 font-medium text-right">Balasan</th>
                  <th class="pb-2.5 px-2 font-medium text-right">Repost</th>
                  <th class="pb-2.5 pl-2 font-medium text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-border">
                {#each postRows as row, idx (row.post.id)}
                  {@const rank = (meta.page - 1) * meta.per_page + idx + 1}
                  {@const thumb = postThumb(row.post)}
                  {@const barPct = Math.max(4, Math.round((row.metrics.views / maxRowViews) * 100))}
                  <tr class="hover:bg-muted/40 transition-colors">
                    <td class="py-3 pr-4 min-w-56">
                      <div class="flex items-center gap-3">
                        <span class="text-[11px] font-mono tabular-nums w-6 shrink-0 {rank <= 3 ? 'font-bold text-foreground' : 'text-muted-foreground'}">
                          #{rank}
                        </span>
                        {#if thumb}
                          <img src={thumb} alt="" width="36" height="36" loading="lazy" class="size-9 rounded-md object-cover border border-border shrink-0 bg-muted" />
                        {/if}
                        <div class="min-w-0">
                          <a
                            href={`/posts/${row.post.id}`}
                            onclick={(e) => {
                              e.preventDefault();
                              router.navigate(`/posts/${row.post.id}`);
                            }}
                            class="font-medium hover:underline line-clamp-1"
                          >
                            {row.post.title || row.post.items[0]?.text || 'Tanpa judul'}
                          </a>
                          <div class="flex items-center gap-1.5 text-xs text-muted-foreground mt-0.5">
                            <span>{formatDateTime(row.post.published_at, tz)}</span>
                            <span>·</span>
                            <span>{row.post.items.length} post</span>
                            {#if row.post.topic_tag}
                              <button
                                type="button"
                                onclick={() => filterByTopic(row.post.topic_tag ?? '')}
                                class="rounded bg-muted px-1.5 py-0.5 text-[10px] font-medium text-foreground/80 hover:bg-brand/25"
                              >
                                {row.post.topic_tag}
                              </button>
                            {/if}
                          </div>
                        </div>
                      </div>
                    </td>
                    <td class="py-3 px-2 text-right tabular-nums">
                      <div class="flex flex-col items-end gap-1">
                        <span class="font-medium">{formatNumber(row.metrics.views)}</span>
                        <div class="h-1 w-20 rounded-full bg-muted overflow-hidden">
                          <div class="h-full rounded-full bg-brand" style="width: {barPct}%"></div>
                        </div>
                      </div>
                    </td>
                    <td class="py-3 px-2 text-right tabular-nums">
                      <span class="inline-block rounded-full bg-emerald-500/10 px-2 py-0.5 text-xs font-medium text-emerald-700 dark:text-emerald-300">
                        {(row.engagement_rate ?? 0).toFixed(1)}%
                      </span>
                    </td>
                    <td class="py-3 px-2 text-right tabular-nums">{formatNumber(row.metrics.likes)}</td>
                    <td class="py-3 px-2 text-right tabular-nums">{formatNumber(row.metrics.replies)}</td>
                    <td class="py-3 px-2 text-right tabular-nums">{formatNumber(row.metrics.reposts)}</td>
                    <td class="py-3 pl-2 text-right">
                      <div class="inline-flex items-center gap-1">
                        <Button
                          variant="ghost"
                          size="icon"
                          class="size-8"
                          disabled={remixingId === row.post.id}
                          onclick={() => openRemixDialog(row.post)}
                          title="Remix utas ini dengan AI"
                          aria-label="Remix dengan AI"
                        >
                          {#if remixingId === row.post.id}
                            <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
                          {:else}
                            <Sparkles class="size-3.5" aria-hidden="true" />
                          {/if}
                        </Button>
                        {#if row.post.permalink}
                          <a
                            href={row.post.permalink}
                            target="_blank"
                            rel="noopener noreferrer"
                            class="inline-flex size-8 items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-muted"
                            aria-label="Buka di Threads"
                          >
                            <ExternalLink class="size-3.5" aria-hidden="true" />
                          </a>
                        {/if}
                      </div>
                    </td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>

          <!-- Mobile Card List -->
          <div class="md:hidden space-y-2.5">
            {#each postRows as row, idx (row.post.id)}
              {@const rank = (meta.page - 1) * meta.per_page + idx + 1}
              <div class="rounded-xl border border-border p-3.5 space-y-2.5">
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0">
                    <div class="flex items-center gap-2">
                      <span class="text-xs font-mono font-semibold text-muted-foreground">#{rank}</span>
                      {#if row.post.topic_tag}
                        <Badge variant="outline" class="text-[10px] py-0">{row.post.topic_tag}</Badge>
                      {/if}
                    </div>
                    <a
                      href={`/posts/${row.post.id}`}
                      onclick={(e) => {
                        e.preventDefault();
                        router.navigate(`/posts/${row.post.id}`);
                      }}
                      class="mt-1 block font-medium text-sm line-clamp-2 hover:underline"
                    >
                      {row.post.title || row.post.items[0]?.text || 'Tanpa judul'}
                    </a>
                    <p class="text-[11px] text-muted-foreground mt-0.5">{formatDateTime(row.post.published_at, tz)}</p>
                  </div>
                  <div class="flex items-center gap-1 shrink-0">
                    <Button
                      variant="ghost"
                      size="icon"
                      class="size-8"
                      disabled={remixingId === row.post.id}
                      onclick={() => openRemixDialog(row.post)}
                      aria-label="Remix dengan AI"
                    >
                      {#if remixingId === row.post.id}
                        <Loader2 class="size-3.5 animate-spin" />
                      {:else}
                        <Sparkles class="size-3.5" />
                      {/if}
                    </Button>
                    {#if row.post.permalink}
                      <a
                        href={row.post.permalink}
                        target="_blank"
                        rel="noopener noreferrer"
                        class="inline-flex size-8 items-center justify-center rounded-md text-muted-foreground hover:bg-muted"
                        aria-label="Buka di Threads"
                      >
                        <ExternalLink class="size-3.5" />
                      </a>
                    {/if}
                  </div>
                </div>
                <div class="grid grid-cols-4 gap-2 pt-2 border-t border-border/60 text-xs tabular-nums">
                  <div>
                    <p class="text-[10px] text-muted-foreground">Tayangan</p>
                    <p class="font-semibold">{formatNumber(row.metrics.views)}</p>
                  </div>
                  <div>
                    <p class="text-[10px] text-muted-foreground">ER</p>
                    <p class="font-semibold text-emerald-600 dark:text-emerald-400">{(row.engagement_rate ?? 0).toFixed(1)}%</p>
                  </div>
                  <div>
                    <p class="text-[10px] text-muted-foreground">Suka</p>
                    <p class="font-semibold">{formatNumber(row.metrics.likes)}</p>
                  </div>
                  <div>
                    <p class="text-[10px] text-muted-foreground">Balasan</p>
                    <p class="font-semibold">{formatNumber(row.metrics.replies)}</p>
                  </div>
                </div>
              </div>
            {/each}
          </div>

          <Pagination
            {meta}
            itemLabel="utas"
            onPageChange={(p) => { page = p; fetchPostsOnly(); }}
            onPerPageChange={(pp) => { perPage = pp; page = 1; fetchPostsOnly(); }}
          />
        {/if}
      </Card.Content>
    </Card.Root>
  {/if}
</div>

<Dialog.Root
  open={remixDialogPost !== null}
  onOpenChange={(v) => {
    if (!v) remixDialogPost = null;
  }}
>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Remix utas dengan AI</Dialog.Title>
      <Dialog.Description>
        Tulis ulang utas ini menjadi draf baru dengan sudut pandang segar tanpa mengarang fakta baru.
      </Dialog.Description>
    </Dialog.Header>
    <form onsubmit={submitRemix} class="space-y-4">
      <div class="space-y-2">
        <Label>Pilih sudut pandang cepat</Label>
        <div class="flex flex-wrap gap-1.5">
          {#each remixAnglePresets as preset}
            <button
              type="button"
              onclick={() => (remixAngle = preset)}
              class="rounded-full border px-2.5 py-1 text-xs transition-colors {remixAngle === preset
                ? 'border-primary bg-primary text-primary-foreground'
                : 'border-border hover:bg-muted'}"
            >
              {preset}
            </button>
          {/each}
        </div>
      </div>
      <div class="space-y-1.5">
        <Label for="remix-angle">Instruksi / angle (opsional)</Label>
        <Input
          id="remix-angle"
          placeholder="Kosongkan untuk sudut pandang segar default..."
          bind:value={remixAngle}
        />
      </div>
      <div class="space-y-1.5">
        <Label for="remix-count">Jumlah item (2–10)</Label>
        <Input id="remix-count" type="number" min={2} max={10} bind:value={remixCount} class="w-28" />
      </div>
      <Dialog.Footer>
        <Button type="button" variant="outline" onclick={() => (remixDialogPost = null)}>Batal</Button>
        <Button type="submit" disabled={remixingId !== null} class="gap-1.5">
          {#if remixingId !== null}
            <Loader2 class="size-4 animate-spin" />
          {:else}
            <Sparkles class="size-4" />
          {/if}
          Buat draf remix
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
