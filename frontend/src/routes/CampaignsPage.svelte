<script lang="ts">
  import { onMount } from 'svelte';
  import {
    FolderKanban,
    Plus,
    Search,
    Share2,
    Lock,
    Eye,
    Heart,
    FileText,
    ArrowUpRight,
    Building2,
    Copy
  } from '@lucide/svelte';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { formatDateShort, formatNumber } from '$lib/format';
  import { appSettings } from '$lib/settings.svelte';
  import type { Campaign, CampaignDetailResponse, CampaignListResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Label } from '$lib/components/ui/label';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Switch } from '$lib/components/ui/switch';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Card from '$lib/components/ui/card';
  import * as Dialog from '$lib/components/ui/dialog';

  let loading = $state(true);
  let error = $state<string | null>(null);
  let campaigns = $state<Campaign[]>([]);
  let search = $state('');
  let shareFilter = $state<'all' | 'shared' | 'private'>('all');
  let sortMode = $state<'recent' | 'views' | 'posts'>('recent');

  let createOpen = $state(false);
  let creating = $state(false);
  let formName = $state('');
  let formClient = $state('');
  let formDesc = $state('');
  let formShareEnabled = $state(true);
  let formShareDrafts = $state(false);
  let formPin = $state('');

  const tz = $derived(appSettings.timezone);

  const filtered = $derived.by(() => {
    const q = search.trim().toLowerCase();
    let list = campaigns.filter((c) => {
      if (shareFilter === 'shared' && !c.share_enabled) return false;
      if (shareFilter === 'private' && c.share_enabled) return false;
      if (!q) return true;
      return (
        c.name.toLowerCase().includes(q) ||
        c.client_name.toLowerCase().includes(q) ||
        c.description.toLowerCase().includes(q)
      );
    });
    if (sortMode === 'views') {
      list = list.slice().sort((a, b) => b.summary.views - a.summary.views);
    } else if (sortMode === 'posts') {
      list = list.slice().sort((a, b) => b.summary.total_posts - a.summary.total_posts);
    }
    return list;
  });

  async function copyQuickShare(c: Campaign, e: MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    if (!c.share_token || typeof window === 'undefined') return;
    try {
      await navigator.clipboard.writeText(`${window.location.origin}/share/${c.share_token}`);
      toast.success(`Link share "${c.name}" disalin.`);
    } catch {
      toast.error('Gagal menyalin link.');
    }
  }

  async function loadCampaigns() {
    loading = true;
    error = null;
    try {
      const res = await api.get<CampaignListResponse>('/api/campaigns');
      campaigns = res.data;
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Gagal memuat daftar campaign.';
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadCampaigns();
  });

  function openCreate() {
    formName = '';
    formClient = '';
    formDesc = '';
    formShareEnabled = true;
    formShareDrafts = false;
    formPin = '';
    createOpen = true;
  }

  async function handleCreate(e: SubmitEvent) {
    e.preventDefault();
    if (!formName.trim()) {
      toast.error('Nama campaign wajib diisi.');
      return;
    }
    if (formPin.trim() && (formPin.trim().length < 4 || formPin.trim().length > 20)) {
      toast.error('PIN harus 4 sampai 20 karakter.');
      return;
    }
    creating = true;
    try {
      const res = await api.post<CampaignDetailResponse>('/api/campaigns', {
        name: formName.trim(),
        client_name: formClient.trim(),
        description: formDesc.trim(),
        share_enabled: formShareEnabled,
        share_include_drafts: formShareDrafts,
        pin: formPin.trim() || null
      });
      createOpen = false;
      toast.success('Campaign berhasil dibuat.');
      router.navigate(`/campaigns/${res.campaign.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membuat campaign.');
    } finally {
      creating = false;
    }
  }
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Campaign</h1>
      <p class="text-sm text-muted-foreground">
        Kelompokkan utas endorse atau tema konten, pantau ringkasan performa, dan bagikan laporan ke agency.
      </p>
    </div>
    <Button onclick={openCreate}>
      <Plus class="size-4" />
      Buat Campaign
    </Button>
  </div>

  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div class="inline-flex rounded-lg border border-border bg-muted/40 p-0.5 text-xs w-fit">
      {#each [
        { k: 'all', label: 'Semua' },
        { k: 'shared', label: 'Link Aktif' },
        { k: 'private', label: 'Privat' }
      ] as tab}
        <button
          type="button"
          onclick={() => (shareFilter = tab.k as 'all' | 'shared' | 'private')}
          class="rounded-md px-3 py-1.5 transition-colors {shareFilter === tab.k
            ? 'bg-background text-foreground font-medium shadow-xs'
            : 'text-muted-foreground hover:text-foreground'}"
        >
          {tab.label}
        </button>
      {/each}
    </div>

    <div class="flex items-center gap-2">
      <select
        class="h-9 rounded-md border border-input bg-background px-2.5 text-xs text-foreground"
        bind:value={sortMode}
        aria-label="Urutkan campaign"
      >
        <option value="recent">Terbaru</option>
        <option value="views">Views Terbanyak</option>
        <option value="posts">Utas Terbanyak</option>
      </select>
      <div class="relative w-full sm:w-64">
        <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input bind:value={search} placeholder="Cari nama atau brand..." class="pl-9 h-9" />
      </div>
    </div>
  </div>

  {#if loading}
    <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      {#each [1, 2, 3] as _}
        <Card.Root>
          <Card.Content class="p-5 space-y-3">
            <Skeleton class="h-5 w-2/3" />
            <Skeleton class="h-4 w-1/3" />
            <Skeleton class="h-16 w-full" />
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {:else if error}
    <Card.Root>
      <Card.Content class="p-6 text-center space-y-3">
        <p class="text-sm text-destructive">{error}</p>
        <Button variant="outline" onclick={loadCampaigns}>Coba lagi</Button>
      </Card.Content>
    </Card.Root>
  {:else if filtered.length === 0}
    <Card.Root>
      <Card.Content class="p-10 text-center space-y-3">
        <div class="mx-auto flex size-11 items-center justify-center rounded-full bg-muted">
          <FolderKanban class="size-5 text-muted-foreground" />
        </div>
        <div class="space-y-1">
          <p class="font-medium">
            {campaigns.length === 0 ? 'Belum ada campaign' : 'Tidak ada campaign yang cocok'}
          </p>
          <p class="text-sm text-muted-foreground max-w-md mx-auto">
            {campaigns.length === 0
              ? 'Buat campaign untuk mengelompokkan utas endorse yang sudah tayang maupun draf yang akan di-upload, lalu bagikan link laporannya ke agency.'
              : 'Coba kata kunci pencarian yang lain.'}
          </p>
        </div>
        {#if campaigns.length === 0}
          <Button onclick={openCreate}>
            <Plus class="size-4" />
            Buat Campaign Pertama
          </Button>
        {/if}
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
      {#each filtered as c (c.id)}
        <Card.Root class="group transition-colors hover:border-foreground/25">
          <a
            href={`/campaigns/${c.id}`}
            onclick={(e) => {
              e.preventDefault();
              router.navigate(`/campaigns/${c.id}`);
            }}
            class="block h-full"
          >
            <Card.Content class="p-5 flex flex-col justify-between h-full gap-4">
              <div class="space-y-2.5">
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0">
                    <h2 class="font-semibold text-base leading-snug truncate group-hover:underline">
                      {c.name}
                    </h2>
                    {#if c.client_name}
                      <p class="mt-0.5 flex items-center gap-1.5 text-xs text-muted-foreground truncate">
                        <Building2 class="size-3.5 shrink-0" />
                        <span>{c.client_name}</span>
                      </p>
                    {/if}
                  </div>
                  <ArrowUpRight class="size-4 shrink-0 text-muted-foreground transition-transform group-hover:translate-x-0.5 group-hover:-translate-y-0.5" />
                </div>

                {#if c.description}
                  <p class="text-xs text-muted-foreground line-clamp-2">{c.description}</p>
                {/if}

                <div class="flex flex-wrap items-center gap-1.5 pt-0.5">
                  <Badge variant={c.share_enabled ? 'default' : 'secondary'} class="gap-1 text-[11px]">
                    <Share2 class="size-3" />
                    {c.share_enabled ? 'Link Aktif' : 'Privat'}
                  </Badge>
                  {#if c.share_enabled && c.share_token}
                    <button
                      type="button"
                      onclick={(e) => copyQuickShare(c, e)}
                      class="inline-flex items-center gap-1 rounded-md border border-border px-1.5 py-0.5 text-[11px] text-muted-foreground hover:text-foreground hover:bg-muted/60 transition-colors"
                      title="Salin link laporan agency"
                    >
                      <Copy class="size-3" />
                      Salin
                    </button>
                  {/if}
                  {#if c.has_pin}
                    <Badge variant="outline" class="gap-1 text-[11px]">
                      <Lock class="size-3" />
                      PIN
                    </Badge>
                  {/if}
                  {#if c.share_enabled && c.share_include_drafts}
                    <Badge variant="outline" class="text-[11px]">Termasuk Draf</Badge>
                  {/if}
                </div>
              </div>

              <div class="space-y-2.5 border-t border-border pt-3">
                <div class="grid grid-cols-3 gap-2 text-center">
                  <div class="rounded-md bg-muted/50 px-2 py-1.5">
                    <div class="flex items-center justify-center gap-1 text-[11px] text-muted-foreground">
                      <FileText class="size-3" />
                      <span>Utas</span>
                    </div>
                    <p class="text-sm font-semibold tabular-nums">{formatNumber(c.summary.total_posts)}</p>
                  </div>
                  <div class="rounded-md bg-muted/50 px-2 py-1.5">
                    <div class="flex items-center justify-center gap-1 text-[11px] text-muted-foreground">
                      <Eye class="size-3" />
                      <span>Views</span>
                    </div>
                    <p class="text-sm font-semibold tabular-nums">{formatNumber(c.summary.views)}</p>
                  </div>
                  <div class="rounded-md bg-muted/50 px-2 py-1.5">
                    <div class="flex items-center justify-center gap-1 text-[11px] text-muted-foreground">
                      <Heart class="size-3" />
                      <span>Likes</span>
                    </div>
                    <p class="text-sm font-semibold tabular-nums">{formatNumber(c.summary.likes)}</p>
                  </div>
                </div>
                <div class="flex items-center justify-between text-[11px] text-muted-foreground">
                  <span>
                    {c.summary.published_count} terbit · {c.summary.scheduled_count} terjadwal · {c.summary.draft_count} draf
                  </span>
                  <span>{formatDateShort(c.updated_at, tz)}</span>
                </div>
              </div>
            </Card.Content>
          </a>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<Dialog.Root bind:open={createOpen}>
  <Dialog.Content class="sm:max-w-lg">
    <Dialog.Header>
      <Dialog.Title>Buat Campaign Baru</Dialog.Title>
      <Dialog.Description>
        Kelompokkan utas endorse atau tema tertentu untuk dipantau dan dibagikan ke agency.
      </Dialog.Description>
    </Dialog.Header>
    <form onsubmit={handleCreate} class="space-y-4">
      <div class="space-y-1.5">
        <Label for="camp-name">Nama Campaign *</Label>
        <Input id="camp-name" bind:value={formName} placeholder="Mis. Endorse Brand X — Des 2026" maxlength={120} required />
      </div>
      <div class="space-y-1.5">
        <Label for="camp-client">Brand / Agency (opsional)</Label>
        <Input id="camp-client" bind:value={formClient} placeholder="Mis. Brand X / Agency ABC" maxlength={120} />
      </div>
      <div class="space-y-1.5">
        <Label for="camp-desc">Catatan / Target Deliverable (opsional)</Label>
        <Textarea
          id="camp-desc"
          bind:value={formDesc}
          placeholder="Mis. Target 3 utas (1 teaser, 1 review, 1 Q&A). Periode 15–30 Des."
          rows={3}
        />
      </div>

      <div class="rounded-lg border border-border p-3.5 space-y-3 bg-muted/30">
        <div class="flex items-center justify-between gap-3">
          <div>
            <p class="text-sm font-medium">Aktifkan Link Share Agency</p>
            <p class="text-xs text-muted-foreground">Agency bisa membuka laporan read-only tanpa login.</p>
          </div>
          <Switch bind:checked={formShareEnabled} />
        </div>
        <div class="flex items-center justify-between gap-3">
          <div>
            <p class="text-sm font-medium">Sertakan Draf & Terjadwal di Link Share</p>
            <p class="text-xs text-muted-foreground">Berguna agar agency bisa lihat timeline & preview draf.</p>
          </div>
          <Switch bind:checked={formShareDrafts} />
        </div>
        <div class="space-y-1.5">
          <Label for="camp-pin">PIN Akses (opsional, 4–20 karakter)</Label>
          <Input
            id="camp-pin"
            bind:value={formPin}
            placeholder="Kosongkan jika link boleh dibuka tanpa PIN"
            maxlength={20}
          />
        </div>
      </div>

      <Dialog.Footer>
        <Button type="button" variant="outline" onclick={() => (createOpen = false)}>Batal</Button>
        <Button type="submit" disabled={creating}>
          {creating ? 'Menyimpan...' : 'Buat Campaign'}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>
