<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import {
    PenLine,
    Lightbulb,
    MessagesSquare,
    CalendarClock,
    Eye,
    Heart,
    MessageCircle,
    Repeat2,
    Check,
    ArrowRight,
    Clock,
    Users,
    Flame,
    ExternalLink,
    ImagePlus,
    AlertTriangle,
    FolderKanban,
    RefreshCw,
    ArrowUpRight
  } from '@lucide/svelte';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { auth } from '$lib/auth.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { countdown, daysUntil, formatDateTime, formatNumber, formatTimeOnly, initials, timeAgo } from '$lib/format';
  import type { DashboardResponse, PeriodTotals, Post } from '$lib/types';
  import Sparkline from '$lib/components/Sparkline.svelte';
  import { Button } from '$lib/components/ui/button';
  import { Skeleton } from '$lib/components/ui/skeleton';

  type MetricKey = 'views' | 'likes' | 'replies' | 'reposts';

  let data = $state<DashboardResponse | null>(null);
  let error = $state<string | null>(null);
  let now = $state(Date.now());
  let tick: ReturnType<typeof setInterval> | undefined;

  const tz = $derived(appSettings.timezone);
  const firstName = $derived((auth.user?.name || '').split(/\s+/)[0] || 'kamu');

  const greeting = $derived.by(() => {
    const h = Number(new Intl.DateTimeFormat('en-GB', { hour: 'numeric', hour12: false, timeZone: tz }).format(now));
    if (h < 11) return 'Selamat pagi';
    if (h < 15) return 'Selamat siang';
    if (h < 18) return 'Selamat sore';
    return 'Selamat malam';
  });

  const today = $derived(
    new Intl.DateTimeFormat('id-ID', { weekday: 'long', day: 'numeric', month: 'long', timeZone: tz }).format(now)
  );

  const steps = $derived(
    data
      ? [
          { done: data.setup.threads, label: 'Hubungkan akun Threads', href: '/settings' },
          { done: data.setup.openai, label: 'Pasang OpenAI API key', href: '/settings' },
          { done: data.setup.first_post, label: 'Tulis utas pertama', href: '/posts/new' },
          { done: data.setup.published, label: 'Terbitkan utas pertama', href: '/posts' }
        ]
      : []
  );
  const doneSteps = $derived(steps.filter((s) => s.done).length);

  const kpiDefs: { key: MetricKey; label: string; icon: typeof Eye }[] = [
    { key: 'views', label: 'Tayangan', icon: Eye },
    { key: 'likes', label: 'Suka', icon: Heart },
    { key: 'replies', label: 'Balasan', icon: MessageCircle },
    { key: 'reposts', label: 'Repost', icon: Repeat2 }
  ];

  const kpis = $derived(
    data
      ? kpiDefs.map((k) => {
          const cur = data!.last_7_days[k.key as keyof PeriodTotals] ?? 0;
          const prev = data!.previous_7_days?.[k.key as keyof PeriodTotals] ?? 0;
          return { ...k, value: cur, delta: delta(cur, prev), series: (data!.daily ?? []).map((d) => d[k.key] ?? 0) };
        })
      : []
  );

  const nextPost = $derived(data?.next_scheduled?.[0] ?? null);
  const upcomingPosts = $derived(data?.next_scheduled?.slice(1) ?? []);
  const tokenDays = $derived(daysUntil(data?.account.token_expires_at));

  function delta(cur: number, prev: number): number | null {
    if (!prev) return null;
    return Math.round(((cur - prev) / prev) * 100);
  }

  function hourRange(h: number) {
    return `${String(h).padStart(2, '0')}:00-${String((h + 1) % 24).padStart(2, '0')}:00`;
  }

  function go(e: MouseEvent, path: string) {
    e.preventDefault();
    router.navigate(path);
  }

  function firstText(p: Post) {
    return p.items[0]?.text || p.title || 'Tanpa judul';
  }

  async function load() {
    try {
      data = await api.get<DashboardResponse>('/api/dashboard');
      error = null;
    } catch (e) {
      error = e instanceof ApiError ? e.message : 'Gagal memuat beranda.';
    }
  }

  async function syncInBackground() {
    try {
      const res = await api.post<{ updated: boolean }>('/api/sync/context', { context: 'dashboard' });
      if (res?.updated) {
        data = await api.get<DashboardResponse>('/api/dashboard');
      }
    } catch {
      // silent background sync
    }
  }

  onMount(() => {
    appSettings.load();
    load().then(() => {
      if (data?.setup.threads) syncInBackground();
    });
    tick = setInterval(() => (now = Date.now()), 30_000);
  });
  onDestroy(() => clearInterval(tick));
</script>

<div class="space-y-6">
  <!-- Studio Command Header -->
  <header class="rounded-2xl border border-zinc-800 bg-zinc-950 text-zinc-50 p-5 md:p-7">
    <div class="flex flex-col gap-5 md:flex-row md:items-end md:justify-between">
      <div class="space-y-1.5">
        <div class="flex flex-wrap items-center gap-2">
          <p class="text-xs font-mono text-zinc-400 uppercase tracking-wider">{today}</p>
          {#if data?.refreshed_at}
            <span class="inline-flex items-center gap-1 rounded-full bg-zinc-900 border border-zinc-800 px-2 py-0.5 text-[11px] text-zinc-400">
              <RefreshCw class="size-2.5" />
              Sync {timeAgo(data.refreshed_at)}
            </span>
          {/if}
        </div>
        <h1 class="text-2xl md:text-3xl font-semibold tracking-tight">{greeting}, {firstName}.</h1>
        {#if data}
          <p class="text-sm text-zinc-300">
            {#if nextPost}
              Utas berikutnya terbit <span class="text-brand font-medium">{countdown(nextPost.scheduled_at, now)}</span>.
            {:else if data.next_queue_slot}
              Antrean kosong. Slot terdekat {formatDateTime(data.next_queue_slot, tz)}.
            {:else}
              Belum ada jadwal. Isi antrean minggu ini dari draf atau bank ide.
            {/if}
          </p>
        {/if}
      </div>

      <div class="flex flex-wrap gap-2">
        <Button href="/posts/new" onclick={(e: MouseEvent) => go(e, '/posts/new')} class="bg-brand text-zinc-950 hover:bg-brand/90 font-semibold">
          <PenLine class="size-4" aria-hidden="true" /> Tulis utas
        </Button>
        <Button href="/ideas" onclick={(e: MouseEvent) => go(e, '/ideas')} variant="outline" class="bg-zinc-900 border-zinc-700 text-zinc-100 hover:bg-zinc-800 hover:text-white">
          <Lightbulb class="size-4" aria-hidden="true" /> Bank ide
        </Button>
        <Button href="/composer" onclick={(e: MouseEvent) => go(e, '/composer')} variant="outline" class="bg-zinc-900 border-zinc-700 text-zinc-100 hover:bg-zinc-800 hover:text-white">
          <ImagePlus class="size-4" aria-hidden="true" /> Komposer
        </Button>
      </div>
    </div>
  </header>

  {#if error}
    <div class="rounded-xl border border-destructive/40 bg-destructive/10 p-4 text-sm flex items-center justify-between gap-3">
      <span>{error}</span>
      <Button size="sm" variant="outline" onclick={load}>Coba lagi</Button>
    </div>
  {/if}

  {#if !data}
    <div class="grid gap-4 lg:grid-cols-12 [&>*]:min-w-0">
      <Skeleton class="h-56 rounded-2xl lg:col-span-7" />
      <Skeleton class="h-56 rounded-2xl lg:col-span-5" />
    </div>
    <div class="grid gap-3 grid-cols-2 lg:grid-cols-4">
      {#each [1, 2, 3, 4] as i (i)}<Skeleton class="h-28 rounded-xl" />{/each}
    </div>
  {:else}
    {#if doneSteps < steps.length}
      <section class="rounded-2xl border bg-card p-5">
        <div class="flex items-center justify-between gap-3">
          <div>
            <h2 class="font-semibold">Siapkan workspace</h2>
            <p class="text-sm text-muted-foreground">{doneSteps} dari {steps.length} langkah selesai</p>
          </div>
          <span class="text-xl font-semibold tabular-nums">{Math.round((doneSteps / steps.length) * 100)}%</span>
        </div>
        <div class="mt-3 h-1.5 rounded-full bg-muted overflow-hidden">
          <div class="h-full bg-brand transition-[width] duration-500" style="width: {(doneSteps / steps.length) * 100}%"></div>
        </div>
        <ol class="mt-4 grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
          {#each steps as step, i (step.label)}
            <li>
              <a
                href={step.href}
                onclick={(e) => go(e, step.href)}
                class="flex items-center gap-3 rounded-lg border px-3 py-2.5 text-sm transition-colors {step.done ? 'bg-muted/40 text-muted-foreground' : 'hover:border-brand hover:bg-brand/5'}"
              >
                <span class="size-6 shrink-0 rounded-full flex items-center justify-center text-xs font-semibold {step.done ? 'bg-emerald-500 text-white' : 'border'}">
                  {#if step.done}<Check class="size-3.5" aria-hidden="true" />{:else}{i + 1}{/if}
                </span>
                <span class={step.done ? 'line-through' : 'font-medium'}>{step.label}</span>
              </a>
            </li>
          {/each}
        </ol>
      </section>
    {/if}

    {#if data.counts.failed > 0}
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-rose-500/40 bg-rose-500/10 px-4 py-3 text-sm">
        <div class="flex items-center gap-2 text-rose-700 dark:text-rose-300">
          <AlertTriangle class="size-4 shrink-0" aria-hidden="true" />
          <span>Ada <strong>{data.counts.failed}</strong> utas yang gagal terbit dan bisa dilanjutkan.</span>
        </div>
        <Button size="sm" variant="outline" href="/posts?status=failed" onclick={(e: MouseEvent) => go(e, '/posts?status=failed')} class="h-8 text-xs">
          Periksa utas gagal
        </Button>
      </div>
    {/if}

    <!-- Primary Editorial Split: Queue Spotlight + Inbox/Account -->
    <div class="grid gap-4 lg:grid-cols-12 [&>*]:min-w-0">
      <!-- Left: Next Scheduled + Upcoming Queue -->
      <section class="rounded-2xl border bg-card p-5 lg:col-span-7 flex flex-col">
        <div class="flex items-center justify-between gap-2 pb-3 border-b border-border">
          <h2 class="text-sm font-semibold flex items-center gap-2">
            <CalendarClock class="size-4 text-muted-foreground" aria-hidden="true" />
            Terbit berikutnya & antrean
          </h2>
          <a href="/schedule" onclick={(e) => go(e, '/schedule')} class="text-xs font-medium text-muted-foreground hover:text-foreground underline underline-offset-4">
            Buka kalender
          </a>
        </div>

        {#if nextPost}
          <div class="mt-4 rounded-xl border bg-muted/30 p-4 flex flex-col gap-3">
            <div class="flex flex-wrap items-baseline justify-between gap-2">
              <div class="flex items-baseline gap-2.5">
                <span class="text-2xl md:text-3xl font-semibold tabular-nums">{formatTimeOnly(nextPost.scheduled_at, tz)}</span>
                <span class="text-xs font-medium px-2 py-0.5 rounded-full bg-brand/20 text-foreground">
                  {countdown(nextPost.scheduled_at, now)}
                </span>
              </div>
              <span class="text-xs text-muted-foreground">{formatDateTime(nextPost.scheduled_at, tz)} · {nextPost.items.length} post</span>
            </div>

            <a href="/posts/{nextPost.id}" onclick={(e) => go(e, `/posts/${nextPost.id}`)} class="group flex items-start justify-between gap-3">
              <p class="text-sm leading-relaxed line-clamp-2 group-hover:underline">{firstText(nextPost)}</p>
              {#if nextPost.items[0]?.media?.[0]}
                <img src={nextPost.items[0].media[0].url} alt="" width="48" height="48" class="size-12 rounded-md object-cover border shrink-0" />
              {/if}
            </a>
          </div>

          {#if upcomingPosts.length > 0}
            <ol class="mt-3 divide-y divide-border">
              {#each upcomingPosts as p (p.id)}
                <li>
                  <a href="/posts/{p.id}" onclick={(e) => go(e, `/posts/${p.id}`)} class="flex items-center gap-3 py-2.5 px-1.5 rounded-md hover:bg-muted/50 transition-colors">
                    <span class="w-12 shrink-0 text-center rounded bg-muted py-0.5 text-xs font-mono font-semibold tabular-nums">{formatTimeOnly(p.scheduled_at, tz)}</span>
                    <span class="min-w-0 flex-1 text-sm truncate">{firstText(p)}</span>
                    <span class="text-xs text-muted-foreground shrink-0">{p.items.length} post</span>
                  </a>
                </li>
              {/each}
            </ol>
          {/if}
        {:else}
          <div class="mt-4 flex-1 rounded-xl border border-dashed p-6 flex flex-col items-center justify-center text-center gap-2">
            <p class="text-sm font-medium">Antrean masih kosong</p>
            <p class="text-xs text-muted-foreground max-w-sm">Tulis utas baru lalu pilih "Antrekan" untuk mengisi slot terbit berikutnya.</p>
            <Button size="sm" variant="outline" href="/posts/new" onclick={(e: MouseEvent) => go(e, '/posts/new')} class="mt-1">
              Tulis utas pertama
            </Button>
          </div>
        {/if}

        {#if data.queue_slots.length > 0}
          <div class="mt-auto pt-4 flex flex-wrap items-center gap-1.5 border-t border-border/60">
            <span class="text-xs text-muted-foreground mr-1">Slot antrean:</span>
            {#each data.queue_slots as slot (slot)}
              <span class="text-xs font-mono px-2 py-0.5 rounded-md border bg-muted/40 tabular-nums">{slot}</span>
            {/each}
          </div>
        {/if}
      </section>

      <!-- Right: Replies Priority + Threads Account -->
      <div class="lg:col-span-5 flex flex-col gap-4">
        <section class="rounded-2xl border p-5 flex flex-col {data.replies_open > 0 ? 'bg-brand/10 border-brand/50' : 'bg-card'}">
          <div class="flex items-center justify-between gap-2">
            <h2 class="text-sm font-semibold flex items-center gap-2">
              <MessagesSquare class="size-4 text-muted-foreground" aria-hidden="true" />
              Balasan menunggu
            </h2>
            <span class="text-xs text-muted-foreground">{data.ideas_open} ide terbuka</span>
          </div>
          <div class="mt-3 flex items-baseline gap-3">
            <span class="text-4xl font-semibold tabular-nums">{data.replies_open}</span>
            <span class="text-xs text-muted-foreground">
              {data.replies_open > 0 ? 'Jawab selagi hangat, jangkauan ikut naik.' : 'Semua komentar sudah terjawab.'}
            </span>
          </div>
          <div class="mt-4 flex gap-2">
            <Button size="sm" class="flex-1" variant={data.replies_open > 0 ? 'default' : 'outline'} href="/replies" onclick={(e: MouseEvent) => go(e, '/replies')}>
              Buka balasan <ArrowRight class="size-3.5" aria-hidden="true" />
            </Button>
            <Button size="sm" variant="outline" href="/ideas" onclick={(e: MouseEvent) => go(e, '/ideas')}>
              <Lightbulb class="size-3.5" aria-hidden="true" /> Bank ide
            </Button>
          </div>
          {#if (data.latest_ideas?.length ?? 0) > 0}
            <div class="mt-4 pt-3 border-t border-border/60 space-y-2">
              <p class="text-[11px] font-medium uppercase tracking-wider text-muted-foreground">Ide siap pakai</p>
              {#each data.latest_ideas ?? [] as idea (idea.id)}
                <div class="flex items-center justify-between gap-2 rounded-lg bg-background/70 border border-border/60 px-2.5 py-2 text-xs">
                  <span class="line-clamp-1 text-foreground">{idea.text}</span>
                  <a
                    href={`/posts/new?hook=${encodeURIComponent(idea.text)}`}
                    onclick={(e) => go(e, `/posts/new?hook=${encodeURIComponent(idea.text)}`)}
                    class="shrink-0 font-medium text-foreground underline underline-offset-2"
                  >
                    Tulis
                  </a>
                </div>
              {/each}
            </div>
          {/if}
        </section>

        <section class="rounded-2xl border bg-card p-5 flex-1 flex flex-col justify-between gap-4">
          <div class="flex items-center gap-3">
            {#if data.account.profile_picture_url}
              <img src={data.account.profile_picture_url} alt="" width="44" height="44" class="size-11 rounded-full object-cover ring-2 ring-brand/60 shrink-0" />
            {:else}
              <span class="size-11 rounded-full bg-zinc-900 text-brand font-semibold flex items-center justify-center shrink-0">
                {initials(data.account.username || auth.user?.name)}
              </span>
            {/if}
            <div class="min-w-0 flex-1">
              <p class="font-semibold truncate">{data.account.connected ? `@${data.account.username}` : 'Threads belum terhubung'}</p>
              <p class="text-xs text-muted-foreground">{data.account.connected ? 'Akun Threads aktif' : 'Pasang token di Pengaturan'}</p>
            </div>
            <div class="text-right shrink-0">
              <p class="text-xl font-semibold tabular-nums flex items-center justify-end gap-1.5">
                <Users class="size-4 text-muted-foreground" aria-hidden="true" />
                {formatNumber(data.account.followers_count)}
              </p>
              <p class="text-[11px] text-muted-foreground">pengikut</p>
            </div>
          </div>

          <div class="pt-3 border-t border-border/60 flex items-center justify-between gap-2">
            {#if !data.account.connected}
              <Button size="sm" class="w-full" href="/settings" onclick={(e: MouseEvent) => go(e, '/settings')}>Hubungkan Threads</Button>
            {:else if tokenDays !== null && tokenDays <= 10}
              <p class="text-xs flex items-center gap-1.5 text-amber-700 dark:text-amber-300">
                <AlertTriangle class="size-3.5 shrink-0" aria-hidden="true" /> Token habis dalam {tokenDays} hari. Diperpanjang otomatis.
              </p>
            {:else if tokenDays !== null}
              <p class="text-xs text-muted-foreground">Token aktif {tokenDays} hari lagi</p>
              <a href="/settings" onclick={(e) => go(e, '/settings')} class="text-xs underline underline-offset-4 text-muted-foreground hover:text-foreground">Pengaturan</a>
            {/if}
          </div>
        </section>
      </div>
    </div>

    <!-- Active Campaigns Strip -->
    {#if (data.campaigns?.length ?? 0) > 0}
      <section>
        <div class="flex items-center justify-between mb-3">
          <h2 class="font-semibold flex items-center gap-1.5">
            <FolderKanban class="size-4 text-muted-foreground" aria-hidden="true" />
            Campaign Aktif
          </h2>
          <a href="/campaigns" onclick={(e) => go(e, '/campaigns')} class="text-xs font-medium text-muted-foreground hover:text-foreground underline underline-offset-4">Semua campaign</a>
        </div>
        <div class="grid gap-3 sm:grid-cols-3">
          {#each data.campaigns ?? [] as c (c.id)}
            <a
              href="/campaigns/{c.id}"
              onclick={(e) => go(e, `/campaigns/${c.id}`)}
              class="rounded-xl border bg-card p-4 flex flex-col justify-between gap-3 hover:border-foreground/25 transition-colors"
            >
              <div class="space-y-1 min-w-0">
                <div class="flex items-center justify-between gap-2">
                  <p class="font-semibold text-sm truncate">{c.name}</p>
                  <ArrowUpRight class="size-3.5 text-muted-foreground shrink-0" />
                </div>
                {#if c.client_name}
                  <p class="text-xs text-muted-foreground truncate">{c.client_name}</p>
                {/if}
              </div>
              <div class="flex items-center justify-between text-xs text-muted-foreground border-t border-border/60 pt-2.5 tabular-nums">
                <span>{c.published_count}/{c.total_posts} terbit</span>
                <span class="font-semibold text-foreground">{formatNumber(c.views)} views</span>
              </div>
            </a>
          {/each}
        </div>
      </section>
    {/if}

    <!-- 7 Days Performance Strip -->
    <section>
      <div class="flex items-center justify-between mb-3">
        <h2 class="font-semibold">7 hari terakhir</h2>
        <a href="/analytics" onclick={(e) => go(e, '/analytics')} class="text-xs font-medium text-muted-foreground hover:text-foreground underline underline-offset-4">Analitik lengkap</a>
      </div>
      <div class="grid gap-3 grid-cols-2 lg:grid-cols-4">
        {#each kpis as k (k.key)}
          {@const Icon = k.icon}
          <div class="rounded-xl border bg-card p-4 transition-colors hover:border-foreground/25">
            <div class="flex items-center justify-between text-xs text-muted-foreground">
              <span class="flex items-center gap-1.5"><Icon class="size-3.5" aria-hidden="true" /> {k.label}</span>
              {#if k.delta !== null && k.delta !== 0}
                <span class="font-medium tabular-nums {k.delta > 0 ? 'text-emerald-600 dark:text-emerald-400' : 'text-rose-600 dark:text-rose-400'}">
                  {k.delta > 0 ? '+' : ''}{k.delta}%
                </span>
              {/if}
            </div>
            <p class="text-2xl font-semibold mt-1 tabular-nums">{formatNumber(k.value)}</p>
            <Sparkline values={k.series} class="mt-2 text-amber-500" />
          </div>
        {/each}
      </div>
    </section>

    <!-- Bottom Asymmetric Split: Recently Published + Best Posting Hour -->
    <div class="grid gap-4 lg:grid-cols-12 [&>*]:min-w-0">
      <section class="rounded-2xl border bg-card p-5 lg:col-span-8">
        <div class="flex items-center justify-between mb-3">
          <h2 class="font-semibold">Baru terbit</h2>
          <a href="/posts?status=published" onclick={(e) => go(e, '/posts?status=published')} class="text-xs font-medium text-muted-foreground hover:text-foreground underline underline-offset-4">Semua utas</a>
        </div>
        {#if data.recent_published.length === 0}
          <div class="rounded-xl border border-dashed p-6 text-center text-sm text-muted-foreground">Belum ada utas yang terbit.</div>
        {:else}
          <div class="grid gap-3 sm:grid-cols-2">
            {#each data.recent_published as p (p.id)}
              <article class="rounded-xl border p-4 flex flex-col gap-3 hover:border-foreground/25 transition-colors">
                <a href="/posts/{p.id}" onclick={(e) => go(e, `/posts/${p.id}`)} class="text-sm leading-relaxed line-clamp-3 hover:underline">{firstText(p)}</a>
                <div class="mt-auto pt-2 border-t border-border/50 flex items-center gap-3 text-xs text-muted-foreground tabular-nums">
                  <span class="flex items-center gap-1"><Eye class="size-3.5" aria-hidden="true" />{formatNumber(p.metrics?.views)}</span>
                  <span class="flex items-center gap-1"><Heart class="size-3.5" aria-hidden="true" />{formatNumber(p.metrics?.likes)}</span>
                  <span class="flex items-center gap-1"><MessageCircle class="size-3.5" aria-hidden="true" />{formatNumber(p.metrics?.replies)}</span>
                  {#if p.permalink}
                    <a href={p.permalink} target="_blank" rel="noopener noreferrer" class="ml-auto hover:text-foreground" aria-label="Buka di Threads"><ExternalLink class="size-3.5" aria-hidden="true" /></a>
                  {/if}
                </div>
              </article>
            {/each}
          </div>
        {/if}
      </section>

      <section class="rounded-2xl border bg-card p-5 lg:col-span-4 flex flex-col justify-between">
        <div>
          <h2 class="font-semibold flex items-center gap-1.5">
            <Flame class="size-4 text-orange-500" aria-hidden="true" /> Jam terbaik terbit
          </h2>
          {#if data.best_hour}
            <p class="mt-4 text-3xl font-semibold font-mono tabular-nums">{hourRange(data.best_hour.hour)}</p>
            <p class="text-xs text-muted-foreground mt-1.5">
              Rata-rata <span class="font-medium text-foreground">{formatNumber(data.best_hour.avg_views)}</span> tayangan dari {data.best_hour.posts} utas
            </p>
          {:else}
            <p class="mt-4 text-sm text-muted-foreground">Muncul setelah beberapa utas terbit dan datanya tersinkron.</p>
          {/if}
        </div>
        <div class="mt-6 pt-3 border-t border-border/60 flex items-center justify-between text-xs text-muted-foreground">
          <span class="flex items-center gap-1.5"><Clock class="size-3.5" aria-hidden="true" /> Slot antrean</span>
          <a href="/settings" onclick={(e) => go(e, '/settings')} class="underline underline-offset-4 hover:text-foreground">Atur jam</a>
        </div>
      </section>
    </div>
  {/if}
</div>
