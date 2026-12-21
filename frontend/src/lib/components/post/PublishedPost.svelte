<script lang="ts">
  import { onMount } from 'svelte';
  import { toast } from 'svelte-sonner';
  import {
    ArrowLeft,
    ClipboardCopy,
    Copy,
    Download,
    ExternalLink,
    Eye,
    Heart,
    Loader2,
    MessageCircle,
    Quote,
    RefreshCw,
    Repeat2,
    Send,
    Share2,
    Sparkles,
    Check,
    Undo2,
    Trash2,
    MessagesSquare,
    TrendingUp,
    X,
    ZoomIn,
    FolderKanban,
    Link2
  } from '@lucide/svelte';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { inbox } from '$lib/inbox.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { formatDateTime, formatNumber, initials, timeAgo } from '$lib/format';
  import type { Campaign, CampaignListResponse, Post, Reply, RepliesResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Badge } from '$lib/components/ui/badge';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Card from '$lib/components/ui/card';
  import * as Tabs from '$lib/components/ui/tabs';
  import * as Dialog from '$lib/components/ui/dialog';

  let {
    post = $bindable(),
    duplicating = false,
    onduplicate,
    ondelete
  }: { post: Post; duplicating?: boolean; onduplicate: () => void; ondelete: () => void } = $props();

  type Draft = { text: string; suggestions: string[]; suggesting: boolean; sending: boolean };

  let filter = $state<'open' | 'all'>('open');
  let selectedItemId = $state<number | null>(null);
  let expandAllItems = $state(false);
  let lightboxUrl = $state<string | null>(null);
  let allCampaigns = $state<Campaign[]>([]);
  let savingCampaigns = $state(false);
  let copiedPermalink = $state(false);
  let replies = $state<Reply[]>([]);
  let loadingReplies = $state(true);
  let refreshing = $state(false);
  let drafts = $state<Record<number, Draft>>({});

  const tz = $derived(appSettings.timezone);
  const threadsUsername = $derived(appSettings.data?.threads?.username || 'akun.anda');
  const threadsPicture = $derived(appSettings.data?.threads?.profile_picture_url || '');
  const m = $derived(post.metrics);
  const interactions = $derived(m ? m.likes + m.replies + m.reposts + m.quotes : 0);
  const engagement = $derived(m && m.views > 0 ? (interactions / m.views) * 100 : null);
  const firstViews = $derived(post.items[0]?.metrics?.views ?? 0);
  const selectedItemIndex = $derived(selectedItemId ? post.items.findIndex((it) => it.id === selectedItemId) : -1);
  const selectedItem = $derived(selectedItemIndex >= 0 ? post.items[selectedItemIndex] : null);
  const openCount = $derived(replies.filter((r) => !r.done_at).length);
  const shown = $derived.by(() => {
    let list = filter === 'open' ? replies.filter((r) => !r.done_at) : replies;
    if (selectedItemId !== null) {
      list = list.filter((r) => r.post_item_id === selectedItemId);
    }
    return list;
  });
  const repliesByItem = $derived.by(() => {
    const counts: Record<number, number> = {};
    for (const r of replies) counts[r.post_item_id] = (counts[r.post_item_id] ?? 0) + 1;
    return counts;
  });

  const stats = $derived([
    { label: 'Tayangan', value: m?.views, icon: Eye },
    { label: 'Suka', value: m?.likes, icon: Heart },
    { label: 'Balasan', value: m?.replies, icon: MessageCircle },
    { label: 'Repost', value: m?.reposts, icon: Repeat2 },
    { label: 'Kutipan', value: m?.quotes, icon: Quote },
    { label: 'Dibagikan', value: m?.shares, icon: Share2 }
  ]);

  let copiedText = $state(false);

  async function copyThreadText() {
    const text = post.items
      .slice()
      .sort((a, b) => a.position - b.position)
      .map((it) => it.text.trim())
      .filter(Boolean)
      .join('\n\n---\n\n');
    if (!text) return;
    try {
      await navigator.clipboard.writeText(text);
      copiedText = true;
      toast.success('Naskah utas disalin.');
      setTimeout(() => (copiedText = false), 2000);
    } catch {
      toast.error('Gagal menyalin teks.');
    }
  }

  function ensureDrafts(list: Reply[]) {
    for (const r of list) {
      if (!drafts[r.id]) drafts[r.id] = { text: '', suggestions: [], suggesting: false, sending: false };
    }
  }

  async function loadReplies() {
    try {
      const res = await api.get<RepliesResponse>(`/api/replies?status=all&post_id=${post.id}`);
      ensureDrafts(res.data);
      replies = res.data;
      inbox.open = res.open;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal memuat balasan.');
    } finally {
      loadingReplies = false;
    }
  }

  async function refresh() {
    refreshing = true;
    try {
      const res = await api.post<{ post: Post; added: number }>(`/api/posts/${post.id}/refresh`);
      post = res.post;
      await loadReplies();
      toast.success(res.added > 0 ? `Data diperbarui, ${res.added} balasan baru.` : 'Data diperbarui.');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal memperbarui data.');
    } finally {
      refreshing = false;
    }
  }

  async function suggest(r: Reply) {
    const d = drafts[r.id];
    d.suggesting = true;
    try {
      const res = await api.post<{ answers: string[] }>(`/api/ai/replies/${r.id}`);
      d.suggestions = res.answers;
      if (!d.text && res.answers[0]) d.text = res.answers[0];
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'AI gagal membuat saran.');
    } finally {
      d.suggesting = false;
    }
  }

  async function send(r: Reply) {
    const d = drafts[r.id];
    if (!d.text.trim()) return;
    d.sending = true;
    try {
      const res = await api.post<{ reply: Reply }>(`/api/replies/${r.id}/answer`, { text: d.text.trim() });
      replies = replies.map((x) => (x.id === r.id ? { ...x, ...res.reply } : x));
      inbox.open = Math.max(0, inbox.open - 1);
      toast.success(`Terkirim ke @${r.username}.`);
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal mengirim balasan.');
    } finally {
      d.sending = false;
    }
  }

  async function markDone(r: Reply, done: boolean) {
    try {
      const res = await api.post<{ reply: Reply }>(`/api/replies/${r.id}/done`, { done });
      replies = replies.map((x) => (x.id === r.id ? { ...x, ...res.reply } : x));
      inbox.open = Math.max(0, inbox.open + (done ? -1 : 1));
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal memperbarui.');
    }
  }

  function selectSubUtas(id: number) {
    selectedItemId = selectedItemId === id ? null : id;
    if (selectedItemId !== null && typeof window !== 'undefined' && window.innerWidth < 1024) {
      setTimeout(() => {
        document.getElementById('sub-utas-inspector')?.scrollIntoView({ behavior: 'smooth', block: 'nearest' });
      }, 30);
    }
  }

  function isFresh(iso: string) {
    return Date.now() - new Date(iso).getTime() < 60 * 60 * 1000;
  }

  async function syncPostInBackground() {
    try {
      const res = await api.post<{ updated: boolean; post?: Post }>('/api/sync/context', {
        context: 'post',
        post_id: post.id
      });
      if (res?.updated && res.post) {
        post = res.post;
        await loadReplies();
      }
    } catch {
      // silent background sync
    }
  }

  async function loadCampaigns() {
    try {
      const res = await api.get<CampaignListResponse>('/api/campaigns');
      allCampaigns = res.data;
    } catch {
      // non-fatal
    }
  }

  async function togglePostCampaign(campaignId: number) {
    if (savingCampaigns) return;
    const current = (post.campaigns ?? []).map((c) => c.id);
    const next = current.includes(campaignId) ? current.filter((id) => id !== campaignId) : [...current, campaignId];
    savingCampaigns = true;
    try {
      const res = await api.put<{ post: Post }>(`/api/posts/${post.id}/campaigns`, { campaign_ids: next });
      post = res.post;
      toast.success('Campaign utas diperbarui.');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal memperbarui campaign.');
    } finally {
      savingCampaigns = false;
    }
  }

  async function copyPermalink() {
    if (!post.permalink) return;
    try {
      await navigator.clipboard.writeText(post.permalink);
      copiedPermalink = true;
      toast.success('Permalink Threads disalin.');
      setTimeout(() => (copiedPermalink = false), 2000);
    } catch {
      toast.error('Gagal menyalin permalink.');
    }
  }

  onMount(() => {
    loadReplies();
    loadCampaigns();
    syncPostInBackground();
  });
</script>

<div class="space-y-5">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="flex items-center gap-2 min-w-0">
      <Button
        variant="ghost"
        size="sm"
        href="/posts"
        onclick={(e: MouseEvent) => {
          e.preventDefault();
          router.navigate('/posts');
        }}
        class="gap-1.5 px-2"
      >
        <ArrowLeft class="size-4" aria-hidden="true" />
        Utas
      </Button>
      <Badge class="bg-emerald-500/15 text-emerald-700 dark:text-emerald-300 border-emerald-500/25">Terbit</Badge>
      {#if post.source === 'threads'}
        <Badge variant="outline">Dari app Threads</Badge>
      {/if}
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Button variant="outline" size="sm" class="gap-1.5 h-9" onclick={refresh} disabled={refreshing}>
        <RefreshCw class="size-4 {refreshing ? 'animate-spin' : ''}" aria-hidden="true" />
        Perbarui data
      </Button>
      {#if post.permalink}
        <Button variant="outline" size="sm" class="gap-1.5 h-9" href={post.permalink} target="_blank" rel="noopener">
          <ExternalLink class="size-4" aria-hidden="true" />
          Buka di Threads
        </Button>
        <Button variant="outline" size="sm" class="gap-1.5 h-9" onclick={copyPermalink} title="Salin permalink Threads">
          {#if copiedPermalink}
            <Check class="size-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
            Link disalin
          {:else}
            <Link2 class="size-4" aria-hidden="true" />
            Salin link
          {/if}
        </Button>
      {/if}
      <Button variant="outline" size="sm" class="gap-1.5 h-9" onclick={copyThreadText} title="Salin seluruh teks utas">
        {#if copiedText}
          <Check class="size-4 text-emerald-600 dark:text-emerald-400" aria-hidden="true" />
          Tersalin
        {:else}
          <ClipboardCopy class="size-4" aria-hidden="true" />
          Salin teks
        {/if}
      </Button>
      <Button variant="outline" size="sm" class="gap-1.5 h-9" href="/api/posts/{post.id}/export" download title="Unduh naskah dan gambar dalam ZIP">
        <Download class="size-4" aria-hidden="true" />
        Ekspor
      </Button>
      <Button variant="outline" size="sm" class="gap-1.5 h-9" onclick={onduplicate} disabled={duplicating}>
        {#if duplicating}<Loader2 class="size-4 animate-spin" />{:else}<Copy class="size-4" aria-hidden="true" />{/if}
        Duplikat
      </Button>
      <Button variant="ghost" size="icon" class="size-9 text-destructive hover:text-destructive" onclick={ondelete} aria-label="Hapus utas">
        <Trash2 class="size-4" />
      </Button>
    </div>
  </div>

  <div class="min-w-0 space-y-2">
    <h1 class="text-xl font-semibold tracking-tight break-words">{post.title}</h1>
    <p class="text-sm text-muted-foreground">
      Terbit {formatDateTime(post.published_at, tz)} · {post.items.length} item
      {#if post.topic_tag} · #{post.topic_tag}{/if}
      {#if m?.fetched_at} · data {timeAgo(m.fetched_at)}{/if}
    </p>
    {#if allCampaigns.length > 0}
      <div class="flex flex-wrap items-center gap-1.5 pt-0.5">
        <span class="inline-flex items-center gap-1 text-xs text-muted-foreground mr-1">
          <FolderKanban class="size-3.5" />
          Campaign:
        </span>
        {#each allCampaigns as c (c.id)}
          {@const active = (post.campaigns ?? []).some((pc) => pc.id === c.id)}
          <button
            type="button"
            disabled={savingCampaigns}
            onclick={() => togglePostCampaign(c.id)}
            class="inline-flex items-center gap-1 rounded-full border px-2.5 py-0.5 text-xs transition-colors disabled:opacity-60 {active
              ? 'border-primary bg-primary text-primary-foreground font-medium'
              : 'border-border bg-background text-muted-foreground hover:text-foreground hover:bg-muted/50'}"
          >
            {c.name}
          </button>
        {/each}
      </div>
    {/if}
  </div>

  <div class="grid gap-2 sm:gap-3 grid-cols-3 xl:grid-cols-7 [&>*]:min-w-0">
    {#each stats as s (s.label)}
      <div class="rounded-xl border bg-card p-3 sm:p-3.5">
        <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
          <s.icon class="size-3.5" aria-hidden="true" />
          {s.label}
        </div>
        <p class="mt-1.5 text-xl sm:text-2xl font-semibold tabular-nums">{m ? formatNumber(s.value ?? 0) : '–'}</p>
      </div>
    {/each}
    <div class="rounded-xl border bg-brand/10 border-brand/40 p-3 sm:p-3.5 col-span-3 xl:col-span-1">
      <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
        <TrendingUp class="size-3.5" aria-hidden="true" />
        Engagement
      </div>
      <p class="mt-1.5 text-2xl font-semibold tabular-nums">
        {engagement === null ? '–' : `${engagement.toLocaleString('id-ID', { maximumFractionDigits: 1 })}%`}
      </p>
      <p class="text-[11px] text-muted-foreground">{formatNumber(interactions)} interaksi</p>
    </div>
  </div>

  {#if !m}
    <p class="text-sm text-muted-foreground rounded-xl border border-dashed p-4">
      Angka belum diambil dari Threads. Tekan <strong>Perbarui data</strong> untuk mengambilnya sekarang.
    </p>
  {/if}

  <div class="grid gap-5 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)] items-start">
    <!-- Left: Authentic Threads Feed View (klik sub-utas untuk detail) -->
    <Card.Root>
      <Card.Header class="pb-3">
        <div class="flex items-center justify-between gap-2">
          <div>
            <Card.Title class="text-base">Pratinjau Utas Threads</Card.Title>
            <Card.Description class="text-xs">
              Klik sub-utas mana saja untuk melihat detail metrik, retensi, dan balasannya.
            </Card.Description>
          </div>
          <div class="flex items-center gap-1.5 shrink-0">
            {#if post.items.length > 1}
              <Button variant="outline" size="sm" class="h-7 text-xs" onclick={() => (expandAllItems = !expandAllItems)}>
                {expandAllItems ? 'Ringkas' : `Buka semua (${post.items.length})`}
              </Button>
            {/if}
            {#if selectedItem}
              <Button variant="ghost" size="sm" class="h-7 text-xs gap-1" onclick={() => (selectedItemId = null)}>
                <X class="size-3.5" />
                Reset
              </Button>
            {/if}
          </div>
        </div>
      </Card.Header>
      <Card.Content class="space-y-0">
        {#each post.items as item, i (item.id)}
          {@const reach = firstViews > 0 && item.metrics ? Math.min(100, Math.round((item.metrics.views / firstViews) * 100)) : null}
          {@const isSelected = selectedItemId === item.id}
          <div
            role="button"
            tabindex="0"
            onclick={() => selectSubUtas(item.id)}
            onkeydown={(e: KeyboardEvent) => {
              if (e.key === 'Enter' || e.key === ' ') {
                e.preventDefault();
                selectSubUtas(item.id);
              }
            }}
            class="relative flex gap-3 rounded-xl px-2.5 py-3 -mx-2.5 transition-colors cursor-pointer {isSelected
              ? 'bg-brand/10 ring-1 ring-brand/60'
              : 'hover:bg-muted/40'}"
          >
            <div class="flex flex-col items-center shrink-0">
              {#if threadsPicture}
                <img src={threadsPicture} alt={threadsUsername} class="size-9 rounded-full object-cover border border-border" />
              {:else}
                <div class="size-9 rounded-full bg-gradient-to-br from-amber-300 to-orange-500 text-zinc-950 text-[11px] font-bold flex items-center justify-center">
                  {initials(threadsUsername)}
                </div>
              {/if}
              {#if i < post.items.length - 1}
                <span class="w-0.5 flex-1 my-1.5 rounded-full bg-border" aria-hidden="true"></span>
              {/if}
            </div>

            <div class="min-w-0 flex-1 space-y-2">
              <div class="flex items-center gap-1.5 text-[13px]">
                <span class="font-semibold truncate">@{threadsUsername}</span>
                {#if i === 0 && post.topic_tag}
                  <span class="text-muted-foreground">›</span>
                  <span class="text-muted-foreground text-xs truncate">{post.topic_tag}</span>
                {/if}
                <span class="ml-auto flex items-center gap-1.5 text-xs text-muted-foreground shrink-0">
                  <span class="font-mono">#{i + 1}</span>
                  {#if isSelected}
                    <Badge variant="default" class="bg-brand text-brand-foreground text-[10px] px-1.5 py-0">Dipilih</Badge>
                  {/if}
                </span>
              </div>

              {#if item.text.trim()}
                <p class="text-[14px] whitespace-pre-line break-words leading-snug {i > 0 && !expandAllItems ? 'line-clamp-2 text-foreground/85' : ''}">
                  {item.text}
                </p>
              {/if}

              {#if item.media.length > 0}
                {#if i === 0 || expandAllItems}
                  <div class="flex gap-2 overflow-x-auto pt-0.5">
                    {#each item.media as md (md.id)}
                      <button
                        type="button"
                        onclick={(e: MouseEvent) => {
                          e.stopPropagation();
                          lightboxUrl = md.url;
                        }}
                        class="group relative shrink-0 overflow-hidden rounded-xl border border-border bg-muted/30"
                      >
                        <img src={md.url} alt="" class="h-44 w-auto object-cover transition-transform group-hover:scale-[1.02]" loading="lazy" />
                        <span class="absolute bottom-1.5 right-1.5 rounded bg-black/70 p-1 text-white opacity-0 transition-opacity group-hover:opacity-100">
                          <ZoomIn class="size-3" />
                        </span>
                      </button>
                    {/each}
                  </div>
                {:else}
                  <span class="inline-flex items-center gap-1 rounded border border-border bg-muted/40 px-2 py-0.5 text-[11px] text-muted-foreground">
                    {item.media.length} gambar
                  </span>
                {/if}
              {/if}

              <!-- Authentic Threads Action Bar with Real Counts -->
              <div class="flex flex-wrap items-center gap-x-4 gap-y-1 pt-1 text-xs text-muted-foreground tabular-nums">
                <span class="inline-flex items-center gap-1" title="Tayangan">
                  <Eye class="size-3.5" />{item.metrics ? formatNumber(item.metrics.views) : '–'}
                </span>
                <span class="inline-flex items-center gap-1" title="Suka">
                  <Heart class="size-3.5" />{item.metrics ? formatNumber(item.metrics.likes) : '–'}
                </span>
                <span class="inline-flex items-center gap-1" title="Balasan">
                  <MessageCircle class="size-3.5" />{item.metrics ? formatNumber(item.metrics.replies) : '–'}
                </span>
                <span class="inline-flex items-center gap-1" title="Repost & Kutipan">
                  <Repeat2 class="size-3.5" />{item.metrics ? formatNumber(item.metrics.reposts + item.metrics.quotes) : '–'}
                </span>
                <span class="inline-flex items-center gap-1" title="Dibagikan">
                  <Send class="size-3.5" />{item.metrics ? formatNumber(item.metrics.shares) : '–'}
                </span>
                {#if repliesByItem[item.id]}
                  <span class="text-[11px] text-foreground/70 font-medium">{repliesByItem[item.id]} di inbox</span>
                {/if}
                {#if item.permalink}
                  <a
                    href={item.permalink}
                    target="_blank"
                    rel="noopener"
                    onclick={(e: MouseEvent) => e.stopPropagation()}
                    class="ml-auto inline-flex items-center gap-1 hover:text-foreground"
                  >
                    Permalink <ExternalLink class="size-3" />
                  </a>
                {/if}
              </div>

              {#if post.items.length > 1 && i > 0 && reach !== null}
                <div class="flex items-center gap-2 pt-0.5">
                  <div class="h-1 flex-1 rounded-full bg-muted overflow-hidden">
                    <div class="h-full rounded-full bg-brand" style="width: {reach}%"></div>
                  </div>
                  <span class="text-[11px] tabular-nums text-muted-foreground w-9 text-right">{reach}%</span>
                </div>
              {/if}
            </div>
          </div>
        {/each}
      </Card.Content>
    </Card.Root>

    <!-- Right: Selected Sub-Utas Detail Inspector + Replies -->
    <div id="sub-utas-inspector" class="space-y-5">
      {#if selectedItem}
        {@const sm = selectedItem.metrics}
        {@const sInter = sm ? sm.likes + sm.replies + sm.reposts + sm.quotes + sm.shares : 0}
        {@const sEr = sm && sm.views > 0 ? (sInter / sm.views) * 100 : null}
        {@const sReach = firstViews > 0 && sm ? Math.min(100, Math.round((sm.views / firstViews) * 100)) : null}

        <Card.Root class="border-brand/60">
          <Card.Header class="pb-3 space-y-2.5">
            {#if post.items.length > 1}
              <div class="flex flex-wrap items-center gap-1 rounded-lg border border-border bg-muted/40 p-1 text-xs">
                {#each post.items as it, idx (it.id)}
                  <button
                    type="button"
                    onclick={() => (selectedItemId = it.id)}
                    class="rounded-md px-2.5 py-1 font-mono transition-colors {selectedItemId === it.id
                      ? 'bg-foreground text-background font-semibold'
                      : 'text-muted-foreground hover:text-foreground'}"
                  >
                    #{idx + 1}
                  </button>
                {/each}
              </div>
            {/if}
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <Card.Title class="text-base flex items-center gap-2">
                  Detail Sub-Utas #{selectedItemIndex + 1}
                  <span class="text-xs font-normal text-muted-foreground">dari {post.items.length}</span>
                </Card.Title>
                <Card.Description class="text-xs">
                  {sm?.fetched_at ? `Diperbarui ${timeAgo(sm.fetched_at)}` : 'Belum ada data metrik'}
                </Card.Description>
              </div>
              <div class="flex items-center gap-1.5">
                <Button variant="outline" size="sm" class="h-8 text-xs gap-1" onclick={refresh} disabled={refreshing}>
                  <RefreshCw class="size-3.5 {refreshing ? 'animate-spin' : ''}" />
                  Perbarui
                </Button>
                {#if selectedItem.permalink}
                  <Button variant="outline" size="sm" class="h-8 text-xs gap-1" href={selectedItem.permalink} target="_blank" rel="noopener">
                    <ExternalLink class="size-3.5" />
                    Threads
                  </Button>
                {/if}
                <Button variant="ghost" size="icon" class="size-8" onclick={() => (selectedItemId = null)} aria-label="Tutup detail sub-utas">
                  <X class="size-4" />
                </Button>
              </div>
            </div>
          </Card.Header>
          <Card.Content class="space-y-4">
            <div class="grid grid-cols-3 sm:grid-cols-6 gap-2 text-center">
              <div class="rounded-lg border bg-muted/30 p-2.5">
                <p class="text-[11px] text-muted-foreground">Tayangan</p>
                <p class="text-base font-bold tabular-nums">{sm ? formatNumber(sm.views) : '–'}</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-2.5">
                <p class="text-[11px] text-muted-foreground">Suka</p>
                <p class="text-base font-semibold tabular-nums">{sm ? formatNumber(sm.likes) : '–'}</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-2.5">
                <p class="text-[11px] text-muted-foreground">Balasan</p>
                <p class="text-base font-semibold tabular-nums">{sm ? formatNumber(sm.replies) : '–'}</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-2.5">
                <p class="text-[11px] text-muted-foreground">Repost</p>
                <p class="text-base font-semibold tabular-nums">{sm ? formatNumber(sm.reposts) : '–'}</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-2.5">
                <p class="text-[11px] text-muted-foreground">Kutipan</p>
                <p class="text-base font-semibold tabular-nums">{sm ? formatNumber(sm.quotes) : '–'}</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-2.5">
                <p class="text-[11px] text-muted-foreground">Bagikan</p>
                <p class="text-base font-semibold tabular-nums">{sm ? formatNumber(sm.shares) : '–'}</p>
              </div>
            </div>

            <div class="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-muted/40 px-3 py-2 text-xs">
              <span>
                Engagement Rate: <strong class="tabular-nums">{sEr === null ? '–' : `${sEr.toFixed(2)}%`}</strong>
                <span class="text-muted-foreground">({formatNumber(sInter)} interaksi)</span>
              </span>
              {#if post.items.length > 1 && selectedItemIndex > 0 && sReach !== null}
                <span>
                  Retensi dari #1: <strong class="tabular-nums">{sReach}%</strong>
                </span>
              {/if}
            </div>
          </Card.Content>
        </Card.Root>
      {/if}

      <Card.Root>
      <Card.Header class="pb-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div>
            <Card.Title class="text-base">
              {selectedItem ? `Balasan Sub-Utas #${selectedItemIndex + 1}` : 'Balasan pembaca'}
            </Card.Title>
            <Card.Description class="text-xs">
              {selectedItem
                ? 'Menampilkan balasan khusus untuk sub-utas yang dipilih.'
                : 'Jawab langsung dari sini, terkirim sebagai balasan di Threads.'}
            </Card.Description>
          </div>
          <Tabs.Root bind:value={filter}>
            <Tabs.List>
              <Tabs.Trigger value="open">Belum dijawab{openCount ? ` (${openCount})` : ''}</Tabs.Trigger>
              <Tabs.Trigger value="all">Semua ({replies.length})</Tabs.Trigger>
            </Tabs.List>
          </Tabs.Root>
        </div>
      </Card.Header>
      <Card.Content>
        {#if loadingReplies}
          <div class="space-y-3">
            {#each [1, 2] as i (i)}<Skeleton class="h-24 w-full rounded-xl" />{/each}
          </div>
        {:else if shown.length === 0}
          <div class="py-10 text-center space-y-2">
            <div class="mx-auto size-11 rounded-full bg-brand/15 flex items-center justify-center">
              <MessagesSquare class="size-5" />
            </div>
            <p class="text-sm font-medium">{filter === 'open' && replies.length > 0 ? 'Semua balasan sudah beres' : 'Belum ada balasan tercatat'}</p>
            <p class="text-xs text-muted-foreground">Tekan Perbarui data untuk mengambil balasan terbaru dari Threads.</p>
          </div>
        {:else}
          <ul class="divide-y -my-1">
            {#each shown as r (r.id)}
              {@const d = drafts[r.id]}
              <li class="py-4 first:pt-1 space-y-3">
                <div class="flex items-start gap-3">
                  <div class="size-8 shrink-0 rounded-full bg-gradient-to-br from-amber-300 to-rose-400 text-zinc-950 text-[11px] font-semibold flex items-center justify-center">
                    {initials(r.username)}
                  </div>
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2 flex-wrap">
                      <span class="font-semibold text-sm">@{r.username}</span>
                      <span class="text-xs text-muted-foreground">{timeAgo(r.replied_at)}</span>
                      {#if isFresh(r.replied_at) && !r.answered_at}
                        <span class="text-[11px] px-1.5 py-0.5 rounded-full bg-brand/25 font-medium">Masih hangat</span>
                      {/if}
                      {#if post.items.length > 1}
                        <span class="text-[11px] text-muted-foreground">di item {(post.items.findIndex((it) => it.id === r.post_item_id) + 1) || 1}</span>
                      {/if}
                      {#if r.permalink}
                        <a href={r.permalink} target="_blank" rel="noopener" class="ml-auto text-muted-foreground hover:text-foreground" aria-label="Buka balasan di Threads"><ExternalLink class="size-3.5" /></a>
                      {/if}
                    </div>
                    <p class="text-sm mt-1 whitespace-pre-line break-words">{r.text}</p>
                  </div>
                </div>

                {#if r.answered_at}
                  <div class="ml-11 rounded-lg bg-emerald-500/10 border border-emerald-500/25 px-3 py-2 text-sm">
                    <span class="text-xs font-medium text-emerald-700 dark:text-emerald-300">Jawaban Anda · {timeAgo(r.answered_at)}</span>
                    <p class="mt-0.5 whitespace-pre-line break-words">{r.answer_text}</p>
                  </div>
                {:else if d}
                  <div class="sm:ml-11 space-y-2">
                    {#if d.suggestions.length > 0}
                      <div class="flex flex-wrap gap-2">
                        {#each d.suggestions as s, i (i)}
                          <button
                            type="button"
                            onclick={() => (d.text = s)}
                            class="text-left text-xs rounded-lg border px-2.5 py-1.5 max-w-full hover:border-brand hover:bg-brand/10 transition-colors {d.text === s ? 'border-brand bg-brand/10' : ''}"
                          >{s}</button>
                        {/each}
                      </div>
                    {/if}
                    <Textarea
                      bind:value={d.text}
                      rows={2}
                      placeholder="Tulis jawaban... (⌘+Enter untuk kirim)"
                      maxlength={500}
                      class="resize-none"
                      onkeydown={(e: KeyboardEvent) => {
                        if ((e.metaKey || e.ctrlKey) && e.key === 'Enter' && d.text.trim() && !d.sending) {
                          e.preventDefault();
                          send(r);
                        }
                      }}
                    />
                    <div class="flex flex-wrap items-center gap-2">
                      <Button size="sm" variant="outline" onclick={() => suggest(r)} disabled={d.suggesting}>
                        {#if d.suggesting}<Loader2 class="size-3.5 animate-spin" />{:else}<Sparkles class="size-3.5" />{/if}
                        Saran AI
                      </Button>
                      <Button size="sm" variant="ghost" onclick={() => markDone(r, !r.done_at)}>
                        {#if r.done_at}<Undo2 class="size-3.5" /> Buka lagi{:else}<Check class="size-3.5" /> Tandai beres{/if}
                      </Button>
                      <span class="ml-auto text-xs text-muted-foreground tabular-nums">{d.text.length}/500</span>
                      <Button size="sm" onclick={() => send(r)} disabled={d.sending || !d.text.trim()}>
                        {#if d.sending}<Loader2 class="size-3.5 animate-spin" />{:else}<Send class="size-3.5" />{/if}
                        Kirim
                      </Button>
                    </div>
                  </div>
                {/if}
              </li>
            {/each}
          </ul>
        {/if}
      </Card.Content>
    </Card.Root>
    </div>
  </div>
</div>

<Dialog.Root
  open={lightboxUrl !== null}
  onOpenChange={(open) => {
    if (!open) lightboxUrl = null;
  }}
>
  <Dialog.Content class="max-w-4xl border-none bg-transparent p-0 shadow-none">
    {#if lightboxUrl}
      <img src={lightboxUrl} alt="Preview media" class="mx-auto max-h-[85dvh] max-w-full rounded-xl object-contain shadow-2xl" />
    {/if}
  </Dialog.Content>
</Dialog.Root>
