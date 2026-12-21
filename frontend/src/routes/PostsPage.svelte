<script lang="ts">
  import { onMount } from 'svelte';
  import {
    PenLine,
    Search,
    RefreshCw,
    Eye,
    Heart,
    MessageCircle,
    X,
    ArrowUpRight,
    Clock,
    Copy,
    Trash2,
    Sparkles,
    CheckSquare,
    Square,
    FolderKanban
  } from '@lucide/svelte';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import {
    formatDateTime,
    formatNumber,
    statusBadgeClass,
    statusLabel
  } from '$lib/format';
  import type { Campaign, CampaignListResponse, Media, PaginationMeta, Post, PostListCounts, PostListResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Tabs from '$lib/components/ui/tabs';
  import * as Card from '$lib/components/ui/card';
  import * as Dialog from '$lib/components/ui/dialog';
  import Pagination from '$lib/components/Pagination.svelte';
  import ConfirmDialog from '$lib/components/ConfirmDialog.svelte';

  const statusTabs: { value: string; label: string }[] = [
    { value: 'all', label: 'Semua' },
    { value: 'draft', label: 'Draf' },
    { value: 'scheduled', label: 'Terjadwal' },
    { value: 'published', label: 'Terbit' },
    { value: 'failed', label: 'Gagal' }
  ];

  let statusFilter = $state<string>('all');
  let sourceFilter = $state<string>('');
  let campaignFilter = $state<string>('');
  let campaigns = $state<Campaign[]>([]);
  let searchInput = $state('');
  let sort = $state<string>('recent');
  let page = $state(1);
  let perPage = $state(20);
  let loading = $state(true);
  let error = $state<string | null>(null);
  let posts = $state<Post[]>([]);
  let meta = $state<PaginationMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let counts = $state<PostListCounts>({ all: 0, draft: 0, scheduled: 0, published: 0, failed: 0 });
  let selectedIds = $state<number[]>([]);
  let bulkBusy = $state(false);
  let busyPostId = $state<number | null>(null);
  let pendingDeletePost = $state<Post | null>(null);
  let bulkDeleteConfirmOpen = $state(false);
  let bulkCampaignOpen = $state(false);
  let bulkCampaignId = $state<string>('');

  let debounceTimer: ReturnType<typeof setTimeout> | null = null;
  let activeController: AbortController | null = null;

  const tz = $derived(appSettings.timezone);
  const allSelected = $derived(posts.length > 0 && posts.every((p) => selectedIds.includes(p.id)));

  function syncFromQuery() {
    const qStatus = router.query.get('status');
    if (qStatus && ['draft', 'scheduled', 'published', 'failed'].includes(qStatus)) {
      statusFilter = qStatus;
    } else {
      statusFilter = 'all';
    }
    const qPage = Number(router.query.get('page') ?? '1');
    page = Number.isFinite(qPage) && qPage >= 1 ? qPage : 1;
    const qPerPage = Number(router.query.get('per_page') ?? '20');
    perPage = qPerPage === 50 ? 50 : 20;
    const qSort = router.query.get('sort') ?? 'recent';
    sort = ['recent', 'oldest', 'scheduled', 'views'].includes(qSort) ? qSort : 'recent';
    const qSource = router.query.get('source') ?? '';
    sourceFilter = ['utas', 'threads'].includes(qSource) ? qSource : '';
    campaignFilter = router.query.get('campaign_id') ?? '';
    searchInput = router.query.get('q') ?? '';
  }

  async function fetchCampaigns() {
    try {
      const res = await api.get<CampaignListResponse>('/api/campaigns');
      campaigns = res.data;
    } catch {
      // non-fatal
    }
  }

  async function fetchPosts() {
    activeController?.abort();
    const controller = new AbortController();
    activeController = controller;
    loading = true;
    error = null;
    try {
      const params = new URLSearchParams();
      if (statusFilter !== 'all') params.set('status', statusFilter);
      if (sourceFilter) params.set('source', sourceFilter);
      if (campaignFilter) params.set('campaign_id', campaignFilter);
      if (searchInput.trim()) params.set('q', searchInput.trim());
      if (sort !== 'recent') params.set('sort', sort);
      params.set('page', String(page));
      params.set('per_page', String(perPage));

      const res = await api.get<PostListResponse>(`/api/posts?${params.toString()}`, controller.signal);
      posts = res.data;
      meta = res.meta;
      if (res.counts) counts = res.counts;
      selectedIds = selectedIds.filter((id) => res.data.some((p) => p.id === id));
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') return;
      error = err instanceof ApiError ? err.message : 'Gagal memuat daftar utas.';
    } finally {
      if (activeController === controller) {
        loading = false;
      }
    }
  }

  async function syncPostsInBackground() {
    try {
      const res = await api.post<{ updated: boolean }>('/api/sync/context', { context: 'posts' });
      if (res?.updated) {
        await fetchPosts();
      }
    } catch {
      // silent background sync
    }
  }

  onMount(() => {
    syncFromQuery();
    fetchPosts().then(() => syncPostsInBackground());
    fetchCampaigns();
    return () => activeController?.abort();
  });

  function updateUrlAndFetch(
    nextStatus: string,
    nextQ: string,
    nextPage: number,
    nextPerPage = perPage,
    nextSort = sort,
    nextCampaign = campaignFilter,
    nextSource = sourceFilter
  ) {
    const params = new URLSearchParams();
    if (nextStatus !== 'all') params.set('status', nextStatus);
    if (nextSource) params.set('source', nextSource);
    if (nextCampaign) params.set('campaign_id', nextCampaign);
    if (nextQ.trim()) params.set('q', nextQ.trim());
    if (nextSort !== 'recent') params.set('sort', nextSort);
    if (nextPage > 1) params.set('page', String(nextPage));
    if (nextPerPage !== 20) params.set('per_page', String(nextPerPage));
    const qs = params.toString();
    router.navigate(qs ? `/posts?${qs}` : '/posts', { replace: true });
    fetchPosts();
  }

  function changeSourceFilter(nextSource: string) {
    sourceFilter = nextSource;
    page = 1;
    updateUrlAndFetch(statusFilter, searchInput, 1, perPage, sort, campaignFilter, nextSource);
  }

  function changeCampaignFilter(nextCampaign: string) {
    campaignFilter = nextCampaign;
    page = 1;
    updateUrlAndFetch(statusFilter, searchInput, 1, perPage, sort, nextCampaign);
  }

  function onTabChange(val: string) {
    statusFilter = val;
    page = 1;
    selectedIds = [];
    updateUrlAndFetch(val, searchInput, 1);
  }

  function onSearchInput() {
    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      page = 1;
      updateUrlAndFetch(statusFilter, searchInput, 1);
    }, 350);
  }

  function clearSearch() {
    searchInput = '';
    page = 1;
    updateUrlAndFetch(statusFilter, '', 1);
  }

  function changePage(nextPage: number) {
    if (nextPage < 1 || nextPage > meta.last_page) return;
    page = nextPage;
    updateUrlAndFetch(statusFilter, searchInput, nextPage);
  }

  function changePerPage(nextPerPage: number) {
    perPage = nextPerPage;
    page = 1;
    updateUrlAndFetch(statusFilter, searchInput, 1, nextPerPage);
  }

  function changeSort(nextSort: string) {
    sort = nextSort;
    page = 1;
    updateUrlAndFetch(statusFilter, searchInput, 1, perPage, nextSort);
  }

  function toggleSelect(id: number, e: Event) {
    e.preventDefault();
    e.stopPropagation();
    if (selectedIds.includes(id)) {
      selectedIds = selectedIds.filter((x) => x !== id);
    } else {
      selectedIds = [...selectedIds, id];
    }
  }

  function toggleAll() {
    if (allSelected) {
      selectedIds = [];
    } else {
      selectedIds = posts.map((p) => p.id);
    }
  }

  async function runBulk(action: 'queue' | 'unschedule' | 'delete') {
    if (selectedIds.length === 0) return;
    bulkBusy = true;
    try {
      const res = await api.post<{ affected: number; skipped: number; message?: string }>('/api/posts/bulk', {
        ids: selectedIds,
        action
      });
      const label = action === 'queue' ? 'diantrekan' : action === 'unschedule' ? 'dibatalkan jadwalnya' : 'dihapus';
      toast.success(res.message ?? `${res.affected} utas ${label}.`);
      selectedIds = [];
      bulkDeleteConfirmOpen = false;
      await fetchPosts();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Aksi massal gagal.');
    } finally {
      bulkBusy = false;
    }
  }

  async function runBulkRemoveFromCampaign() {
    const cid = Number(campaignFilter);
    if (!cid || selectedIds.length === 0) return;
    bulkBusy = true;
    try {
      const res = await api.post<{ affected: number }>('/api/posts/bulk', {
        ids: selectedIds,
        action: 'remove_from_campaign',
        campaign_id: cid
      });
      toast.success(`${res.affected} utas dikeluarkan dari campaign.`);
      selectedIds = [];
      await fetchPosts();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengeluarkan dari campaign.');
    } finally {
      bulkBusy = false;
    }
  }

  async function runBulkAddToCampaign() {
    const cid = Number(bulkCampaignId);
    if (!cid || selectedIds.length === 0) return;
    bulkBusy = true;
    try {
      const res = await api.post<{ affected: number; skipped: number }>('/api/posts/bulk', {
        ids: selectedIds,
        action: 'add_to_campaign',
        campaign_id: cid
      });
      toast.success(`${res.affected} utas dimasukkan ke campaign.`);
      bulkCampaignOpen = false;
      bulkCampaignId = '';
      selectedIds = [];
      await fetchPosts();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memasukkan ke campaign.');
    } finally {
      bulkBusy = false;
    }
  }

  async function quickQueue(post: Post, e: Event) {
    e.preventDefault();
    e.stopPropagation();
    busyPostId = post.id;
    try {
      await api.post(`/api/posts/${post.id}/queue`);
      toast.success('Utas masuk antrean jadwal.');
      await fetchPosts();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memasukkan ke antrean.');
    } finally {
      busyPostId = null;
    }
  }

  async function quickDuplicate(post: Post, e: Event) {
    e.preventDefault();
    e.stopPropagation();
    busyPostId = post.id;
    try {
      const res = await api.post<{ post: Post }>(`/api/posts/${post.id}/duplicate`);
      toast.success('Draf duplikat dibuat.');
      router.navigate(`/posts/${res.post.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menduplikat.');
    } finally {
      busyPostId = null;
    }
  }

  async function quickRemix(post: Post, e: Event) {
    e.preventDefault();
    e.stopPropagation();
    busyPostId = post.id;
    try {
      const res = await api.post<{ post: Post }>('/api/ai/remix', { post_id: post.id });
      toast.success('Draf remix AI siap diedit.');
      router.navigate(`/posts/${res.post.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membuat remix AI.');
    } finally {
      busyPostId = null;
    }
  }

  function requestQuickDelete(post: Post, e: Event) {
    e.preventDefault();
    e.stopPropagation();
    pendingDeletePost = post;
  }

  async function confirmQuickDelete() {
    const target = pendingDeletePost;
    if (!target) return;
    busyPostId = target.id;
    try {
      await api.del(`/api/posts/${target.id}`);
      pendingDeletePost = null;
      selectedIds = selectedIds.filter((id) => id !== target.id);
      toast.success('Utas dihapus.');
      await fetchPosts();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus.');
    } finally {
      busyPostId = null;
    }
  }

  function postThumbnails(post: Post): Media[] {
    const list: Media[] = [];
    for (const item of post.items) {
      for (const m of item.media) {
        list.push(m);
        if (list.length >= 4) return list;
      }
    }
    return list;
  }

  function postTimeText(post: Post): string {
    if (post.status === 'published' && post.published_at) {
      return `Terbit ${formatDateTime(post.published_at, tz)}`;
    }
    if (post.status === 'scheduled' && post.scheduled_at) {
      return `Jadwal ${formatDateTime(post.scheduled_at, tz)}`;
    }
    return `Diubah ${formatDateTime(post.updated_at, tz)}`;
  }

  function firstLine(post: Post): string {
    const raw = post.items[0]?.text?.trim() ?? '';
    if (!raw) return `${post.items.length} item tanpa teks`;
    return raw.split('\n')[0];
  }
</script>

<div class="space-y-4">
  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Utas</h1>
      <p class="text-sm text-muted-foreground">Kelola draf, jadwal, dan riwayat terbit.</p>
    </div>
    <Button
      href="/posts/new"
      onclick={(e: MouseEvent) => {
        e.preventDefault();
        router.navigate('/posts/new');
      }}
      class="h-10 gap-2 w-full sm:w-auto"
    >
      <PenLine class="size-4" aria-hidden="true" />
      Tulis utas
    </Button>
  </div>

  <div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
    <div class="flex items-center gap-2 min-w-0 max-w-full">
      <Tabs.Root value={statusFilter} onValueChange={onTabChange} class="max-w-full overflow-x-auto overflow-y-hidden">
        <Tabs.List class="h-9 w-max">
          {#each statusTabs as tab (tab.value)}
            {@const tabCount = counts[tab.value as keyof PostListCounts] ?? 0}
            <Tabs.Trigger value={tab.value} class="h-full px-3 gap-1.5 text-sm">
              <span>{tab.label}</span>
              {#if tabCount > 0}
                <span class="rounded-full bg-foreground/[0.08] px-1.5 py-0.5 text-[11px] leading-none font-medium tabular-nums text-foreground/70">
                  {formatNumber(tabCount)}
                </span>
              {/if}
            </Tabs.Trigger>
          {/each}
        </Tabs.List>
      </Tabs.Root>
    </div>

    <div class="flex flex-wrap items-center gap-2 w-full lg:w-auto">
      {#if campaigns.length > 0}
        <select
          class="h-10 rounded-md border border-input bg-background px-2.5 text-sm text-foreground max-w-[180px]"
          value={campaignFilter}
          onchange={(e) => changeCampaignFilter((e.currentTarget as HTMLSelectElement).value)}
          aria-label="Filter campaign"
        >
          <option value="">Semua campaign</option>
          {#each campaigns as c (c.id)}
            <option value={String(c.id)}>{c.name}</option>
          {/each}
        </select>
      {/if}
      <select
        class="h-10 rounded-md border border-input bg-background px-2.5 text-sm text-foreground"
        value={sourceFilter}
        onchange={(e) => changeSourceFilter((e.currentTarget as HTMLSelectElement).value)}
        aria-label="Filter sumber utas"
      >
        <option value="">Semua sumber</option>
        <option value="utas">Dari Utas</option>
        <option value="threads">Dari Threads</option>
      </select>
      <select
        class="h-10 rounded-md border border-input bg-background px-2.5 text-sm text-foreground"
        value={sort}
        onchange={(e) => changeSort((e.currentTarget as HTMLSelectElement).value)}
        aria-label="Urutkan utas"
      >
        <option value="recent">Terbaru</option>
        <option value="scheduled">Jadwal terdekat</option>
        <option value="views">Tayangan terbanyak</option>
        <option value="oldest">Terlama</option>
      </select>
      <div class="relative flex-1 sm:w-60">
        <Search
          class="size-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none"
          aria-hidden="true"
        />
        <Input
          type="search"
          placeholder="Cari judul atau isi..."
          bind:value={searchInput}
          oninput={onSearchInput}
          class="pl-9 pr-8 h-10"
          aria-label="Cari utas"
        />
        {#if searchInput}
          <button
            type="button"
            onclick={clearSearch}
            class="absolute right-2 top-1/2 -translate-y-1/2 size-6 rounded flex items-center justify-center text-muted-foreground hover:text-foreground hover:bg-muted"
            aria-label="Hapus pencarian"
          >
            <X class="size-3.5" aria-hidden="true" />
          </button>
        {/if}
      </div>
      <Button
        variant="outline"
        size="icon"
        onclick={fetchPosts}
        disabled={loading}
        aria-label="Muat ulang daftar utas"
        title="Muat ulang"
        class="size-10 shrink-0"
      >
        <RefreshCw class="size-4 {loading ? 'animate-spin' : ''}" aria-hidden="true" />
      </Button>
    </div>
  </div>

  {#if !loading && posts.length > 0}
    <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border/70 bg-muted/30 px-3 py-2 text-xs">
      <button
        type="button"
        onclick={toggleAll}
        class="inline-flex items-center gap-2 font-medium text-muted-foreground hover:text-foreground"
      >
        {#if allSelected}
          <CheckSquare class="size-4 text-foreground" aria-hidden="true" />
        {:else}
          <Square class="size-4" aria-hidden="true" />
        {/if}
        <span>{selectedIds.length > 0 ? `${selectedIds.length} dipilih` : 'Pilih semua di halaman ini'}</span>
      </button>
      {#if selectedIds.length > 0}
        <div class="flex flex-wrap items-center gap-1.5">
          {#if campaigns.length > 0}
            <Button
              size="sm"
              variant="outline"
              class="h-7 text-xs gap-1"
              disabled={bulkBusy}
              onclick={() => {
                bulkCampaignId = campaigns[0] ? String(campaigns[0].id) : '';
                bulkCampaignOpen = true;
              }}
            >
              <FolderKanban class="size-3.5" aria-hidden="true" />
              Masukkan ke Campaign
            </Button>
          {/if}
          {#if campaignFilter}
            <Button size="sm" variant="outline" class="h-7 text-xs" disabled={bulkBusy} onclick={runBulkRemoveFromCampaign}>
              Keluarkan dari Campaign
            </Button>
          {/if}
          <Button size="sm" variant="outline" class="h-7 text-xs gap-1" disabled={bulkBusy} onclick={() => runBulk('queue')}>
            <Clock class="size-3.5" aria-hidden="true" />
            Antrekan
          </Button>
          <Button size="sm" variant="outline" class="h-7 text-xs" disabled={bulkBusy} onclick={() => runBulk('unschedule')}>
            Batalkan jadwal
          </Button>
          <Button size="sm" variant="destructive" class="h-7 text-xs gap-1" disabled={bulkBusy} onclick={() => (bulkDeleteConfirmOpen = true)}>
            <Trash2 class="size-3.5" aria-hidden="true" />
            Hapus
          </Button>
        </div>
      {/if}
    </div>
  {/if}

  {#if loading}
    <div class="space-y-3">
      <Skeleton class="h-24 w-full rounded-xl" />
      <Skeleton class="h-24 w-full rounded-xl" />
      <Skeleton class="h-24 w-full rounded-xl" />
    </div>
  {:else if error}
    <Card.Root>
      <Card.Content class="py-8 text-center space-y-3">
        <p class="text-sm text-destructive">{error}</p>
        <Button variant="outline" size="sm" onclick={fetchPosts} class="gap-2">
          <RefreshCw class="size-4" aria-hidden="true" />
          Coba lagi
        </Button>
      </Card.Content>
    </Card.Root>
  {:else if posts.length === 0}
    <Card.Root>
      <Card.Content class="py-12 text-center space-y-3">
        <p class="text-base font-medium">Belum ada utas.</p>
        <p class="text-sm text-muted-foreground">
          {searchInput.trim() || statusFilter !== 'all'
            ? 'Coba ubah filter atau kata kunci pencarian.'
            : 'Mulai tulis utas baru untuk dijadwalkan ke Threads.'}
        </p>
        {#if !searchInput.trim() && statusFilter === 'all'}
          <Button
            href="/posts/new"
            onclick={(e: MouseEvent) => {
              e.preventDefault();
              router.navigate('/posts/new');
            }}
            class="gap-2 mt-1"
          >
            <PenLine class="size-4" aria-hidden="true" />
            Tulis utas
          </Button>
        {/if}
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="space-y-2.5">
      {#each posts as post (post.id)}
        {@const thumbs = postThumbnails(post)}
        <a
          href={`/posts/${post.id}`}
          onclick={(e) => {
            e.preventDefault();
            router.navigate(`/posts/${post.id}`);
          }}
          class="group block rounded-xl border border-border bg-card p-4 hover:border-foreground/30 hover:bg-card/80 transition-colors"
        >
          <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div class="flex items-start gap-3 min-w-0 flex-1">
              <button
                type="button"
                onclick={(e) => toggleSelect(post.id, e)}
                class="mt-1 shrink-0 text-muted-foreground hover:text-foreground"
                aria-label="Pilih utas"
              >
                {#if selectedIds.includes(post.id)}
                  <CheckSquare class="size-4 text-foreground" aria-hidden="true" />
                {:else}
                  <Square class="size-4" aria-hidden="true" />
                {/if}
              </button>
              <div class="min-w-0 flex-1 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="text-base font-semibold truncate group-hover:underline underline-offset-4">{post.title || 'Tanpa judul'}</h2>
                <Badge class={statusBadgeClass(post.status)}>{statusLabel(post.status)}</Badge>
                {#if post.topic_tag}
                  <Badge variant="outline" class="text-[11px] font-normal">{post.topic_tag}</Badge>
                {/if}
                {#if post.campaigns && post.campaigns.length > 0}
                  {#each post.campaigns as camp (camp.id)}
                    <Badge variant="secondary" class="text-[11px] font-normal gap-1">
                      <FolderKanban class="size-3" aria-hidden="true" />
                      {camp.name}
                    </Badge>
                  {/each}
                {/if}
              </div>
              <p class="text-sm text-muted-foreground line-clamp-2">{firstLine(post)}</p>
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1 pt-0.5 text-xs text-muted-foreground tabular-nums">
                <span class="font-medium text-foreground/80">{post.items.length} post</span>
                <span>·</span>
                <span>{postTimeText(post)}</span>
                {#if post.status === 'published' && post.metrics}
                  <span>·</span>
                  <span class="inline-flex items-center gap-1">
                    <Eye class="size-3.5" aria-hidden="true" />
                    {formatNumber(post.metrics.views)}
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <Heart class="size-3.5" aria-hidden="true" />
                    {formatNumber(post.metrics.likes)}
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <MessageCircle class="size-3.5" aria-hidden="true" />
                    {formatNumber(post.metrics.replies)}
                  </span>
                  {#if post.metrics.views > 0}
                    {@const er = ((post.metrics.likes + post.metrics.replies + post.metrics.reposts + post.metrics.quotes + post.metrics.shares) / post.metrics.views) * 100}
                    <span class="rounded bg-muted px-1.5 py-0.5 text-[11px] font-medium text-foreground">
                      ER {er.toFixed(1)}%
                    </span>
                  {/if}
                {/if}
              </div>
              {#if post.status === 'failed' && post.error}
                <p class="text-xs text-destructive pt-1 line-clamp-1">{post.error}</p>
              {/if}
              </div>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              {#if thumbs.length > 0}
                <div class="flex items-center gap-1.5">
                  {#each thumbs.slice(0, 3) as m (m.id)}
                    <img
                      src={m.url}
                      alt=""
                      width="48"
                      height="48"
                      loading="lazy"
                      class="size-12 rounded-md object-cover border border-border bg-muted"
                    />
                  {/each}
                  {#if thumbs.length > 3}
                    <span class="size-12 rounded-md border border-border bg-muted text-xs font-medium flex items-center justify-center text-muted-foreground">
                      +{thumbs.length - 3}
                    </span>
                  {/if}
                </div>
              {/if}
              <div class="flex items-center gap-1">
                {#if post.status === 'draft' || post.status === 'failed'}
                  <Button
                    variant="ghost"
                    size="icon"
                    class="size-8"
                    disabled={busyPostId === post.id}
                    onclick={(e: MouseEvent) => quickQueue(post, e)}
                    title="Masukkan ke antrean"
                    aria-label="Masukkan ke antrean"
                  >
                    <Clock class="size-3.5" aria-hidden="true" />
                  </Button>
                {/if}
                {#if post.status === 'published'}
                  <Button
                    variant="ghost"
                    size="icon"
                    class="size-8"
                    disabled={busyPostId === post.id}
                    onclick={(e: MouseEvent) => quickRemix(post, e)}
                    title="Remix dengan AI"
                    aria-label="Remix dengan AI"
                  >
                    <Sparkles class="size-3.5" aria-hidden="true" />
                  </Button>
                {/if}
                <Button
                  variant="ghost"
                  size="icon"
                  class="size-8"
                  disabled={busyPostId === post.id}
                  onclick={(e: MouseEvent) => quickDuplicate(post, e)}
                  title="Duplikat jadi draf"
                  aria-label="Duplikat jadi draf"
                >
                  <Copy class="size-3.5" aria-hidden="true" />
                </Button>
                {#if post.status !== 'publishing'}
                  <Button
                    variant="ghost"
                    size="icon"
                    class="size-8 text-muted-foreground hover:text-destructive"
                    disabled={busyPostId === post.id}
                    onclick={(e: MouseEvent) => requestQuickDelete(post, e)}
                    title="Hapus utas"
                    aria-label="Hapus utas"
                  >
                    <Trash2 class="size-3.5" aria-hidden="true" />
                  </Button>
                {/if}
              </div>
              <ArrowUpRight class="hidden sm:block size-4 text-muted-foreground/50 group-hover:text-foreground transition-colors" aria-hidden="true" />
            </div>
          </div>
        </a>
      {/each}
    </div>

    <Pagination
      {meta}
      itemLabel="utas"
      onPageChange={changePage}
      onPerPageChange={changePerPage}
    />
  {/if}
</div>

<ConfirmDialog
  bind:open={() => pendingDeletePost !== null, (v) => { if (!v) pendingDeletePost = null; }}
  title="Hapus utas?"
  description={pendingDeletePost
    ? `Utas "${pendingDeletePost.title || pendingDeletePost.items[0]?.text?.slice(0, 60) || 'Tanpa judul'}" akan dihapus permanen dari aplikasi. Postingan yang sudah terbit di Threads tidak ikut terhapus.`
    : ''}
  confirmLabel="Hapus"
  busyLabel="Menghapus..."
  busy={pendingDeletePost !== null && busyPostId === pendingDeletePost.id}
  onconfirm={confirmQuickDelete}
/>

<ConfirmDialog
  bind:open={bulkDeleteConfirmOpen}
  title={`Hapus ${selectedIds.length} utas?`}
  description="Semua utas yang dipilih akan dihapus permanen dari aplikasi. Postingan yang sudah terbit di Threads tidak ikut terhapus."
  confirmLabel="Hapus semua"
  busyLabel="Menghapus..."
  busy={bulkBusy}
  onconfirm={() => runBulk('delete')}
/>

<Dialog.Root bind:open={bulkCampaignOpen}>
  <Dialog.Content class="sm:max-w-md">
    <Dialog.Header>
      <Dialog.Title>Masukkan ke Campaign</Dialog.Title>
      <Dialog.Description>
        Pilih campaign tujuan untuk {selectedIds.length} utas terpilih.
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3 py-2">
      <select
        class="h-10 w-full rounded-md border border-input bg-background px-3 text-sm text-foreground"
        bind:value={bulkCampaignId}
      >
        {#each campaigns as c (c.id)}
          <option value={String(c.id)}>{c.name}{c.client_name ? ` (${c.client_name})` : ''}</option>
        {/each}
      </select>
    </div>
    <Dialog.Footer>
      <Button type="button" variant="outline" onclick={() => (bulkCampaignOpen = false)}>Batal</Button>
      <Button type="button" disabled={bulkBusy || !bulkCampaignId} onclick={runBulkAddToCampaign}>
        {bulkBusy ? 'Menyimpan...' : 'Masukkan'}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
