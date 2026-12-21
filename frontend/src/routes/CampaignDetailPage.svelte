<script lang="ts">
  import { onMount } from 'svelte';
  import {
    ArrowLeft,
    Building2,
    Check,
    Copy,
    Download,
    ExternalLink,
    Eye,
    FileText,
    Heart,
    Lock,
    MessageCircle,
    Pencil,
    PenLine,
    Plus,
    RefreshCw,
    Repeat2,
    Search,
    Share2,
    Trash2,
    Unlink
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
  import type { Campaign, CampaignDetailResponse, Post, PostListResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Label } from '$lib/components/ui/label';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Switch } from '$lib/components/ui/switch';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Card from '$lib/components/ui/card';
  import * as Dialog from '$lib/components/ui/dialog';
  import ConfirmDialog from '$lib/components/ConfirmDialog.svelte';

  let { campaignId }: { campaignId: number } = $props();

  let loading = $state(true);
  let error = $state<string | null>(null);
  let campaign = $state<Campaign | null>(null);
  let posts = $state<Post[]>([]);

  // Edit campaign dialog
  let editOpen = $state(false);
  let savingEdit = $state(false);
  let refreshingMetrics = $state(false);
  let editName = $state('');
  let editClient = $state('');
  let editDesc = $state('');
  let editTargetViews = $state('');
  let editTargetPosts = $state('');

  // Share controls
  let shareBusy = $state(false);
  let pinInput = $state('');
  let copied = $state(false);

  // Delete campaign
  let deleteOpen = $state(false);
  let deleting = $state(false);

  // Attach existing posts dialog
  let attachOpen = $state(false);
  let loadingAllPosts = $state(false);
  let allPosts = $state<Post[]>([]);
  let attachSearch = $state('');
  let selectedPostIds = $state<number[]>([]);
  let attaching = $state(false);

  // Detach busy
  let detachingPostId = $state<number | null>(null);

  const tz = $derived(appSettings.timezone);

  const shareUrl = $derived.by(() => {
    if (!campaign?.share_token || typeof window === 'undefined') return '';
    return `${window.location.origin}/share/${campaign.share_token}`;
  });

  const attachedIds = $derived(new Set(posts.map((p) => p.id)));

  const filteredAttachPosts = $derived.by(() => {
    const q = attachSearch.trim().toLowerCase();
    return allPosts.filter((p) => {
      if (attachedIds.has(p.id)) return false;
      if (!q) return true;
      const title = p.title.toLowerCase();
      const text = p.items.map((it) => it.text.toLowerCase()).join(' ');
      return title.includes(q) || text.includes(q);
    });
  });

  async function loadDetail() {
    loading = true;
    error = null;
    try {
      const res = await api.get<CampaignDetailResponse>(`/api/campaigns/${campaignId}`);
      campaign = res.campaign;
      posts = res.posts;
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Gagal memuat detail campaign.';
    } finally {
      loading = false;
    }
  }

  async function syncCampaignInBackground() {
    try {
      const res = await api.post<{ updated: boolean }>('/api/sync/context', {
        context: 'campaign',
        campaign_id: campaignId
      });
      if (res?.updated) {
        const fresh = await api.get<CampaignDetailResponse>(`/api/campaigns/${campaignId}`);
        campaign = fresh.campaign;
        posts = fresh.posts;
      }
    } catch {
      // silent background sync
    }
  }

  onMount(() => {
    loadDetail().then(() => syncCampaignInBackground());
  });

  async function handleManualRefresh() {
    if (!campaign || refreshingMetrics) return;
    refreshingMetrics = true;
    try {
      await api.post<{ updated: boolean }>('/api/sync/context', {
        context: 'campaign',
        campaign_id: campaign.id
      });
      await loadDetail();
      toast.success('Metrik campaign diperbarui.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperbarui metrik.');
    } finally {
      refreshingMetrics = false;
    }
  }

  function openEdit() {
    if (!campaign) return;
    editName = campaign.name;
    editClient = campaign.client_name;
    editDesc = campaign.description;
    editTargetViews = campaign.target_views ? String(campaign.target_views) : '';
    editTargetPosts = campaign.target_posts ? String(campaign.target_posts) : '';
    editOpen = true;
  }

  async function handleSaveEdit(e: SubmitEvent) {
    e.preventDefault();
    if (!campaign || !editName.trim()) return;
    savingEdit = true;
    try {
      const res = await api.put<CampaignDetailResponse>(`/api/campaigns/${campaign.id}`, {
        name: editName.trim(),
        client_name: editClient.trim(),
        description: editDesc.trim(),
        target_views: Math.max(0, Number(editTargetViews) || 0),
        target_posts: Math.max(0, Number(editTargetPosts) || 0)
      });
      campaign = res.campaign;
      posts = res.posts;
      editOpen = false;
      toast.success('Campaign diperbarui.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan perubahan.');
    } finally {
      savingEdit = false;
    }
  }

  async function updateShare(payload: Record<string, unknown>, successMsg: string) {
    if (!campaign) return;
    shareBusy = true;
    try {
      const res = await api.put<CampaignDetailResponse>(`/api/campaigns/${campaign.id}`, {
        name: campaign.name,
        client_name: campaign.client_name,
        description: campaign.description,
        ...payload
      });
      campaign = res.campaign;
      posts = res.posts;
      toast.success(successMsg);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperbarui pengaturan share.');
    } finally {
      shareBusy = false;
    }
  }

  async function handleSavePin(e: SubmitEvent) {
    e.preventDefault();
    const p = pinInput.trim();
    if (p.length < 4 || p.length > 20) {
      toast.error('PIN harus 4 sampai 20 karakter.');
      return;
    }
    await updateShare({ pin: p }, 'PIN akses berhasil disimpan.');
    pinInput = '';
  }

  async function copyShareLink() {
    if (!shareUrl) return;
    try {
      await navigator.clipboard.writeText(shareUrl);
      copied = true;
      toast.success('Link laporan disalin.');
      setTimeout(() => (copied = false), 2000);
    } catch {
      toast.error('Gagal menyalin link.');
    }
  }

  async function handleDeleteCampaign() {
    if (!campaign) return;
    deleting = true;
    try {
      await api.del(`/api/campaigns/${campaign.id}`);
      toast.success('Campaign dihapus. Utas di dalamnya tetap aman.');
      router.navigate('/campaigns');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus campaign.');
    } finally {
      deleting = false;
      deleteOpen = false;
    }
  }

  async function openAttachModal() {
    attachOpen = true;
    attachSearch = '';
    selectedPostIds = [];
    loadingAllPosts = true;
    try {
      const res = await api.get<PostListResponse>('/api/posts?per_page=50');
      allPosts = res.data;
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memuat daftar utas.');
    } finally {
      loadingAllPosts = false;
    }
  }

  function toggleSelectPost(id: number) {
    if (selectedPostIds.includes(id)) {
      selectedPostIds = selectedPostIds.filter((x) => x !== id);
    } else {
      selectedPostIds = [...selectedPostIds, id];
    }
  }

  async function handleAttachPosts() {
    if (!campaign || selectedPostIds.length === 0) return;
    attaching = true;
    try {
      const res = await api.post<CampaignDetailResponse>(`/api/campaigns/${campaign.id}/posts`, {
        post_ids: selectedPostIds
      });
      campaign = res.campaign;
      posts = res.posts;
      attachOpen = false;
      toast.success(`${selectedPostIds.length} utas ditambahkan ke campaign.`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menambahkan utas.');
    } finally {
      attaching = false;
    }
  }

  async function handleDetachPost(postId: number) {
    if (!campaign) return;
    detachingPostId = postId;
    try {
      const res = await api.del<CampaignDetailResponse>(`/api/campaigns/${campaign.id}/posts/${postId}`);
      campaign = res.campaign;
      posts = res.posts;
      toast.success('Utas dikeluarkan dari campaign.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengeluarkan utas.');
    } finally {
      detachingPostId = null;
    }
  }

  function postPreviewTitle(p: Post): string {
    if (p.title.trim()) return p.title;
    const first = p.items[0]?.text?.trim() ?? '';
    if (!first) return '(Utas tanpa teks)';
    return first.length > 90 ? first.slice(0, 90) + '...' : first;
  }
</script>

<div class="space-y-6">
  <div class="flex items-center justify-between gap-2">
    <Button
      variant="ghost"
      size="sm"
      href="/campaigns"
      onclick={(e: MouseEvent) => {
        e.preventDefault();
        router.navigate('/campaigns');
      }}
    >
      <ArrowLeft class="size-4" />
      Semua Campaign
    </Button>

    {#if campaign}
      <div class="flex flex-wrap items-center gap-2">
        <Button variant="outline" size="sm" onclick={handleManualRefresh} disabled={refreshingMetrics}>
          <RefreshCw class="size-4 {refreshingMetrics ? 'animate-spin' : ''}" />
          Perbarui Metrik
        </Button>
        <Button variant="outline" size="sm" href={`/api/campaigns/${campaign.id}/export`} target="_blank">
          <Download class="size-4" />
          CSV
        </Button>
        <Button variant="outline" size="sm" href={`/api/campaigns/${campaign.id}/pdf`} target="_blank">
          <FileText class="size-4" />
          Download PDF
        </Button>
        <Button variant="outline" size="sm" onclick={openEdit}>
          <Pencil class="size-4" />
          Edit Info
        </Button>
        <Button variant="outline" size="sm" class="text-destructive hover:text-destructive" onclick={() => (deleteOpen = true)}>
          <Trash2 class="size-4" />
          Hapus
        </Button>
      </div>
    {/if}
  </div>

  {#if loading}
    <div class="space-y-4">
      <Skeleton class="h-24 w-full" />
      <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
        {#each [1, 2, 3, 4] as _}
          <Skeleton class="h-24 w-full" />
        {/each}
      </div>
    </div>
  {:else if error || !campaign}
    <Card.Root>
      <Card.Content class="p-8 text-center space-y-3">
        <p class="text-sm text-destructive">{error ?? 'Campaign tidak ditemukan.'}</p>
        <Button variant="outline" onclick={loadDetail}>Coba lagi</Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <!-- Header Info -->
    <div class="space-y-2">
      <div class="flex flex-wrap items-center gap-2.5">
        <h1 class="text-2xl font-semibold tracking-tight">{campaign.name}</h1>
        {#if campaign.client_name}
          <Badge variant="secondary" class="gap-1">
            <Building2 class="size-3" />
            {campaign.client_name}
          </Badge>
        {/if}
      </div>
      {#if campaign.description}
        <p class="text-sm text-muted-foreground whitespace-pre-line max-w-3xl">{campaign.description}</p>
      {/if}
    </div>

    <!-- Summary KPIs -->
    <div class="grid gap-3 grid-cols-2 sm:grid-cols-3 lg:grid-cols-6">
      <Card.Root>
        <Card.Content class="p-4">
          <p class="text-xs text-muted-foreground">Total Utas</p>
          <p class="mt-1 text-2xl font-semibold tabular-nums">{formatNumber(campaign.summary.total_posts)}</p>
          <p class="mt-0.5 text-[11px] text-muted-foreground">
            {campaign.summary.published_count} terbit · {campaign.summary.scheduled_count} jadwal · {campaign.summary.draft_count} draf
          </p>
        </Card.Content>
      </Card.Root>
      <Card.Root>
        <Card.Content class="p-4">
          <p class="text-xs text-muted-foreground">Total Views</p>
          <p class="mt-1 text-2xl font-semibold tabular-nums">{formatNumber(campaign.summary.views)}</p>
          <p class="mt-0.5 text-[11px] text-muted-foreground">
            Rata-rata {formatNumber(campaign.summary.avg_views)}/utas
          </p>
        </Card.Content>
      </Card.Root>
      <Card.Root>
        <Card.Content class="p-4">
          <p class="text-xs text-muted-foreground">Likes</p>
          <p class="mt-1 text-2xl font-semibold tabular-nums">{formatNumber(campaign.summary.likes)}</p>
        </Card.Content>
      </Card.Root>
      <Card.Root>
        <Card.Content class="p-4">
          <p class="text-xs text-muted-foreground">Replies</p>
          <p class="mt-1 text-2xl font-semibold tabular-nums">{formatNumber(campaign.summary.replies)}</p>
        </Card.Content>
      </Card.Root>
      <Card.Root>
        <Card.Content class="p-4">
          <p class="text-xs text-muted-foreground">Repost & Share</p>
          <p class="mt-1 text-2xl font-semibold tabular-nums">
            {formatNumber(campaign.summary.reposts + campaign.summary.quotes + campaign.summary.shares)}
          </p>
          <p class="mt-0.5 text-[11px] text-muted-foreground">
            {formatNumber(campaign.summary.reposts)} repost · {formatNumber(campaign.summary.quotes)} quote
          </p>
        </Card.Content>
      </Card.Root>
      <Card.Root>
        <Card.Content class="p-4">
          <p class="text-xs text-muted-foreground">Engagement Rate</p>
          <p class="mt-1 text-2xl font-semibold tabular-nums">{campaign.summary.engagement_rate.toFixed(2)}%</p>
        </Card.Content>
      </Card.Root>
    </div>

    {#if (campaign.target_views ?? 0) > 0 || (campaign.target_posts ?? 0) > 0}
      <Card.Root>
        <Card.Content class="p-4 grid gap-4 sm:grid-cols-2">
          {#if (campaign.target_views ?? 0) > 0}
            {@const tv = campaign.target_views ?? 1}
            {@const pct = Math.min(100, Math.round((campaign.summary.views / tv) * 100))}
            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium">Target Views</span>
                <span class="tabular-nums text-muted-foreground">{formatNumber(campaign.summary.views)} / {formatNumber(tv)} ({pct}%)</span>
              </div>
              <div class="h-2 rounded-full bg-muted overflow-hidden">
                <div class="h-full rounded-full bg-brand transition-all" style="width: {pct}%"></div>
              </div>
            </div>
          {/if}
          {#if (campaign.target_posts ?? 0) > 0}
            {@const tp = campaign.target_posts ?? 1}
            {@const pct = Math.min(100, Math.round((campaign.summary.published_count / tp) * 100))}
            <div class="space-y-1.5">
              <div class="flex items-center justify-between text-xs">
                <span class="font-medium">Target Utas Terbit</span>
                <span class="tabular-nums text-muted-foreground">{campaign.summary.published_count} / {tp} utas ({pct}%)</span>
              </div>
              <div class="h-2 rounded-full bg-muted overflow-hidden">
                <div class="h-full rounded-full bg-emerald-500 transition-all" style="width: {pct}%"></div>
              </div>
            </div>
          {/if}
        </Card.Content>
      </Card.Root>
    {/if}

    <!-- Share ke Agency Panel -->
    <Card.Root>
      <Card.Header class="pb-3">
        <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <Card.Title class="text-base flex items-center gap-2">
              <Share2 class="size-4" />
              Share Laporan ke Agency
            </Card.Title>
            <Card.Description>
              Link laporan read-only berisi ringkasan performa dan detail tiap utas tanpa perlu login.
            </Card.Description>
          </div>
          <div class="flex items-center gap-2.5">
            <span class="text-xs font-medium text-muted-foreground">
              {campaign.share_enabled ? 'Link Aktif' : 'Nonaktif'}
            </span>
            <Switch
              checked={campaign.share_enabled}
              disabled={shareBusy}
              onCheckedChange={(val) =>
                updateShare({ share_enabled: val }, val ? 'Link share diaktifkan.' : 'Link share dinonaktifkan.')
              }
            />
          </div>
        </div>
      </Card.Header>
      <Card.Content class="space-y-4">
        {#if campaign.share_enabled && shareUrl}
          <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
            <Input value={shareUrl} readonly class="font-mono text-xs bg-muted/40" />
            <div class="flex items-center gap-2 shrink-0">
              <Button variant="outline" size="sm" onclick={copyShareLink}>
                {#if copied}
                  <Check class="size-4 text-emerald-600" />
                  Disalin
                {:else}
                  <Copy class="size-4" />
                  Salin Link
                {/if}
              </Button>
              <Button variant="outline" size="sm" href={shareUrl} target="_blank">
                <ExternalLink class="size-4" />
                Buka Preview
              </Button>
              <Button
                variant="ghost"
                size="sm"
                disabled={shareBusy}
                title="Buat link baru (link lama tidak akan berlaku lagi)"
                onclick={() => updateShare({ regenerate_token: true }, 'Token link diperbarui.')}
              >
                <RefreshCw class="size-4" />
                Reset Link
              </Button>
            </div>
          </div>
        {:else}
          <p class="text-xs text-muted-foreground">
            Aktifkan toggle di kanan atas untuk membuat link yang bisa dibagikan ke agency.
          </p>
        {/if}

        <div class="grid gap-4 border-t border-border pt-4 md:grid-cols-2">
          <div class="flex items-start justify-between gap-3 rounded-lg border border-border p-3 bg-muted/20">
            <div>
              <p class="text-sm font-medium">Sertakan Draf & Terjadwal</p>
              <p class="text-xs text-muted-foreground">
                Jika aktif, agency juga bisa melihat rencana timeline, jadwal, dan preview isi draf sebelum tayang.
              </p>
            </div>
            <Switch
              checked={campaign.share_include_drafts}
              disabled={shareBusy}
              onCheckedChange={(val) =>
                updateShare(
                  { share_include_drafts: val },
                  val ? 'Draf & jadwal kini ikut tampil di link share.' : 'Hanya utas terbit yang tampil di link share.'
                )
              }
            />
          </div>

          <div class="rounded-lg border border-border p-3 bg-muted/20 space-y-2">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-1.5">
                <Lock class="size-3.5 text-muted-foreground" />
                <p class="text-sm font-medium">
                  Proteksi PIN {campaign.has_pin ? '(Aktif)' : '(Opsional)'}
                </p>
              </div>
              {#if campaign.has_pin}
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  class="h-7 text-xs text-destructive hover:text-destructive"
                  disabled={shareBusy}
                  onclick={() => updateShare({ clear_pin: true }, 'PIN dihapus.')}
                >
                  Hapus PIN
                </Button>
              {/if}
            </div>
            <form onsubmit={handleSavePin} class="flex items-center gap-2">
              <Input
                bind:value={pinInput}
                placeholder={campaign.has_pin ? 'Masukkan PIN baru untuk mengganti...' : 'Set PIN (4–20 karakter)'}
                maxlength={20}
                class="h-8 text-xs"
              />
              <Button type="submit" size="sm" variant="secondary" class="h-8" disabled={shareBusy || !pinInput.trim()}>
                Simpan PIN
              </Button>
            </form>
          </div>
        </div>
      </Card.Content>
    </Card.Root>

    <!-- Daftar Utas di Campaign -->
    <div class="space-y-3">
      <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <h2 class="text-lg font-semibold">Utas dalam Campaign ({posts.length})</h2>
          <p class="text-xs text-muted-foreground">
            Tambahkan utas yang sudah terbit maupun yang masih draf/terjadwal.
          </p>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <Button variant="outline" size="sm" onclick={openAttachModal}>
            <Plus class="size-4" />
            Tambah Utas yang Ada
          </Button>
          <Button
            size="sm"
            href={`/posts/new?campaign_id=${campaign.id}`}
            onclick={(e: MouseEvent) => {
              e.preventDefault();
              router.navigate(`/posts/new?campaign_id=${campaign!.id}`);
            }}
          >
            <PenLine class="size-4" />
            Tulis Utas Baru
          </Button>
        </div>
      </div>

      {#if posts.length === 0}
        <Card.Root>
          <Card.Content class="p-8 text-center space-y-3">
            <FileText class="mx-auto size-8 text-muted-foreground/60" />
            <div class="space-y-1">
              <p class="font-medium text-sm">Belum ada utas di campaign ini</p>
              <p class="text-xs text-muted-foreground">
                Pilih utas yang sudah ada (termasuk yang sudah terbit) atau tulis utas baru langsung ke campaign ini.
              </p>
            </div>
          </Card.Content>
        </Card.Root>
      {:else}
        <div class="space-y-3">
          {#each posts as post (post.id)}
            <Card.Root>
              <Card.Content class="p-4 space-y-3">
                <div class="flex flex-col gap-2 sm:flex-row sm:items-start sm:justify-between">
                  <div class="space-y-1 min-w-0">
                    <div class="flex flex-wrap items-center gap-2">
                      <Badge class={statusBadgeClass(post.status)}>{statusLabel(post.status)}</Badge>
                      <span class="text-xs text-muted-foreground">
                        {post.items.length} slide
                        {#if post.published_at}
                          · Terbit {formatDateTime(post.published_at, tz)}
                        {:else if post.scheduled_at}
                          · Jadwal {formatDateTime(post.scheduled_at, tz)}
                        {/if}
                      </span>
                    </div>
                    <h3 class="font-medium text-sm sm:text-base">{postPreviewTitle(post)}</h3>
                  </div>

                  <div class="flex items-center gap-1.5 shrink-0">
                    {#if post.permalink}
                      <Button variant="ghost" size="sm" href={post.permalink} target="_blank">
                        <ExternalLink class="size-3.5" />
                        Threads
                      </Button>
                    {/if}
                    <Button
                      variant="outline"
                      size="sm"
                      href={`/posts/${post.id}`}
                      onclick={(e: MouseEvent) => {
                        e.preventDefault();
                        router.navigate(`/posts/${post.id}`);
                      }}
                    >
                      Buka
                    </Button>
                    <Button
                      variant="ghost"
                      size="sm"
                      title="Keluarkan dari campaign"
                      disabled={detachingPostId === post.id}
                      onclick={() => handleDetachPost(post.id)}
                    >
                      <Unlink class="size-3.5 text-muted-foreground" />
                    </Button>
                  </div>
                </div>

                {#if post.metrics}
                  <div class="flex flex-wrap items-center gap-4 text-xs text-muted-foreground border-t border-border pt-2.5">
                    <span class="flex items-center gap-1 tabular-nums">
                      <Eye class="size-3.5" />
                      {formatNumber(post.metrics.views)} views
                    </span>
                    <span class="flex items-center gap-1 tabular-nums">
                      <Heart class="size-3.5" />
                      {formatNumber(post.metrics.likes)} likes
                    </span>
                    <span class="flex items-center gap-1 tabular-nums">
                      <MessageCircle class="size-3.5" />
                      {formatNumber(post.metrics.replies)} replies
                    </span>
                    <span class="flex items-center gap-1 tabular-nums">
                      <Repeat2 class="size-3.5" />
                      {formatNumber(post.metrics.reposts + post.metrics.quotes)} repost/quote
                    </span>
                  </div>
                {/if}
              </Card.Content>
            </Card.Root>
          {/each}
        </div>
      {/if}
    </div>
  {/if}
</div>

<!-- Edit Campaign Dialog -->
<Dialog.Root bind:open={editOpen}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Edit Info Campaign</Dialog.Title>
    </Dialog.Header>
    <form onsubmit={handleSaveEdit} class="space-y-4">
      <div class="space-y-1.5">
        <Label for="edit-camp-name">Nama Campaign *</Label>
        <Input id="edit-camp-name" bind:value={editName} maxlength={120} required />
      </div>
      <div class="space-y-1.5">
        <Label for="edit-camp-client">Brand / Agency</Label>
        <Input id="edit-camp-client" bind:value={editClient} maxlength={120} />
      </div>
      <div class="space-y-1.5">
        <Label for="edit-camp-desc">Catatan / Target Deliverable</Label>
        <Textarea id="edit-camp-desc" bind:value={editDesc} rows={3} />
      </div>
      <div class="grid grid-cols-2 gap-3">
        <div class="space-y-1.5">
          <Label for="edit-camp-tviews">Target Views (opsional)</Label>
          <Input id="edit-camp-tviews" type="number" min={0} placeholder="50000" bind:value={editTargetViews} />
        </div>
        <div class="space-y-1.5">
          <Label for="edit-camp-tposts">Target Utas Terbit</Label>
          <Input id="edit-camp-tposts" type="number" min={0} placeholder="3" bind:value={editTargetPosts} />
        </div>
      </div>
      <Dialog.Footer>
        <Button type="button" variant="outline" onclick={() => (editOpen = false)}>Batal</Button>
        <Button type="submit" disabled={savingEdit}>{savingEdit ? 'Menyimpan...' : 'Simpan'}</Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Attach Existing Posts Dialog -->
<Dialog.Root bind:open={attachOpen}>
  <Dialog.Content class="sm:max-w-2xl">
    <Dialog.Header>
      <Dialog.Title>Tambah Utas ke Campaign</Dialog.Title>
      <Dialog.Description>
        Pilih utas yang sudah terbit, terjadwal, maupun draf untuk dimasukkan ke campaign ini.
      </Dialog.Description>
    </Dialog.Header>
    <div class="space-y-3">
      <div class="relative">
        <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input bind:value={attachSearch} placeholder="Cari judul atau isi utas..." class="pl-9" />
      </div>

      <div class="max-h-80 overflow-y-auto space-y-2 pr-1">
        {#if loadingAllPosts}
          <div class="space-y-2">
            {#each [1, 2, 3] as _}
              <Skeleton class="h-14 w-full" />
            {/each}
          </div>
        {:else if filteredAttachPosts.length === 0}
          <p class="py-8 text-center text-sm text-muted-foreground">
            Tidak ada utas lain yang tersedia.
          </p>
        {:else}
          {#each filteredAttachPosts as p (p.id)}
            {@const checked = selectedPostIds.includes(p.id)}
            <button
              type="button"
              onclick={() => toggleSelectPost(p.id)}
              class="w-full text-left rounded-lg border p-3 transition-colors {checked
                ? 'border-primary bg-accent/60'
                : 'border-border hover:bg-muted/40'}"
            >
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0 space-y-1">
                  <div class="flex items-center gap-2">
                    <Badge class={statusBadgeClass(p.status)}>{statusLabel(p.status)}</Badge>
                    <span class="text-xs text-muted-foreground">{p.items.length} slide</span>
                    {#if p.metrics}
                      <span class="text-xs text-muted-foreground tabular-nums">· {formatNumber(p.metrics.views)} views</span>
                    {/if}
                  </div>
                  <p class="text-sm font-medium truncate">{postPreviewTitle(p)}</p>
                </div>
                <div
                  class="mt-0.5 flex size-5 shrink-0 items-center justify-center rounded border {checked
                    ? 'border-primary bg-primary text-primary-foreground'
                    : 'border-input'}"
                >
                  {#if checked}
                    <Check class="size-3.5" />
                  {/if}
                </div>
              </div>
            </button>
          {/each}
        {/if}
      </div>
    </div>
    <Dialog.Footer>
      <Button type="button" variant="outline" onclick={() => (attachOpen = false)}>Batal</Button>
      <Button type="button" disabled={attaching || selectedPostIds.length === 0} onclick={handleAttachPosts}>
        {attaching ? 'Menambahkan...' : `Tambahkan (${selectedPostIds.length})`}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<ConfirmDialog
  bind:open={deleteOpen}
  title="Hapus Campaign?"
  description="Campaign akan dihapus, namun semua utas di dalamnya tetap tersimpan di halaman Utas."
  confirmLabel="Hapus Campaign"
  busy={deleting}
  onconfirm={handleDeleteCampaign}
/>
