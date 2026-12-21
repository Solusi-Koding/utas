<script lang="ts">
  import { onMount } from 'svelte';
  import { toast } from 'svelte-sonner';
  import {
    Images,
    Upload,
    Trash2,
    Sparkles,
    Loader2,
    CheckCircle2,
    PenLine
  } from '@lucide/svelte';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { workspace } from '$lib/workspace.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import type { Media, MediaListResponse, PaginationMeta } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Tabs from '$lib/components/ui/tabs';
  import Pagination from '$lib/components/Pagination.svelte';
  import ConfirmDialog from '$lib/components/ConfirmDialog.svelte';

  let kind = $state<'all' | 'upload' | 'composed' | 'ai'>('all');
  let unusedOnly = $state(false);
  let page = $state(1);
  let items = $state<Media[]>([]);
  let meta = $state<PaginationMeta>({ page: 1, per_page: 24, total: 0, last_page: 1 });
  let unusedCount = $state(0);
  let loading = $state(true);
  let uploading = $state(false);
  let cleaning = $state(false);
  let cleanupConfirmOpen = $state(false);
  let pendingDelete = $state<Media | null>(null);
  let deleteDialogOpen = $state(false);
  let deleting = $state(false);
  let fileInput: HTMLInputElement | null = $state(null);

  const kindLabel: Record<string, string> = {
    upload: 'Unggahan',
    composed: 'Komposer',
    ai: 'Gambar AI'
  };

  async function load() {
    loading = true;
    try {
      const params = new URLSearchParams({ page: String(page), per_page: '24' });
      if (kind !== 'all') params.set('kind', kind);
      if (unusedOnly) params.set('unused', 'true');
      const res = await api.get<MediaListResponse>(`/api/media?${params.toString()}`);
      items = res.data;
      meta = res.meta;
      unusedCount = res.unused_count ?? 0;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal memuat pustaka media.');
    } finally {
      loading = false;
    }
  }

  async function handleUpload(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    if (!input.files?.length) return;
    uploading = true;
    try {
      for (const file of Array.from(input.files)) {
        const fd = new FormData();
        fd.append('file', file);
        const res = await api.postForm<{ media: Media }>('/api/media', fd);
        workspace.rememberMedia(res.media);
      }
      toast.success('Gambar diunggah.');
      page = 1;
      await load();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengunggah gambar.');
    } finally {
      uploading = false;
      input.value = '';
    }
  }

  async function confirmDelete() {
    if (!pendingDelete) return;
    deleting = true;
    try {
      await api.del(`/api/media/${pendingDelete.id}`);
      toast.success('Media dihapus.');
      pendingDelete = null;
      deleteDialogOpen = false;
      await load();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus media.');
    } finally {
      deleting = false;
    }
  }

  async function cleanupAllUnused() {
    cleaning = true;
    try {
      const deleted = await workspace.cleanupUnusedMedia();
      cleanupConfirmOpen = false;
      toast.success(`${deleted} media tidak terpakai dihapus.`);
      page = 1;
      await load();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membersihkan media.');
    } finally {
      cleaning = false;
    }
  }

  function useInNewPost(m: Media) {
    workspace.editorDraft = {
      key: 'new',
      title: '',
      topicTag: appSettings.defaultTopicTag,
      items: [{ localId: crypto.randomUUID(), text: '', media: [m] }]
    };
    router.navigate('/posts/new');
  }

  onMount(() => {
    load();
  });
</script>

<div class="space-y-6">
  <div class="flex flex-wrap items-center justify-between gap-3">
    <div>
      <h1 class="text-2xl font-bold tracking-tight">Pustaka media</h1>
      <p class="text-sm text-muted-foreground">Kelola screenshot unggahan, kartu komposer, dan gambar AI.</p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <input
        bind:this={fileInput}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        multiple
        class="hidden"
        onchange={handleUpload}
      />
      {#if unusedCount > 0}
        <Button variant="outline" size="sm" onclick={() => (cleanupConfirmOpen = true)} class="gap-1.5">
          <Sparkles class="size-4" aria-hidden="true" />
          Bersihkan ({unusedCount})
        </Button>
      {/if}
      <Button size="sm" disabled={uploading} onclick={() => fileInput?.click()} class="gap-1.5">
        {#if uploading}
          <Loader2 class="size-4 animate-spin" aria-hidden="true" />
        {:else}
          <Upload class="size-4" aria-hidden="true" />
        {/if}
        Unggah gambar
      </Button>
    </div>
  </div>

  <div class="flex flex-wrap items-center justify-between gap-3">
    <Tabs.Root
      value={kind}
      onValueChange={(v) => {
        kind = v as typeof kind;
        page = 1;
        load();
      }}
    >
      <Tabs.List>
        <Tabs.Trigger value="all">Semua</Tabs.Trigger>
        <Tabs.Trigger value="upload">Unggahan</Tabs.Trigger>
        <Tabs.Trigger value="composed">Komposer</Tabs.Trigger>
        <Tabs.Trigger value="ai">Gambar AI</Tabs.Trigger>
      </Tabs.List>
    </Tabs.Root>

    <button
      type="button"
      onclick={() => {
        unusedOnly = !unusedOnly;
        page = 1;
        load();
      }}
      class="inline-flex items-center gap-1.5 rounded-full border px-3 py-1.5 text-xs font-medium transition-colors {unusedOnly
        ? 'border-primary bg-primary text-primary-foreground'
        : 'border-border bg-background text-muted-foreground hover:text-foreground'}"
    >
      Hanya yang belum dipakai ({unusedCount})
    </button>
  </div>

  {#if loading}
    <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-3">
      {#each Array(12) as _}
        <Skeleton class="aspect-square w-full rounded-xl" />
      {/each}
    </div>
  {:else if items.length === 0}
    <div class="rounded-xl border border-dashed border-border py-14 text-center space-y-3">
      <Images class="size-8 mx-auto text-muted-foreground" aria-hidden="true" />
      <p class="text-sm text-muted-foreground">Belum ada media pada filter ini.</p>
    </div>
  {:else}
    <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6 gap-3">
      {#each items as m (m.id)}
        <div class="group relative rounded-xl border border-border bg-card overflow-hidden flex flex-col">
          <div class="aspect-square bg-muted overflow-hidden relative">
            <img src={m.url} alt="" class="size-full object-cover" loading="lazy" />
            <div class="absolute top-1.5 left-1.5 flex items-center gap-1">
              <Badge variant="secondary" class="text-[10px] px-1.5 py-0.5 bg-background/85 backdrop-blur">
                {kindLabel[m.kind] ?? m.kind}
              </Badge>
            </div>
            {#if m.in_use}
              <span
                class="absolute top-1.5 right-1.5 inline-flex items-center gap-1 rounded-full bg-emerald-600/90 text-white px-1.5 py-0.5 text-[10px] font-medium"
                title="Sedang dipakai di utas"
              >
                <CheckCircle2 class="size-2.5" />
                Dipakai
              </span>
            {/if}
          </div>
          <div class="p-2 flex items-center justify-between gap-1 text-[11px] text-muted-foreground">
            <span class="tabular-nums">{m.width}×{m.height}</span>
            <div class="flex items-center gap-1">
              <button
                type="button"
                onclick={() => useInNewPost(m)}
                class="p-1 rounded hover:bg-muted text-foreground"
                title="Pakai di utas baru"
                aria-label="Pakai di utas baru"
              >
                <PenLine class="size-3.5" />
              </button>
              <button
                type="button"
                onclick={() => {
                  pendingDelete = m;
                  deleteDialogOpen = true;
                }}
                class="p-1 rounded hover:bg-destructive/10 text-destructive"
                title="Hapus media"
                aria-label="Hapus media"
              >
                <Trash2 class="size-3.5" />
              </button>
            </div>
          </div>
        </div>
      {/each}
    </div>

    <Pagination
      {meta}
      itemLabel="media"
      onPageChange={(p) => {
        page = p;
        load();
      }}
    />
  {/if}
</div>

<ConfirmDialog
  bind:open={cleanupConfirmOpen}
  title="Bersihkan media tidak terpakai?"
  description={`Hapus ${unusedCount} gambar yang belum terpasang di utas mana pun.`}
  confirmLabel="Bersihkan"
  busy={cleaning}
  onconfirm={cleanupAllUnused}
/>

<ConfirmDialog
  bind:open={deleteDialogOpen}
  title="Hapus gambar ini?"
  description={pendingDelete?.in_use
    ? 'Gambar ini sedang terpasang di sebuah utas. Menghapusnya akan menghilangkan gambar dari draf.'
    : 'Gambar yang dihapus tidak bisa dikembalikan.'}
  confirmLabel="Hapus"
  busy={deleting}
  onconfirm={confirmDelete}
/>
