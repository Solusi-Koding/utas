<script lang="ts">
  import { onMount } from 'svelte';
  import {
    ArrowUpRight,
    Building2,
    CalendarClock,
    CheckCircle2,
    ChevronDown,
    ChevronUp,
    Clock,
    Download,
    ExternalLink,
    Eye,
    FileEdit,
    FileText,
    Flame,
    Heart,
    Lock,
    MessageCircle,
    Moon,
    Printer,
    Repeat2,
    Send,
    Sun,
    TrendingUp,
    Users,
    ZoomIn
  } from '@lucide/svelte';
  import { BarChart } from 'layerchart';
  import { mode, toggleMode } from 'mode-watcher';
  import { api, ApiError } from '$lib/api';
  import {
    formatDateShort,
    formatDateTime,
    formatNumber,
    initials,
    statusBadgeClass,
    statusLabel
  } from '$lib/format';
  import type { Post, PublicCampaignResponse } from '$lib/types';
  import * as Chart from '$lib/components/ui/chart';
  import * as Dialog from '$lib/components/ui/dialog';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';

  let { token }: { token: string } = $props();

  let loading = $state(true);
  let error = $state<string | null>(null);
  let data = $state<PublicCampaignResponse | null>(null);

  let pin = $state('');
  let activePin = $state('');
  let pinError = $state<string | null>(null);
  let unlocking = $state(false);

  let statusFilter = $state<string>('all');
  let sortMode = $state<'default' | 'views' | 'engagement'>('default');
  let chartMode = $state<'views' | 'interactions'>('views');
  let hoveredSegment = $state<string | null>(null);
  let expandedIds = $state<Record<number, boolean>>({});
  let selectedSubUtas = $state<Record<number, number | null>>({});
  let allExpanded = $state(false);
  let lightboxUrl = $state<string | null>(null);

  function selectSubUtas(postId: number, itemId: number | null) {
    const cur = selectedSubUtas[postId] ?? null;
    selectedSubUtas = { ...selectedSubUtas, [postId]: cur === itemId ? null : itemId };
  }

  const tz = $derived(data?.account?.timezone ?? 'Asia/Jakarta');

  const topPost = $derived.by(() => {
    const list = data?.posts ?? [];
    let best: Post | null = null;
    let bestViews = 0;
    for (const p of list) {
      if (p.status === 'published' && (p.metrics?.views ?? 0) > bestViews) {
        bestViews = p.metrics?.views ?? 0;
        best = p;
      }
    }
    return best;
  });

  function postEngagementRate(p: Post): number {
    const views = p.metrics?.views ?? 0;
    if (views <= 0 || !p.metrics) return 0;
    const inter = p.metrics.likes + p.metrics.replies + p.metrics.reposts + p.metrics.quotes + p.metrics.shares;
    return (inter / views) * 100;
  }

  function postInteractions(p: Post): number {
    if (!p.metrics) return 0;
    return p.metrics.likes + p.metrics.replies + p.metrics.reposts + p.metrics.quotes + p.metrics.shares;
  }

  function postTitle(p: Post): string {
    if (p.title.trim()) return p.title;
    const first = p.items[0]?.text?.trim() ?? '';
    if (!first) return '(Utas tanpa teks)';
    return first.length > 84 ? first.slice(0, 84) + '...' : first;
  }

  const filteredPosts = $derived.by(() => {
    let list = (data?.posts ?? []).slice();
    if (statusFilter !== 'all') {
      list = list.filter((p) => p.status === statusFilter);
    }
    if (sortMode === 'views') {
      list.sort((a, b) => (b.metrics?.views ?? 0) - (a.metrics?.views ?? 0));
    } else if (sortMode === 'engagement') {
      list.sort((a, b) => postEngagementRate(b) - postEngagementRate(a));
    }
    return list;
  });

  const publishedPosts = $derived((data?.posts ?? []).filter((p) => p.status === 'published'));

  const perPostChartData = $derived.by(() => {
    return publishedPosts.map((p, idx) => ({
      label: `#${idx + 1}`,
      title: postTitle(p),
      views: p.metrics?.views ?? 0,
      likes: p.metrics?.likes ?? 0,
      replies: p.metrics?.replies ?? 0,
      reposts: (p.metrics?.reposts ?? 0) + (p.metrics?.quotes ?? 0)
    }));
  });

  const viewsChartConfig = {
    views: { label: 'Tayangan', color: 'var(--brand)' }
  } satisfies Chart.ChartConfig;

  const interactionsChartConfig = {
    likes: { label: 'Likes', color: '#ea580c' },
    replies: { label: 'Replies', color: '#0d9488' },
    reposts: { label: 'Repost & Quote', color: '#4f46e5' }
  } satisfies Chart.ChartConfig;

  const totalInteractions = $derived.by(() => {
    const s = data?.campaign?.summary;
    if (!s) return 0;
    return s.likes + s.replies + s.reposts + s.quotes + s.shares;
  });

  const viralShares = $derived.by(() => {
    const s = data?.campaign?.summary;
    if (!s) return 0;
    return s.reposts + s.quotes + s.shares;
  });

  const donutSegments = $derived.by(() => {
    const s = data?.campaign?.summary;
    if (!s) return [];
    const items = [
      { key: 'likes', label: 'Likes', value: s.likes, color: '#ea580c' },
      { key: 'replies', label: 'Replies', value: s.replies, color: '#0d9488' },
      { key: 'reposts', label: 'Reposts', value: s.reposts, color: '#4f46e5' },
      { key: 'quotes', label: 'Quotes', value: s.quotes, color: '#d97706' },
      { key: 'shares', label: 'Shares', value: s.shares, color: '#71717a' }
    ];
    const total = items.reduce((acc, it) => acc + it.value, 0);
    const radius = 52;
    const circ = 2 * Math.PI * radius;
    let offset = 0;
    return items.map((it) => {
      const pct = total > 0 ? (it.value / total) * 100 : 0;
      const dash = total > 0 ? (it.value / total) * circ : 0;
      const seg = { ...it, pct, dash, gap: circ - dash, offset: -offset };
      offset += dash;
      return seg;
    });
  });

  const exportCsvUrl = $derived.by(() => {
    const base = `/api/public/campaigns/${encodeURIComponent(token)}/export`;
    return activePin ? `${base}?pin=${encodeURIComponent(activePin)}` : base;
  });

  const exportPdfUrl = $derived.by(() => {
    const base = `/api/public/campaigns/${encodeURIComponent(token)}/pdf`;
    return activePin ? `${base}?pin=${encodeURIComponent(activePin)}` : base;
  });

  async function fetchReport(pinCode = '') {
    loading = true;
    error = null;
    pinError = null;
    try {
      const headers: Record<string, string> = {};
      if (pinCode) headers['X-Campaign-Pin'] = pinCode;
      const res = await api.getWithHeaders<PublicCampaignResponse>(
        `/api/public/campaigns/${encodeURIComponent(token)}`,
        headers
      );
      data = res;
      if (!res.locked) {
        activePin = pinCode;
        if (pinCode && typeof sessionStorage !== 'undefined') {
          sessionStorage.setItem(`utas_share_pin_${token}`, pinCode);
        }
        const initExp: Record<number, boolean> = {};
        for (const p of res.posts ?? []) {
          initExp[p.id] = false;
        }
        expandedIds = initExp;
        allExpanded = false;
      }
    } catch (err) {
      if (err instanceof ApiError && err.status === 403) {
        pinError = err.message || 'PIN akses salah.';
        data = {
          locked: true,
          campaign: (err.data?.campaign as PublicCampaignResponse['campaign']) ?? {
            name: 'Laporan Campaign',
            client_name: ''
          }
        };
      } else {
        error = err instanceof ApiError ? err.message : 'Gagal memuat laporan campaign.';
      }
    } finally {
      loading = false;
      unlocking = false;
    }
  }

  onMount(() => {
    const saved = typeof sessionStorage !== 'undefined' ? sessionStorage.getItem(`utas_share_pin_${token}`) ?? '' : '';
    fetchReport(saved);
  });

  async function handleUnlock(e: SubmitEvent) {
    e.preventDefault();
    if (!pin.trim()) {
      pinError = 'Masukkan PIN akses.';
      return;
    }
    unlocking = true;
    await fetchReport(pin.trim());
  }

  function toggleExpand(id: number) {
    expandedIds = { ...expandedIds, [id]: !expandedIds[id] };
  }

  function toggleExpandAll() {
    const next = !allExpanded;
    allExpanded = next;
    const map: Record<number, boolean> = {};
    for (const p of data?.posts ?? []) {
      map[p.id] = next;
    }
    expandedIds = map;
  }

  function jumpTo(id: string) {
    const el = document.getElementById(id);
    if (el) el.scrollIntoView({ behavior: 'smooth', block: 'start' });
  }
</script>

<svelte:head>
  <title>{data?.campaign?.name ? `${data.campaign.name} — Campaign Dossier` : 'Campaign Report — Utas'}</title>
</svelte:head>

<div class="min-h-dvh bg-background text-foreground selection:bg-brand/40">
  {#if loading}
    <div class="mx-auto max-w-6xl px-4 py-12 space-y-8">
      <div class="space-y-4">
        <Skeleton class="h-5 w-36" />
        <Skeleton class="h-12 w-2/3" />
        <Skeleton class="h-5 w-1/2" />
      </div>
      <div class="grid grid-cols-2 md:grid-cols-4 gap-6 pt-4">
        {#each [1, 2, 3, 4] as _}
          <Skeleton class="h-24 w-full rounded-xl" />
        {/each}
      </div>
      <Skeleton class="h-80 w-full rounded-2xl" />
    </div>
  {:else if error}
    <div class="mx-auto max-w-md px-4 py-28 text-center space-y-5">
      <div class="mx-auto flex size-14 items-center justify-center rounded-2xl bg-muted">
        <FileText class="size-6 text-muted-foreground" />
      </div>
      <div class="space-y-2">
        <h1 class="text-xl font-semibold tracking-tight">Laporan Tidak Tersedia</h1>
        <p class="text-sm text-muted-foreground leading-relaxed">{error}</p>
      </div>
    </div>
  {:else if data?.locked}
    <div class="mx-auto max-w-sm px-4 py-24">
      <div class="rounded-2xl border border-border bg-card p-7 space-y-6">
        <div class="text-center space-y-2.5">
          <div class="mx-auto flex size-12 items-center justify-center rounded-2xl bg-zinc-950 text-brand dark:bg-brand dark:text-zinc-950">
            <Lock class="size-5" />
          </div>
          <h1 class="text-xl font-bold tracking-tight">{data.campaign.name}</h1>
          {#if data.campaign.client_name}
            <p class="text-xs font-medium text-muted-foreground">{data.campaign.client_name}</p>
          {/if}
          <p class="text-xs text-muted-foreground leading-relaxed">
            Laporan ini dilindungi PIN. Masukkan PIN dari creator untuk membuka detail performa.
          </p>
        </div>

        <form onsubmit={handleUnlock} class="space-y-3">
          <Input
            type="password"
            bind:value={pin}
            placeholder="••••"
            autocomplete="off"
            autofocus
            class="h-11 text-center tracking-[0.35em] font-mono text-base"
          />
          {#if pinError}
            <p class="text-xs text-destructive text-center">{pinError}</p>
          {/if}
          <Button type="submit" class="w-full h-10 font-medium" disabled={unlocking}>
            {unlocking ? 'Memeriksa...' : 'Buka Laporan'}
          </Button>
        </form>
      </div>
    </div>
  {:else if data}
    {@const summary = data.campaign.summary}
    {@const account = data.account}
    {@const posts = data.posts ?? []}
    {@const totalViews = summary?.views ?? 0}
    {@const publishedPct = summary && summary.total_posts > 0 ? Math.round((summary.published_count / summary.total_posts) * 100) : 0}
    {@const ringCirc = 2 * Math.PI * 22}
    {@const ringOffset = ringCirc - (publishedPct / 100) * ringCirc}

    <!-- Minimalist Floating Glass Masthead -->
    <header class="sticky top-0 z-30 border-b border-border/60 bg-background/85 backdrop-blur-md print:hidden">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 h-14 flex items-center justify-between gap-4">
        <div class="flex items-center gap-2.5 min-w-0">
          <span class="inline-flex size-7 items-center justify-center rounded-lg bg-zinc-950 text-brand dark:bg-brand dark:text-zinc-950 font-bold text-xs tracking-tight shrink-0">
            U
          </span>
          <span class="text-sm font-semibold truncate">{data.campaign.name}</span>
        </div>

        <nav class="hidden md:flex items-center gap-1 rounded-full border border-border/70 bg-muted/40 p-1 text-xs">
          <button type="button" onclick={() => jumpTo('section-summary')} class="rounded-full px-3 py-1 text-muted-foreground hover:text-foreground hover:bg-background transition-colors">
            Ringkasan
          </button>
          {#if publishedPosts.length > 0}
            <button type="button" onclick={() => jumpTo('section-analytics')} class="rounded-full px-3 py-1 text-muted-foreground hover:text-foreground hover:bg-background transition-colors">
              Grafik
            </button>
          {/if}
          <button type="button" onclick={() => jumpTo('section-posts')} class="rounded-full px-3 py-1 text-muted-foreground hover:text-foreground hover:bg-background transition-colors">
            Bukti Utas ({posts.length})
          </button>
        </nav>

        <div class="flex items-center gap-1.5 shrink-0">
          <Button
            variant="ghost"
            size="icon"
            class="size-8 rounded-full"
            onclick={toggleMode}
            title={mode.current === 'dark' ? 'Mode Terang' : 'Mode Gelap'}
            aria-label="Ubah tema"
          >
            {#if mode.current === 'dark'}
              <Sun class="size-4" />
            {:else}
              <Moon class="size-4" />
            {/if}
          </Button>
          <Button variant="outline" size="sm" class="h-8 text-xs" href={exportCsvUrl} target="_blank">
            <Download class="size-3.5" />
            <span class="hidden sm:inline">CSV</span>
          </Button>
          <Button size="sm" class="h-8 text-xs bg-zinc-950 text-white hover:bg-zinc-800 dark:bg-brand dark:text-zinc-950 dark:hover:bg-brand/90" href={exportPdfUrl} target="_blank">
            <Download class="size-3.5" />
            <span>Download PDF</span>
          </Button>
          <Button variant="ghost" size="icon" class="size-8 hidden sm:inline-flex" onclick={() => window.print()} title="Cetak halaman">
            <Printer class="size-3.5" />
          </Button>
        </div>
      </div>
    </header>

    <!-- Full-bleed Editorial Cover Hero -->
    <section id="section-summary" class="relative overflow-hidden border-b border-border/70 bg-gradient-to-b from-brand/[0.08] via-background to-background">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 py-10 sm:py-14">
        <div class="grid gap-8 lg:grid-cols-12 lg:items-center">
          <!-- Left: Editorial Typography -->
          <div class="lg:col-span-8 space-y-4">
            <div class="flex flex-wrap items-center gap-2.5 text-xs text-muted-foreground">
              {#if data.campaign.client_name}
                <span class="inline-flex items-center gap-1.5 font-semibold text-foreground">
                  <Building2 class="size-3.5 text-muted-foreground" />
                  {data.campaign.client_name}
                </span>
                <span>·</span>
              {/if}
              <span>Campaign Performance Dossier</span>
              {#if account?.insights_refreshed_at}
                <span>·</span>
                <span>Sync {formatDateTime(account.insights_refreshed_at, tz)}</span>
              {/if}
            </div>

            <h1 class="text-3xl sm:text-5xl font-bold tracking-tight leading-[1.08] text-foreground">
              {data.campaign.name}
            </h1>

            {#if data.campaign.description}
              <p class="text-sm sm:text-base text-muted-foreground whitespace-pre-line max-w-2xl leading-relaxed">
                {data.campaign.description}
              </p>
            {/if}
          </div>

          <!-- Right: Dark Ink Creator & Deliverable Scorecard -->
          <div class="lg:col-span-4">
            <div class="rounded-2xl bg-zinc-950 text-zinc-50 p-5 sm:p-6 space-y-5 border border-zinc-800">
              {#if account?.username}
                <div class="flex items-center gap-3.5">
                  {#if account.profile_picture_url}
                    <img
                      src={account.profile_picture_url}
                      alt={account.username}
                      width="48"
                      height="48"
                      class="size-12 rounded-full object-cover border border-zinc-700 shrink-0"
                    />
                  {:else}
                    <div class="size-12 rounded-full bg-brand text-zinc-950 flex items-center justify-center font-bold text-sm shrink-0">
                      {account.username.slice(0, 2).toUpperCase()}
                    </div>
                  {/if}
                  <div class="min-w-0 flex-1">
                    <p class="text-sm font-semibold truncate">@{account.username}</p>
                    <p class="text-xs text-zinc-400 flex items-center gap-1.5 mt-0.5">
                      <Users class="size-3.5" />
                      {formatNumber(account.followers_count)} pengikut
                    </p>
                  </div>
                </div>
              {/if}

              {#if summary}
                <div class="flex items-center justify-between gap-4 border-t border-zinc-800 pt-4">
                  <div class="space-y-1">
                    <p class="text-[11px] uppercase tracking-wider text-zinc-400 font-medium">Deliverables</p>
                    <p class="text-xl font-bold tabular-nums">
                      {summary.published_count} <span class="text-sm font-normal text-zinc-400">/ {summary.total_posts} utas</span>
                    </p>
                    <p class="text-[11px] text-zinc-400">
                      {summary.published_count} terbit{#if data.campaign.share_include_drafts} · {summary.scheduled_count} jadwal · {summary.draft_count} draf{/if}
                    </p>
                  </div>

                  <!-- Circular Progress Ring -->
                  <div class="relative flex items-center justify-center shrink-0">
                    <svg viewBox="0 0 56 56" class="size-14 -rotate-90" aria-hidden="true">
                      <circle cx="28" cy="28" r="22" fill="none" stroke="rgba(255,255,255,0.12)" stroke-width="5" />
                      <circle
                        cx="28"
                        cy="28"
                        r="22"
                        fill="none"
                        stroke="#FFCC00"
                        stroke-width="5"
                        stroke-linecap="round"
                        stroke-dasharray={ringCirc}
                        stroke-dashoffset={ringOffset}
                      />
                    </svg>
                    <span class="absolute text-[11px] font-bold tabular-nums text-white">{publishedPct}%</span>
                  </div>
                </div>
              {/if}
            </div>
          </div>
        </div>

        <!-- Monumental Editorial KPI Strip (No Boxy Borders, Pure Hierarchy) -->
        {#if summary}
          <div class="mt-10 pt-8 border-t border-border/70 grid grid-cols-2 lg:grid-cols-4 gap-y-6 divide-y sm:divide-y-0 lg:divide-x divide-border/70">
            <div class="pr-4 pt-2 sm:pt-0">
              <div class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                <Eye class="size-3.5" />
                <span>Total Tayangan</span>
              </div>
              <p class="mt-2 text-3xl sm:text-4xl font-bold tracking-tight tabular-nums">
                {formatNumber(summary.views)}
              </p>
              <p class="mt-1 text-xs text-muted-foreground tabular-nums">
                Rata-rata <strong class="text-foreground">{formatNumber(summary.avg_views)}</strong> / utas terbit
              </p>
            </div>

            <div class="lg:px-6 pt-2 sm:pt-0">
              <div class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                <TrendingUp class="size-3.5" />
                <span>Engagement Rate</span>
              </div>
              <p class="mt-2 text-3xl sm:text-4xl font-bold tracking-tight tabular-nums">
                {summary.engagement_rate.toFixed(2)}%
              </p>
              <p class="mt-1 text-xs text-muted-foreground tabular-nums">
                <strong class="text-foreground">{formatNumber(totalInteractions)}</strong> total interaksi audiens
              </p>
            </div>

            <div class="lg:px-6 pt-4 lg:pt-0">
              <div class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                <Heart class="size-3.5 text-orange-600 dark:text-orange-400" />
                <span>Likes & Replies</span>
              </div>
              <p class="mt-2 text-3xl sm:text-4xl font-bold tracking-tight tabular-nums">
                {formatNumber(summary.likes + summary.replies)}
              </p>
              <p class="mt-1 text-xs text-muted-foreground tabular-nums">
                {formatNumber(summary.likes)} likes · {formatNumber(summary.replies)} replies
              </p>
            </div>

            <div class="lg:pl-6 pt-4 lg:pt-0">
              <div class="flex items-center gap-1.5 text-xs font-medium text-muted-foreground">
                <Repeat2 class="size-3.5 text-indigo-600 dark:text-indigo-400" />
                <span>Amplifikasi</span>
              </div>
              <p class="mt-2 text-3xl sm:text-4xl font-bold tracking-tight tabular-nums">
                {formatNumber(viralShares)}
              </p>
              <p class="mt-1 text-xs text-muted-foreground tabular-nums">
                {formatNumber(summary.reposts)} repost · {formatNumber(summary.quotes)} quote · {formatNumber(summary.shares)} share
              </p>
            </div>
          </div>
        {/if}

        {#if summary && ((data.campaign.target_views ?? 0) > 0 || (data.campaign.target_posts ?? 0) > 0)}
          <div class="mt-6 grid gap-4 sm:grid-cols-2 rounded-xl border border-border/80 bg-card/70 p-4">
            {#if (data.campaign.target_views ?? 0) > 0}
              {@const tv = data.campaign.target_views ?? 1}
              {@const pct = Math.min(100, Math.round((summary.views / tv) * 100))}
              <div class="space-y-1.5">
                <div class="flex items-center justify-between text-xs">
                  <span class="font-medium">Pencapaian Target Views</span>
                  <span class="tabular-nums text-muted-foreground">{formatNumber(summary.views)} / {formatNumber(tv)} ({pct}%)</span>
                </div>
                <div class="h-2 rounded-full bg-muted overflow-hidden">
                  <div class="h-full rounded-full bg-brand" style="width: {pct}%"></div>
                </div>
              </div>
            {/if}
            {#if (data.campaign.target_posts ?? 0) > 0}
              {@const tp = data.campaign.target_posts ?? 1}
              {@const pct = Math.min(100, Math.round((summary.published_count / tp) * 100))}
              <div class="space-y-1.5">
                <div class="flex items-center justify-between text-xs">
                  <span class="font-medium">Pencapaian Deliverable Utas</span>
                  <span class="tabular-nums text-muted-foreground">{summary.published_count} / {tp} utas ({pct}%)</span>
                </div>
                <div class="h-2 rounded-full bg-muted overflow-hidden">
                  <div class="h-full rounded-full bg-emerald-500" style="width: {pct}%"></div>
                </div>
              </div>
            {/if}
          </div>
        {/if}
      </div>
    </section>

    <main class="mx-auto max-w-6xl px-4 py-10 sm:px-6 space-y-12 print:py-4 print:px-0">
      <!-- Visual Analytics Stage -->
      {#if publishedPosts.length > 0 && summary}
        <section id="section-analytics" class="grid gap-6 lg:grid-cols-12">
          <!-- Left: Question-driven BarChart + Top Performer Spotlight -->
          <div class="lg:col-span-7 rounded-2xl border border-border bg-card p-6 flex flex-col justify-between gap-5">
            <div class="flex flex-col gap-3 sm:flex-row sm:items-start sm:justify-between">
              <div>
                <h2 class="text-base font-semibold tracking-tight">
                  {chartMode === 'views'
                    ? 'Utas mana yang menjangkau audiens terbanyak?'
                    : 'Utas mana yang memicu interaksi tertinggi?'}
                </h2>
                <p class="text-xs text-muted-foreground mt-0.5">
                  Perbandingan performa di {publishedPosts.length} utas yang sudah tayang.
                </p>
              </div>
              <div class="inline-flex rounded-lg border border-border bg-muted/50 p-0.5 text-xs shrink-0 print:hidden">
                <button
                  type="button"
                  onclick={() => (chartMode = 'views')}
                  class="rounded-md px-2.5 py-1 transition-colors {chartMode === 'views'
                    ? 'bg-background text-foreground font-medium shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'}"
                >
                  Tayangan
                </button>
                <button
                  type="button"
                  onclick={() => (chartMode = 'interactions')}
                  class="rounded-md px-2.5 py-1 transition-colors {chartMode === 'interactions'
                    ? 'bg-background text-foreground font-medium shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'}"
                >
                  Interaksi
                </button>
              </div>
            </div>

            {#if chartMode === 'views'}
              <Chart.Container config={viewsChartConfig} class="h-64 w-full">
                <BarChart
                  data={perPostChartData}
                  padding={{ left: 44, bottom: 24, top: 8, right: 12 }}
                  x="label"
                  series={[{ key: 'views', label: 'Tayangan', color: 'var(--color-views)' }]}
                >
                  {#snippet tooltip()}
                    <Chart.Tooltip />
                  {/snippet}
                </BarChart>
              </Chart.Container>
            {:else}
              <Chart.Container config={interactionsChartConfig} class="h-64 w-full">
                <BarChart
                  data={perPostChartData}
                  padding={{ left: 36, bottom: 24, top: 8, right: 12 }}
                  x="label"
                  series={[
                    { key: 'likes', label: 'Likes', color: 'var(--color-likes)' },
                    { key: 'replies', label: 'Replies', color: 'var(--color-replies)' },
                    { key: 'reposts', label: 'Repost & Quote', color: 'var(--color-reposts)' }
                  ]}
                >
                  {#snippet tooltip()}
                    <Chart.Tooltip />
                  {/snippet}
                </BarChart>
              </Chart.Container>
            {/if}

            {#if topPost}
              <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-xl bg-muted/40 px-4 py-3 border border-border/60">
                <div class="flex items-center gap-2.5 min-w-0">
                  <span class="flex size-7 items-center justify-center rounded-lg bg-brand text-brand-foreground shrink-0">
                    <Flame class="size-4" />
                  </span>
                  <div class="min-w-0">
                    <p class="text-[11px] uppercase tracking-wider text-muted-foreground font-semibold">Top Performer</p>
                    <p class="text-xs font-medium truncate">{postTitle(topPost)}</p>
                  </div>
                </div>
                <div class="flex items-center gap-3 text-xs tabular-nums shrink-0">
                  <span><strong>{formatNumber(topPost.metrics?.views ?? 0)}</strong> views</span>
                  <span class="text-muted-foreground">·</span>
                  <span><strong>{postEngagementRate(topPost).toFixed(2)}%</strong> ER</span>
                </div>
              </div>
            {/if}
          </div>

          <!-- Right: Interactive Donut Composition -->
          <div class="lg:col-span-5 rounded-2xl border border-border bg-card p-6 flex flex-col justify-between gap-5">
            <div>
              <h2 class="text-base font-semibold tracking-tight">Bagaimana audiens merespons?</h2>
              <p class="text-xs text-muted-foreground mt-0.5">
                Proporsi {formatNumber(totalInteractions)} interaksi yang dihasilkan campaign ini.
              </p>
            </div>

            <div class="flex items-center justify-center py-2">
              <div class="relative flex items-center justify-center">
                <svg viewBox="0 0 140 140" class="size-44 -rotate-90" aria-label="Komposisi interaksi">
                  <circle cx="70" cy="70" r="52" fill="none" stroke="currentColor" stroke-width="18" class="text-muted/50" />
                  {#if totalInteractions > 0}
                    {#each donutSegments as seg (seg.key)}
                      {#if seg.value > 0}
                        <circle
                          cx="70"
                          cy="70"
                          r="52"
                          fill="none"
                          stroke={seg.color}
                          stroke-width={hoveredSegment === seg.key ? '21' : '18'}
                          stroke-dasharray="{seg.dash} {seg.gap}"
                          stroke-dashoffset={seg.offset}
                          class="transition-all duration-200 cursor-pointer"
                          style="opacity: {hoveredSegment && hoveredSegment !== seg.key ? 0.35 : 1}"
                          onmouseenter={() => (hoveredSegment = seg.key)}
                          onmouseleave={() => (hoveredSegment = null)}
                          role="presentation"
                        />
                      {/if}
                    {/each}
                  {/if}
                </svg>
                <div class="absolute inset-0 flex flex-col items-center justify-center text-center pointer-events-none">
                  {#if hoveredSegment}
                    {@const active = donutSegments.find((s) => s.key === hoveredSegment)}
                    {#if active}
                      <span class="text-2xl font-bold tabular-nums">{active.pct.toFixed(0)}%</span>
                      <span class="text-[11px] font-medium text-muted-foreground">{active.label}</span>
                    {/if}
                  {:else}
                    <span class="text-2xl font-bold tabular-nums">{formatNumber(totalInteractions)}</span>
                    <span class="text-[10px] uppercase tracking-wider text-muted-foreground">Interaksi</span>
                  {/if}
                </div>
              </div>
            </div>

            <div class="space-y-2">
              {#each donutSegments as seg (seg.key)}
                <div
                  class="flex items-center justify-between rounded-lg px-2.5 py-1.5 text-xs transition-colors {hoveredSegment === seg.key ? 'bg-muted/70' : ''}"
                  onmouseenter={() => (hoveredSegment = seg.key)}
                  onmouseleave={() => (hoveredSegment = null)}
                  role="presentation"
                >
                  <div class="flex items-center gap-2.5">
                    <span class="size-2.5 rounded-full shrink-0" style="background-color: {seg.color}"></span>
                    <span class="font-medium">{seg.label}</span>
                  </div>
                  <div class="flex items-center gap-3 tabular-nums">
                    <span class="font-semibold">{formatNumber(seg.value)}</span>
                    <span class="w-10 text-right text-muted-foreground">{seg.pct.toFixed(1)}%</span>
                  </div>
                </div>
              {/each}
            </div>
          </div>
        </section>
      {/if}

      <!-- Campaign Production Timeline (when drafts/scheduled included) -->
      {#if data.campaign.share_include_drafts && posts.length > 0}
        <section class="space-y-4">
          <div class="flex items-baseline justify-between">
            <div>
              <h2 class="text-base font-semibold tracking-tight">Timeline Produksi & Penayangan</h2>
              <p class="text-xs text-muted-foreground">Alur konten yang sudah terbit, terjadwal, dan dalam tahap draf.</p>
            </div>
          </div>

          <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {#each posts as p, idx (p.id)}
              <div class="flex items-start gap-3 rounded-xl border border-border bg-card p-4">
                <div class="mt-0.5 shrink-0">
                  {#if p.status === 'published'}
                    <CheckCircle2 class="size-4 text-emerald-600 dark:text-emerald-400" />
                  {:else if p.status === 'scheduled'}
                    <CalendarClock class="size-4 text-amber-600 dark:text-amber-400" />
                  {:else}
                    <FileEdit class="size-4 text-muted-foreground" />
                  {/if}
                </div>
                <div class="min-w-0 flex-1 space-y-1">
                  <div class="flex items-center justify-between gap-2">
                    <span class="text-[11px] font-mono text-muted-foreground">Utas #{idx + 1}</span>
                    <Badge class="{statusBadgeClass(p.status)} text-[10px] px-1.5 py-0">{statusLabel(p.status)}</Badge>
                  </div>
                  <p class="text-xs font-semibold truncate">{postTitle(p)}</p>
                  <p class="text-[11px] text-muted-foreground flex items-center gap-1">
                    <Clock class="size-3 shrink-0" />
                    {#if p.published_at}
                      Tayang {formatDateShort(p.published_at, tz)}
                    {:else if p.scheduled_at}
                      Jadwal {formatDateTime(p.scheduled_at, tz)}
                    {:else}
                      Menunggu jadwal
                    {/if}
                  </p>
                </div>
              </div>
            {/each}
          </div>
        </section>
      {/if}

      <!-- Split-View Editorial Proof & Performance per Utas -->
      <section id="section-posts" class="space-y-5">
        <div class="flex flex-col gap-3 sm:flex-row sm:items-end sm:justify-between border-b border-border pb-4">
          <div>
            <h2 class="text-xl font-bold tracking-tight">Bukti Tayang & Detail Utas</h2>
            <p class="text-xs text-muted-foreground mt-0.5">
              Pratinjau utas asli beserta rincian performa masing-masing postingan. Klik gambar untuk memperbesar.
            </p>
          </div>

          <div class="flex flex-wrap items-center gap-2 print:hidden">
            {#if data.campaign.share_include_drafts}
              <div class="inline-flex rounded-lg border border-border bg-muted/40 p-0.5 text-xs">
                {#each [
                  { k: 'all', label: 'Semua' },
                  { k: 'published', label: 'Terbit' },
                  { k: 'scheduled', label: 'Terjadwal' },
                  { k: 'draft', label: 'Draf' }
                ] as tab}
                  <button
                    type="button"
                    onclick={() => (statusFilter = tab.k)}
                    class="rounded-md px-2.5 py-1 transition-colors {statusFilter === tab.k
                      ? 'bg-background text-foreground font-medium shadow-xs'
                      : 'text-muted-foreground hover:text-foreground'}"
                  >
                    {tab.label}
                  </button>
                {/each}
              </div>
            {/if}

            <select
              class="h-8 rounded-lg border border-input bg-background px-2.5 text-xs text-foreground"
              bind:value={sortMode}
              aria-label="Urutkan utas"
            >
              <option value="default">Urutan Campaign</option>
              <option value="views">Views Tertinggi</option>
              <option value="engagement">Engagement Tertinggi</option>
            </select>

            {#if posts.length > 0}
              <Button variant="outline" size="sm" class="h-8 text-xs" onclick={toggleExpandAll}>
                {allExpanded ? 'Ringkas Semua' : 'Buka Semua Utas'}
              </Button>
            {/if}
          </div>
        </div>

        {#if filteredPosts.length === 0}
          <div class="rounded-2xl border border-dashed border-border p-12 text-center text-sm text-muted-foreground">
            Tidak ada utas pada filter ini.
          </div>
        {:else}
          <div class="space-y-6">
            {#each filteredPosts as post, idx (post.id)}
              {@const isExpanded = expandedIds[post.id] ?? true}
              {@const er = postEngagementRate(post)}
              {@const inter = postInteractions(post)}
              {@const viewShare = totalViews > 0 && post.metrics ? Math.round((post.metrics.views / totalViews) * 100) : 0}
              {@const isTop = topPost?.id === post.id}
              {@const activeSubId = selectedSubUtas[post.id] ?? null}
              {@const activeSubIdx = activeSubId ? post.items.findIndex((it) => it.id === activeSubId) : -1}
              {@const activeSub = activeSubIdx >= 0 ? post.items[activeSubIdx] : null}
              {@const scoreMetrics = activeSub ? activeSub.metrics : post.metrics}
              {@const scoreInter = scoreMetrics ? scoreMetrics.likes + scoreMetrics.replies + scoreMetrics.reposts + scoreMetrics.quotes + scoreMetrics.shares : 0}
              {@const scoreEr = scoreMetrics && scoreMetrics.views > 0 ? (scoreInter / scoreMetrics.views) * 100 : 0}
              {@const firstItemViews = post.items[0]?.metrics?.views ?? 0}
              {@const subRetention = activeSub && firstItemViews > 0 && scoreMetrics ? Math.min(100, Math.round((scoreMetrics.views / firstItemViews) * 100)) : null}
              {@const activeLink = activeSub?.permalink || post.permalink}

              <article class="break-inside-avoid rounded-2xl border bg-card overflow-hidden {isTop ? 'border-brand/80' : 'border-border'}">
                <div class="grid lg:grid-cols-12">
                  <!-- Left 7 cols: Authentic Threads Feed Preview -->
                  <div class="lg:col-span-7 p-5 sm:p-6 space-y-4">
                    <div class="flex items-start justify-between gap-3">
                      <div class="space-y-1 min-w-0">
                        <div class="flex flex-wrap items-center gap-2">
                          <span class="font-mono text-xs font-semibold text-muted-foreground">#{idx + 1}</span>
                          <Badge class={statusBadgeClass(post.status)}>{statusLabel(post.status)}</Badge>
                          {#if isTop}
                            <Badge variant="default" class="gap-1 bg-brand text-brand-foreground">
                              <Flame class="size-3" />
                              Top Performer
                            </Badge>
                          {/if}
                          <span class="text-xs text-muted-foreground">
                            {#if post.published_at}
                              {formatDateTime(post.published_at, tz)}
                            {:else if post.scheduled_at}
                              Jadwal {formatDateTime(post.scheduled_at, tz)}
                            {:else}
                              Draf ({post.items.length} slide)
                            {/if}
                          </span>
                        </div>
                        <h3 class="text-base sm:text-lg font-bold tracking-tight leading-snug">
                          {postTitle(post)}
                        </h3>
                      </div>

                      <Button
                        variant="ghost"
                        size="icon"
                        class="size-8 shrink-0 print:hidden"
                        onclick={() => toggleExpand(post.id)}
                        aria-label="Toggle isi utas"
                      >
                        {#if isExpanded}
                          <ChevronUp class="size-4" />
                        {:else}
                          <ChevronDown class="size-4" />
                        {/if}
                      </Button>
                    </div>

                    {#if !isExpanded && post.items.length > 0}
                      {@const hookItem = post.items[0]}
                      <div class="pt-1 space-y-3 print:hidden">
                        <div class="flex gap-3">
                          <div class="flex flex-col items-center shrink-0">
                            {#if account?.profile_picture_url}
                              <img src={account.profile_picture_url} alt={account.username ?? ''} class="size-8 rounded-full object-cover border border-border" />
                            {:else}
                              <div class="size-8 rounded-full bg-gradient-to-br from-amber-300 to-orange-500 text-zinc-950 text-[11px] font-bold flex items-center justify-center">
                                {initials(account?.username || 'UT')}
                              </div>
                            {/if}
                          </div>
                          <div class="min-w-0 flex-1 space-y-1.5">
                            <div class="flex items-center gap-1.5 text-xs">
                              <span class="font-semibold text-foreground truncate">
                                {account?.username ? `@${account.username}` : 'Creator'}
                              </span>
                              {#if post.topic_tag}
                                <span class="text-muted-foreground">›</span>
                                <span class="text-muted-foreground truncate">{post.topic_tag}</span>
                              {/if}
                            </div>
                            {#if hookItem.text}
                              <p class="text-sm whitespace-pre-wrap leading-snug text-foreground/90 {post.items.length > 1 ? 'line-clamp-3' : ''}">
                                {hookItem.text}
                              </p>
                            {/if}
                            {#if hookItem.media && hookItem.media.length > 0}
                              <div class="flex gap-2 pt-1">
                                {#each hookItem.media.slice(0, 2) as m (m.id)}
                                  <button
                                    type="button"
                                    onclick={() => (lightboxUrl = m.url)}
                                    class="group relative overflow-hidden rounded-lg border border-border bg-muted/30"
                                  >
                                    <img src={m.url} alt="" class="h-24 w-auto object-cover" />
                                  </button>
                                {/each}
                              </div>
                            {/if}
                          </div>
                        </div>

                        {#if post.items.length > 1}
                          {@const maxSubViews = Math.max(...post.items.map((it) => it.metrics?.views ?? 0), 1)}
                          <div class="rounded-xl border border-border/70 bg-muted/20 divide-y divide-border/60 overflow-hidden">
                            {#each post.items as sub, sIdx (sub.id)}
                              {@const isSubSel = activeSubId === sub.id}
                              {@const subViews = sub.metrics?.views ?? 0}
                              {@const barPct = sub.metrics ? Math.max(4, Math.round((subViews / maxSubViews) * 100)) : 0}
                              <div class="transition-colors {isSubSel ? 'bg-brand/10' : ''}">
                                <button
                                  type="button"
                                  onclick={() => selectSubUtas(post.id, sub.id)}
                                  class="w-full flex items-center gap-2.5 px-3 py-2 text-left text-xs transition-colors {isSubSel
                                    ? 'text-foreground font-medium'
                                    : 'hover:bg-muted/50 text-muted-foreground hover:text-foreground'}"
                                >
                                  <span class="font-mono text-[11px] font-semibold w-5 shrink-0 {isSubSel ? 'text-foreground' : ''}">
                                    #{sIdx + 1}
                                  </span>
                                  <span class="min-w-0 flex-1 truncate {isSubSel ? 'text-foreground' : ''}">
                                    {sub.text?.trim() || (sub.media?.length ? `${sub.media.length} media` : '(Sub-utas)')}
                                  </span>
                                  {#if sub.metrics}
                                    <div class="hidden sm:flex items-center gap-2 w-28 shrink-0">
                                      <div class="h-1.5 flex-1 rounded-full bg-muted overflow-hidden">
                                        <div class="h-full rounded-full bg-brand" style="width: {barPct}%"></div>
                                      </div>
                                      <span class="font-mono text-[11px] tabular-nums w-10 text-right font-medium text-foreground">
                                        {formatNumber(subViews)}
                                      </span>
                                    </div>
                                    <span class="sm:hidden font-mono text-[11px] tabular-nums font-medium text-foreground shrink-0">
                                      {formatNumber(subViews)}
                                    </span>
                                  {/if}
                                </button>

                                {#if isSubSel}
                                  <div class="px-3 pb-3 pt-1 pl-10 space-y-2.5 border-t border-brand/25">
                                    {#if sub.text?.trim()}
                                      <p class="text-sm whitespace-pre-wrap leading-relaxed text-foreground/95">{sub.text}</p>
                                    {/if}
                                    {#if sub.media && sub.media.length > 0}
                                      <div class="flex flex-wrap gap-2">
                                        {#each sub.media as m (m.id)}
                                          <button
                                            type="button"
                                            onclick={() => (lightboxUrl = m.url)}
                                            class="group relative overflow-hidden rounded-lg border border-border bg-muted/30"
                                          >
                                            <img src={m.url} alt="Media slide {sIdx + 1}" class="max-h-48 w-auto object-contain" />
                                            <span class="absolute bottom-1.5 right-1.5 rounded bg-black/70 p-1 text-white opacity-0 transition-opacity group-hover:opacity-100">
                                              <ZoomIn class="size-3" />
                                            </span>
                                          </button>
                                        {/each}
                                      </div>
                                    {/if}
                                    <div class="flex flex-wrap items-center gap-3 text-[11px] text-muted-foreground tabular-nums">
                                      {#if sub.metrics}
                                        <span class="inline-flex items-center gap-1"><Heart class="size-3" />{formatNumber(sub.metrics.likes)}</span>
                                        <span class="inline-flex items-center gap-1"><MessageCircle class="size-3" />{formatNumber(sub.metrics.replies)}</span>
                                        <span class="inline-flex items-center gap-1"><Repeat2 class="size-3" />{formatNumber(sub.metrics.reposts + sub.metrics.quotes)}</span>
                                        <span class="inline-flex items-center gap-1"><Send class="size-3" />{formatNumber(sub.metrics.shares)}</span>
                                      {/if}
                                      {#if sub.permalink}
                                        <a
                                          href={sub.permalink}
                                          target="_blank"
                                          rel="noopener noreferrer"
                                          class="ml-auto inline-flex items-center gap-1 text-foreground hover:underline"
                                        >
                                          Buka di Threads <ExternalLink class="size-3" />
                                        </a>
                                      {/if}
                                    </div>
                                  </div>
                                {/if}
                              </div>
                            {/each}
                          </div>

                          <button
                            type="button"
                            onclick={() => toggleExpand(post.id)}
                            class="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
                          >
                            <ChevronDown class="size-3.5" />
                            Baca lengkap {post.items.length} sub-utas
                          </button>
                        {/if}
                      </div>
                    {/if}

                    {#if isExpanded}
                      <div class="pt-2 space-y-0 print:block">
                        {#each post.items as item, sIdx (item.id)}
                          {@const isSubSelected = activeSubId === item.id}
                          {@const subReach = firstItemViews > 0 && item.metrics ? Math.min(100, Math.round((item.metrics.views / firstItemViews) * 100)) : null}
                          <div
                            role="button"
                            tabindex="0"
                            onclick={() => selectSubUtas(post.id, item.id)}
                            onkeydown={(e: KeyboardEvent) => {
                              if (e.key === 'Enter' || e.key === ' ') {
                                e.preventDefault();
                                selectSubUtas(post.id, item.id);
                              }
                            }}
                            class="relative flex gap-3 rounded-xl px-2.5 py-2.5 -mx-2.5 transition-colors cursor-pointer {isSubSelected
                              ? 'bg-brand/10 ring-1 ring-brand/60'
                              : 'hover:bg-muted/40'}"
                          >
                            <div class="flex flex-col items-center shrink-0">
                              {#if account?.profile_picture_url}
                                <img src={account.profile_picture_url} alt={account.username ?? ''} class="size-8 rounded-full object-cover border border-border" />
                              {:else}
                                <div class="size-8 rounded-full bg-gradient-to-br from-amber-300 to-orange-500 text-zinc-950 text-[11px] font-bold flex items-center justify-center">
                                  {initials(account?.username || 'UT')}
                                </div>
                              {/if}
                              {#if sIdx < post.items.length - 1}
                                <div class="w-0.5 flex-1 bg-border mt-1.5 rounded-full"></div>
                              {/if}
                            </div>

                            <div class="min-w-0 flex-1 space-y-2 pb-1">
                              <div class="flex items-center gap-1.5 text-xs">
                                <span class="font-semibold text-foreground truncate">
                                  {account?.username ? `@${account.username}` : 'Creator'}
                                </span>
                                {#if sIdx === 0 && post.topic_tag}
                                  <span class="text-muted-foreground">›</span>
                                  <span class="text-muted-foreground truncate">{post.topic_tag}</span>
                                {/if}
                                <span class="ml-auto flex items-center gap-1.5 text-[11px] text-muted-foreground shrink-0">
                                  <span class="font-mono">#{sIdx + 1}/{post.items.length}</span>
                                  {#if isSubSelected}
                                    <Badge variant="default" class="bg-brand text-brand-foreground text-[10px] px-1.5 py-0">Detail</Badge>
                                  {/if}
                                </span>
                              </div>

                              {#if item.text}
                                <p class="text-sm whitespace-pre-wrap leading-snug text-foreground/95">{item.text}</p>
                              {/if}

                              {#if item.media && item.media.length > 0}
                                <div class="flex flex-wrap gap-2.5 pt-0.5">
                                  {#each item.media as m (m.id)}
                                    <button
                                      type="button"
                                      onclick={(e: MouseEvent) => {
                                        e.stopPropagation();
                                        lightboxUrl = m.url;
                                      }}
                                      class="group relative overflow-hidden rounded-xl border border-border bg-muted/30 focus:outline-none focus:ring-2 focus:ring-ring"
                                    >
                                      <img
                                        src={m.url}
                                        alt="Media slide {sIdx + 1}"
                                        width={m.width || undefined}
                                        height={m.height || undefined}
                                        class="max-h-56 w-auto object-contain transition-transform duration-200 group-hover:scale-[1.02]"
                                      />
                                      <span class="absolute bottom-2 right-2 rounded-md bg-black/70 p-1.5 text-white opacity-0 transition-opacity group-hover:opacity-100 print:hidden">
                                        <ZoomIn class="size-3.5" />
                                      </span>
                                    </button>
                                  {/each}
                                </div>
                              {/if}

                              <!-- Authentic Threads Action Bar per Sub-Utas -->
                              <div class="flex flex-wrap items-center gap-x-4 gap-y-1 pt-0.5 text-xs text-muted-foreground tabular-nums">
                                <span class="inline-flex items-center gap-1" title="Views">
                                  <Eye class="size-3.5" />{item.metrics ? formatNumber(item.metrics.views) : '–'}
                                </span>
                                <span class="inline-flex items-center gap-1" title="Likes">
                                  <Heart class="size-3.5" />{item.metrics ? formatNumber(item.metrics.likes) : '–'}
                                </span>
                                <span class="inline-flex items-center gap-1" title="Replies">
                                  <MessageCircle class="size-3.5" />{item.metrics ? formatNumber(item.metrics.replies) : '–'}
                                </span>
                                <span class="inline-flex items-center gap-1" title="Repost & Quote">
                                  <Repeat2 class="size-3.5" />{item.metrics ? formatNumber(item.metrics.reposts + item.metrics.quotes) : '–'}
                                </span>
                                <span class="inline-flex items-center gap-1" title="Shares">
                                  <Send class="size-3.5" />{item.metrics ? formatNumber(item.metrics.shares) : '–'}
                                </span>
                                {#if item.permalink}
                                  <a
                                    href={item.permalink}
                                    target="_blank"
                                    rel="noopener noreferrer"
                                    onclick={(e: MouseEvent) => e.stopPropagation()}
                                    class="ml-auto inline-flex items-center gap-1 text-[11px] hover:text-foreground hover:underline print:hidden"
                                  >
                                    Slide <ExternalLink class="size-3" />
                                  </a>
                                {/if}
                              </div>

                              {#if post.items.length > 1 && sIdx > 0 && subReach !== null}
                                <div class="flex items-center gap-2">
                                  <div class="h-1 flex-1 rounded-full bg-muted overflow-hidden">
                                    <div class="h-full rounded-full bg-brand/80" style="width: {subReach}%"></div>
                                  </div>
                                  <span class="text-[10px] tabular-nums text-muted-foreground w-8 text-right">{subReach}%</span>
                                </div>
                              {/if}
                            </div>
                          </div>
                        {/each}
                        {#if post.items.length > 1}
                          <div class="pt-2 print:hidden">
                            <button
                              type="button"
                              onclick={() => toggleExpand(post.id)}
                              class="inline-flex items-center gap-1.5 text-xs font-medium text-muted-foreground hover:text-foreground"
                            >
                              <ChevronUp class="size-3.5" />
                              Ringkas sub-utas
                            </button>
                          </div>
                        {/if}
                      </div>
                    {/if}
                  </div>

                  <!-- Right 5 cols: Interactive Utas / Sub-Utas Performance Scorecard -->
                  <div class="lg:col-span-5 border-t lg:border-t-0 lg:border-l border-border bg-muted/25 p-5 sm:p-6 flex flex-col justify-between gap-5">
                    <div class="space-y-4">
                      {#if post.items.length > 1}
                        <div class="flex flex-wrap items-center gap-1 rounded-lg border border-border bg-background/70 p-1 text-[11px] print:hidden">
                          <button
                            type="button"
                            onclick={() => selectSubUtas(post.id, null)}
                            class="rounded-md px-2 py-1 font-medium transition-colors {activeSub === null
                              ? 'bg-zinc-950 text-white dark:bg-brand dark:text-zinc-950'
                              : 'text-muted-foreground hover:text-foreground'}"
                          >
                            Ringkasan
                          </button>
                          {#each post.items as it, sIdx (it.id)}
                            <button
                              type="button"
                              onclick={() => selectSubUtas(post.id, it.id)}
                              class="rounded-md px-2 py-1 font-mono transition-colors {activeSub?.id === it.id
                                ? 'bg-zinc-950 text-white dark:bg-brand dark:text-zinc-950 font-semibold'
                                : 'text-muted-foreground hover:text-foreground'}"
                            >
                              #{sIdx + 1}
                            </button>
                          {/each}
                        </div>
                      {/if}

                      {#if scoreMetrics}
                        <div class="flex items-end justify-between gap-2">
                          <div>
                            <p class="text-[11px] uppercase tracking-wider text-muted-foreground font-semibold">
                              {activeSub ? `Tayangan Sub-Utas #${activeSubIdx + 1}` : 'Tayangan Utas'}
                            </p>
                            <p class="mt-1 text-3xl font-bold tracking-tight tabular-nums">
                              {formatNumber(scoreMetrics.views)}
                            </p>
                          </div>
                          <div class="text-right">
                            <p class="text-[11px] uppercase tracking-wider text-muted-foreground font-semibold">ER</p>
                            <p class="mt-1 text-xl font-bold tabular-nums">{scoreEr.toFixed(2)}%</p>
                          </div>
                        </div>

                        {#if activeSub && activeSubIdx > 0 && subRetention !== null}
                          <div class="space-y-1.5">
                            <div class="flex items-center justify-between text-[11px]">
                              <span class="text-muted-foreground">Retensi pembaca dari sub-utas #1</span>
                              <span class="font-semibold tabular-nums">{subRetention}%</span>
                            </div>
                            <div class="h-2 w-full rounded-full bg-muted overflow-hidden">
                              <div class="h-full rounded-full bg-brand" style="width: {subRetention}%"></div>
                            </div>
                          </div>
                        {:else if !activeSub && totalViews > 0}
                          <div class="space-y-1.5">
                            <div class="flex items-center justify-between text-[11px]">
                              <span class="text-muted-foreground">Kontribusi ke total campaign</span>
                              <span class="font-semibold tabular-nums">{viewShare}%</span>
                            </div>
                            <div class="h-2 w-full rounded-full bg-muted overflow-hidden">
                              <div class="h-full rounded-full bg-brand" style="width: {viewShare}%"></div>
                            </div>
                          </div>
                        {/if}

                        <div class="grid grid-cols-2 gap-2.5 pt-1">
                          <div class="rounded-lg bg-background/80 border border-border/70 px-3 py-2">
                            <p class="text-[11px] text-muted-foreground flex items-center gap-1">
                              <Heart class="size-3 text-orange-600 dark:text-orange-400" /> Likes
                            </p>
                            <p class="mt-0.5 text-base font-semibold tabular-nums">{formatNumber(scoreMetrics.likes)}</p>
                          </div>
                          <div class="rounded-lg bg-background/80 border border-border/70 px-3 py-2">
                            <p class="text-[11px] text-muted-foreground flex items-center gap-1">
                              <MessageCircle class="size-3 text-teal-600 dark:text-teal-400" /> Replies
                            </p>
                            <p class="mt-0.5 text-base font-semibold tabular-nums">{formatNumber(scoreMetrics.replies)}</p>
                          </div>
                          <div class="rounded-lg bg-background/80 border border-border/70 px-3 py-2">
                            <p class="text-[11px] text-muted-foreground flex items-center gap-1">
                              <Repeat2 class="size-3 text-indigo-600 dark:text-indigo-400" /> Repost & Quote
                            </p>
                            <p class="mt-0.5 text-base font-semibold tabular-nums">
                              {formatNumber(scoreMetrics.reposts + scoreMetrics.quotes)}
                            </p>
                          </div>
                          <div class="rounded-lg bg-background/80 border border-border/70 px-3 py-2">
                            <p class="text-[11px] text-muted-foreground flex items-center gap-1">
                              <Send class="size-3" /> Shares
                            </p>
                            <p class="mt-0.5 text-base font-semibold tabular-nums">{formatNumber(scoreMetrics.shares)}</p>
                          </div>
                        </div>
                      {:else}
                        <div class="space-y-2 py-4">
                          <p class="text-xs font-medium text-foreground">Belum ada data metrik</p>
                          <p class="text-xs text-muted-foreground leading-relaxed">
                            Utas ini berstatus <strong>{statusLabel(post.status)}</strong>. Metrik akan terisi otomatis setelah tayang dan disinkronkan.
                          </p>
                        </div>
                      {/if}
                    </div>

                    <div class="flex items-center justify-between gap-2 border-t border-border/70 pt-3.5 print:hidden">
                      <span class="text-[11px] text-muted-foreground tabular-nums">
                        {scoreMetrics ? `${formatNumber(scoreInter)} total interaksi` : `${post.items.length} slide`}
                      </span>
                      {#if activeLink}
                        <Button variant="outline" size="sm" class="h-8 text-xs gap-1.5" href={activeLink} target="_blank">
                          {activeSub ? `Buka #${activeSubIdx + 1}` : 'Buka di Threads'}
                          <ArrowUpRight class="size-3.5" />
                        </Button>
                      {/if}
                    </div>
                  </div>
                </div>
              </article>
            {/each}
          </div>
        {/if}
      </section>

      <footer class="border-t border-border pt-6 flex flex-col sm:flex-row items-center justify-between gap-2 text-xs text-muted-foreground">
        <span>{data.campaign.name}{data.campaign.client_name ? ` · ${data.campaign.client_name}` : ''}</span>
        <span>Laporan Campaign · Utas</span>
      </footer>
    </main>
  {/if}
</div>

<!-- Lightbox Modal -->
<Dialog.Root
  open={lightboxUrl !== null}
  onOpenChange={(open) => {
    if (!open) lightboxUrl = null;
  }}
>
  <Dialog.Content class="max-w-4xl border-none bg-transparent p-0 shadow-none">
    {#if lightboxUrl}
      <img
        src={lightboxUrl}
        alt="Preview media"
        class="mx-auto max-h-[85dvh] max-w-full rounded-xl object-contain shadow-2xl"
      />
    {/if}
  </Dialog.Content>
</Dialog.Root>

<style>
  @media print {
    :global(body) {
      background: #ffffff !important;
      color: #111111 !important;
    }
  }
</style>
