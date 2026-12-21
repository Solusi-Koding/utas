<script lang="ts">
  import { onMount } from 'svelte';
  import { toast } from 'svelte-sonner';
  import { fly, fade } from 'svelte/transition';
  import { Sparkles, Loader2, Plus, Trash2, PenLine, Check, Lightbulb, BookmarkPlus, RotateCcw, Search, X, Pencil, CheckSquare, Square } from '@lucide/svelte';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { timeAgo } from '$lib/format';
  import type { AiIdea, Idea, IdeasListResponse, PaginationMeta } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Label } from '$lib/components/ui/label';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Tabs from '$lib/components/ui/tabs';
  import Pagination from '$lib/components/Pagination.svelte';
  import ConfirmDialog from '$lib/components/ConfirmDialog.svelte';

  let topic = $state('');
  let facts = $state('');
  let count = $state(8);
  let generating = $state(false);
  let results = $state<(AiIdea & { picked: boolean })[]>([]);

  let saved = $state<Idea[]>([]);
  let loading = $state(true);
  let manual = $state('');
  let statusFilter = $state<'open' | 'used' | 'all'>('open');
  let angleFilter = $state('');
  let searchInput = $state('');
  let page = $state(1);
  let perPage = $state(30);
  let meta = $state<PaginationMeta>({ page: 1, per_page: 30, total: 0, last_page: 1 });
  let counts = $state<{ open: number; used: number }>({ open: 0, used: 0 });
  let angles = $state<string[]>([]);
  let pendingDeleteIdea = $state<Idea | null>(null);
  let deletingIdea = $state(false);
  let selectedIdeaIds = $state<number[]>([]);
  let bulkIdeaBusy = $state(false);
  let editingIdeaId = $state<number | null>(null);
  let editIdeaText = $state('');
  let editIdeaAngle = $state('');
  let savingIdeaEdit = $state(false);
  let debounceTimer: ReturnType<typeof setTimeout> | null = null;
  let activeController: AbortController | null = null;

  const pickedCount = $derived(results.filter((r) => r.picked).length);

  async function load() {
    activeController?.abort();
    const controller = new AbortController();
    activeController = controller;
    loading = true;
    try {
      const params = new URLSearchParams();
      if (statusFilter !== 'all') params.set('status', statusFilter);
      if (angleFilter) params.set('angle', angleFilter);
      if (searchInput.trim()) params.set('q', searchInput.trim());
      params.set('page', String(page));
      params.set('per_page', String(perPage));

      const res = await api.get<IdeasListResponse>(`/api/ideas?${params.toString()}`, controller.signal);
      saved = res.data;
      meta = res.meta;
      counts = res.counts;
      angles = res.angles ?? [];
    } catch (e) {
      if (e instanceof DOMException && e.name === 'AbortError') return;
      toast.error(e instanceof ApiError ? e.message : 'Gagal memuat ide.');
    } finally {
      if (activeController === controller) loading = false;
    }
  }

  function onSearchInput() {
    if (debounceTimer) clearTimeout(debounceTimer);
    debounceTimer = setTimeout(() => {
      page = 1;
      load();
    }, 300);
  }

  async function brainstorm() {
    if (!topic.trim()) {
      toast.error('Tulis dulu topiknya.');
      return;
    }
    generating = true;
    try {
      const res = await api.post<{ ideas: AiIdea[] }>('/api/ai/ideas', { topic, facts, count });
      results = res.ideas.map((i) => ({ ...i, picked: false }));
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'AI gagal brainstorm.');
    } finally {
      generating = false;
    }
  }

  async function save(items: { text: string; angle: string }[]) {
    if (items.length === 0) return;
    try {
      const res = await api.post<{ data: Idea[] }>('/api/ideas', { items });
      toast.success(`${res.data.length} ide disimpan.`);
      page = 1;
      await load();
      return true;
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal menyimpan ide.');
      return false;
    }
  }

  async function savePicked() {
    const picked = results.filter((r) => r.picked);
    if (await save(picked.map((r) => ({ text: r.hook, angle: r.angle })))) {
      results = results.filter((r) => !r.picked);
    }
  }

  async function addManual() {
    if (!manual.trim()) return;
    if (await save([{ text: manual.trim(), angle: '' }])) manual = '';
  }

  function startEditIdea(idea: Idea) {
    editingIdeaId = idea.id;
    editIdeaText = idea.text;
    editIdeaAngle = idea.angle || '';
  }

  async function saveIdeaEdit(idea: Idea) {
    if (!editIdeaText.trim()) return;
    savingIdeaEdit = true;
    try {
      const res = await api.put<{ idea: Idea }>(`/api/ideas/${idea.id}`, {
        text: editIdeaText.trim(),
        angle: editIdeaAngle.trim()
      });
      saved = saved.map((x) => (x.id === idea.id ? res.idea : x));
      editingIdeaId = null;
      toast.success('Ide diperbarui.');
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal memperbarui ide.');
    } finally {
      savingIdeaEdit = false;
    }
  }

  function toggleIdeaSelect(id: number) {
    if (selectedIdeaIds.includes(id)) {
      selectedIdeaIds = selectedIdeaIds.filter((x) => x !== id);
    } else {
      selectedIdeaIds = [...selectedIdeaIds, id];
    }
  }

  async function runBulkIdeas(action: 'delete' | 'mark_used' | 'mark_open') {
    if (selectedIdeaIds.length === 0) return;
    bulkIdeaBusy = true;
    try {
      const res = await api.post<{ affected: number }>('/api/ideas/bulk', {
        ids: selectedIdeaIds,
        action
      });
      const label = action === 'delete' ? 'dihapus' : action === 'mark_used' ? 'ditandai dipakai' : 'dibuka lagi';
      toast.success(`${res.affected} ide ${label}.`);
      selectedIdeaIds = [];
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Aksi massal gagal.');
    } finally {
      bulkIdeaBusy = false;
    }
  }

  async function confirmRemove() {
    const idea = pendingDeleteIdea;
    if (!idea) return;
    deletingIdea = true;
    try {
      await api.del(`/api/ideas/${idea.id}`);
      pendingDeleteIdea = null;
      toast.success('Ide dihapus.');
      await load();
    } catch {
      toast.error('Gagal menghapus.');
    } finally {
      deletingIdea = false;
    }
  }

  async function setUsed(idea: Idea, used: boolean) {
    try {
      await api.put<{ idea: Idea }>(`/api/ideas/${idea.id}`, { used });
      await load();
    } catch {
      toast.error('Gagal memperbarui.');
    }
  }

  async function write(idea: Idea, withAi = false) {
    await setUsed(idea, true);
    if (withAi) {
      const params = new URLSearchParams({ brief: idea.text });
      if (idea.angle) params.set('angle', idea.angle);
      router.navigate(`/posts/new?${params.toString()}`);
      return;
    }
    router.navigate(`/posts/new?hook=${encodeURIComponent(idea.text)}`);
  }

  onMount(() => {
    appSettings.load();
    load();
    return () => activeController?.abort();
  });
</script>

<div class="space-y-8">
  <div>
    <h1 class="text-2xl font-semibold tracking-tight">Bank ide</h1>
    <p class="text-sm text-muted-foreground mt-1">Kumpulkan hook pembuka, lalu jadikan utas saat siap.</p>
  </div>

  <section class="rounded-2xl border bg-card">
    <div class="grid gap-6 p-5 md:p-6 lg:grid-cols-[minmax(0,360px)_1fr]">
      <div class="space-y-4 lg:border-r lg:border-border lg:pr-6">
        <div class="flex items-center justify-between">
          <div class="flex items-center gap-2 font-semibold">
            <span class="size-8 rounded-lg bg-zinc-950 text-brand flex items-center justify-center"><Sparkles class="size-4" aria-hidden="true" /></span>
            Brainstorm hook
          </div>
          <span class="kbd-hint hidden sm:inline-block">⌘+Enter</span>
        </div>
        <div class="space-y-1.5">
          <Label for="topic">Topik</Label>
          <Textarea
            id="topic"
            bind:value={topic}
            rows={3}
            placeholder="Misal: kerja remote pakai Mac mini dari HP"
            onkeydown={(e: KeyboardEvent) => {
              if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
                e.preventDefault();
                brainstorm();
              }
            }}
          />
        </div>
        <div class="space-y-1.5">
          <Label for="facts">Fakta pendukung (opsional)</Label>
          <Textarea
            id="facts"
            bind:value={facts}
            rows={3}
            placeholder="Angka, pengalaman, hal yang benar-benar terjadi"
            onkeydown={(e: KeyboardEvent) => {
              if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
                e.preventDefault();
                brainstorm();
              }
            }}
          />
        </div>
        <div class="flex items-end gap-3">
          <div class="space-y-1.5 w-24">
            <Label for="count">Jumlah</Label>
            <Input id="count" type="number" min={3} max={12} bind:value={count} />
          </div>
          <Button class="flex-1" onclick={brainstorm} disabled={generating || !appSettings.openaiConfigured}>
            {#if generating}<Loader2 class="size-4 animate-spin" /> Memikirkan...{:else}<Sparkles class="size-4" /> Cari ide{/if}
          </Button>
        </div>
        {#if appSettings.loaded && !appSettings.openaiConfigured}
          <p class="text-xs text-muted-foreground">Isi OpenAI API key di Pengaturan untuk memakai brainstorm.</p>
        {/if}
      </div>

      <div class="min-w-0">
        {#if generating}
          <div class="grid gap-3 sm:grid-cols-2">
            {#each Array(Math.min(count, 6)) as _, i (i)}
              <Skeleton class="h-28 rounded-xl" />
            {/each}
          </div>
        {:else if results.length > 0}
          <div class="flex flex-wrap items-center justify-between mb-3 gap-2">
            <p class="text-sm text-muted-foreground">Pilih hook untuk disimpan ({pickedCount}/{results.length})</p>
            <div class="flex flex-wrap gap-2">
              <Button size="sm" variant="ghost" onclick={() => (results = [])}>
                Bersihkan
              </Button>
              <Button size="sm" variant="ghost" onclick={() => results.forEach((r) => (r.picked = !results.every((x) => x.picked)))}>
                {results.every((r) => r.picked) ? 'Batal pilih' : 'Pilih semua'}
              </Button>
              <Button size="sm" onclick={savePicked} disabled={pickedCount === 0}>
                <BookmarkPlus class="size-4" aria-hidden="true" /> Simpan {pickedCount || ''}
              </Button>
            </div>
          </div>
          <div class="grid gap-3 sm:grid-cols-2">
            {#each results as r, i (r.hook)}
              <button
                type="button"
                in:fly={{ y: 12, delay: i * 50, duration: 260 }}
                onclick={() => (r.picked = !r.picked)}
                class="group relative text-left rounded-xl border p-4 transition-all hover:-translate-y-0.5 hover:shadow-md {r.picked ? 'border-brand ring-2 ring-brand/40 bg-brand/5' : 'bg-background'}"
              >
                <span class="absolute top-3 right-3 size-5 rounded-full border flex items-center justify-center {r.picked ? 'bg-brand border-brand text-zinc-950' : 'bg-background'}">
                  {#if r.picked}<Check class="size-3" />{/if}
                </span>
                {#if r.angle}<span class="inline-block text-[11px] font-medium px-2 py-0.5 rounded-full bg-muted mb-2">{r.angle}</span>{/if}
                <p class="text-sm leading-relaxed pr-6 whitespace-pre-line">{r.hook}</p>
              </button>
            {/each}
          </div>
        {:else}
          <div class="h-full min-h-48 rounded-xl border border-dashed flex flex-col items-center justify-center text-center p-6 gap-2">
            <Lightbulb class="size-8 text-brand" />
            <p class="text-sm font-medium">Hasil brainstorm muncul di sini</p>
            <p class="text-xs text-muted-foreground max-w-xs">Tiap ide pakai sudut berbeda: momen pribadi, angka, kesalahan, pertanyaan.</p>
          </div>
        {/if}
      </div>
    </div>
  </section>

  <section class="space-y-4">
    <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex items-center gap-3 flex-wrap">
        <h2 class="font-semibold">Ide tersimpan</h2>
        <Tabs.Root
          value={statusFilter}
          onValueChange={(v) => {
            statusFilter = v as 'open' | 'used' | 'all';
            page = 1;
            load();
          }}
        >
          <Tabs.List>
            <Tabs.Trigger value="open" class="text-xs px-2.5">Belum dipakai ({counts.open})</Tabs.Trigger>
            <Tabs.Trigger value="used" class="text-xs px-2.5">Sudah dipakai ({counts.used})</Tabs.Trigger>
            <Tabs.Trigger value="all" class="text-xs px-2.5">Semua</Tabs.Trigger>
          </Tabs.List>
        </Tabs.Root>
      </div>
      <form class="flex gap-2 sm:w-80" onsubmit={(e) => { e.preventDefault(); addManual(); }}>
        <Input bind:value={manual} placeholder="Catat ide cepat..." />
        <Button type="submit" variant="outline" size="icon" aria-label="Tambah ide"><Plus class="size-4" /></Button>
      </form>
    </div>

    <div class="flex flex-col gap-2 sm:flex-row sm:items-center">
      <div class="relative flex-1 sm:max-w-xs">
        <Search class="size-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" aria-hidden="true" />
        <Input
          type="search"
          placeholder="Cari ide atau sudut..."
          bind:value={searchInput}
          oninput={onSearchInput}
          class="pl-9 pr-8 h-9"
          aria-label="Cari ide"
        />
        {#if searchInput}
          <button
            type="button"
            onclick={() => { searchInput = ''; page = 1; load(); }}
            class="absolute right-2 top-1/2 -translate-y-1/2 size-5 rounded flex items-center justify-center text-muted-foreground hover:text-foreground"
            aria-label="Hapus pencarian"
          >
            <X class="size-3.5" aria-hidden="true" />
          </button>
        {/if}
      </div>
      {#if angles.length > 0}
        <select
          class="h-9 rounded-md border border-input bg-background px-2.5 text-sm text-foreground"
          value={angleFilter}
          onchange={(e) => { angleFilter = (e.currentTarget as HTMLSelectElement).value; page = 1; load(); }}
          aria-label="Filter sudut ide"
        >
          <option value="">Semua sudut</option>
          {#each angles as ang (ang)}
            <option value={ang}>{ang}</option>
          {/each}
        </select>
      {/if}
    </div>

    {#if loading}
      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {#each [1, 2, 3] as i (i)}<Skeleton class="h-32 rounded-xl" />{/each}
      </div>
    {:else if saved.length === 0}
      <p class="text-sm text-muted-foreground rounded-xl border border-dashed p-6 text-center">
        {searchInput.trim() || angleFilter ? 'Tidak ada ide yang cocok dengan filter.' : 'Belum ada ide tersimpan di tab ini.'}
      </p>
    {:else}
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border/70 bg-muted/30 px-3 py-2 text-xs">
        <button
          type="button"
          onclick={() => {
            if (selectedIdeaIds.length === saved.length) selectedIdeaIds = [];
            else selectedIdeaIds = saved.map((x) => x.id);
          }}
          class="inline-flex items-center gap-2 font-medium text-muted-foreground hover:text-foreground"
        >
          {#if selectedIdeaIds.length > 0 && selectedIdeaIds.length === saved.length}
            <CheckSquare class="size-4 text-foreground" />
          {:else}
            <Square class="size-4" />
          {/if}
          <span>{selectedIdeaIds.length > 0 ? `${selectedIdeaIds.length} ide dipilih` : 'Pilih semua di halaman ini'}</span>
        </button>
        {#if selectedIdeaIds.length > 0}
          <div class="flex flex-wrap items-center gap-1.5">
            <Button size="sm" variant="outline" class="h-7 text-xs" disabled={bulkIdeaBusy} onclick={() => runBulkIdeas('mark_used')}>
              Tandai dipakai
            </Button>
            <Button size="sm" variant="outline" class="h-7 text-xs" disabled={bulkIdeaBusy} onclick={() => runBulkIdeas('mark_open')}>
              Buka lagi
            </Button>
            <Button size="sm" variant="destructive" class="h-7 text-xs" disabled={bulkIdeaBusy} onclick={() => runBulkIdeas('delete')}>
              Hapus ({selectedIdeaIds.length})
            </Button>
          </div>
        {/if}
      </div>

      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
        {#each saved as idea (idea.id)}
          {@const checked = selectedIdeaIds.includes(idea.id)}
          <article transition:fade={{ duration: 150 }} class="rounded-xl border bg-card p-4 flex flex-col gap-3 transition-colors {checked ? 'border-primary ring-1 ring-primary/30' : 'hover:border-foreground/25'}">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-2 min-w-0">
                <button type="button" onclick={() => toggleIdeaSelect(idea.id)} class="text-muted-foreground hover:text-foreground shrink-0" aria-label="Pilih ide">
                  {#if checked}
                    <CheckSquare class="size-4 text-foreground" />
                  {:else}
                    <Square class="size-4" />
                  {/if}
                </button>
                {#if idea.angle}
                  <span class="text-[11px] font-medium px-2 py-0.5 rounded-md bg-brand/20 text-foreground truncate">{idea.angle}</span>
                {/if}
              </div>
              {#if idea.used_at}
                <span class="inline-flex items-center gap-1 text-[11px] text-emerald-600 dark:text-emerald-400 shrink-0">
                  <Check class="size-3" /> Dipakai
                </span>
              {/if}
            </div>

            {#if editingIdeaId === idea.id}
              <div class="space-y-2 flex-1">
                <Input bind:value={editIdeaAngle} placeholder="Sudut (opsional)" class="h-8 text-xs" />
                <Textarea bind:value={editIdeaText} rows={3} class="text-sm" />
                <div class="flex items-center justify-end gap-1.5">
                  <Button size="sm" variant="ghost" class="h-7 text-xs" onclick={() => (editingIdeaId = null)}>Batal</Button>
                  <Button size="sm" class="h-7 text-xs" disabled={savingIdeaEdit || !editIdeaText.trim()} onclick={() => saveIdeaEdit(idea)}>
                    {savingIdeaEdit ? 'Menyimpan...' : 'Simpan'}
                  </Button>
                </div>
              </div>
            {:else}
              <p class="text-sm leading-relaxed whitespace-pre-line flex-1">{idea.text}</p>
            {/if}

            <div class="pt-2.5 border-t border-border/60 flex flex-wrap items-center gap-1.5">
              <span class="text-xs text-muted-foreground mr-auto">{timeAgo(idea.created_at)}</span>
              {#if idea.used_at}
                <Button size="sm" variant="ghost" onclick={() => setUsed(idea, false)} title="Kembalikan ke belum dipakai" aria-label="Kembalikan">
                  <RotateCcw class="size-3.5" aria-hidden="true" />
                </Button>
              {/if}
              <Button size="sm" variant="ghost" class="text-muted-foreground hover:text-foreground" onclick={() => startEditIdea(idea)} aria-label="Edit ide" title="Edit ide">
                <Pencil class="size-3.5" aria-hidden="true" />
              </Button>
              <Button size="sm" variant="ghost" class="text-muted-foreground hover:text-destructive" onclick={() => (pendingDeleteIdea = idea)} aria-label="Hapus ide">
                <Trash2 class="size-3.5" aria-hidden="true" />
              </Button>
              <Button size="sm" variant="outline" onclick={() => write(idea, false)} title="Jadikan hook pertama">
                <PenLine class="size-3.5" aria-hidden="true" /> Tulis
              </Button>
              <Button size="sm" onclick={() => write(idea, true)} title="Kembangkan menjadi utas dengan AI">
                <Sparkles class="size-3.5" aria-hidden="true" /> AI Utas
              </Button>
            </div>
          </article>
        {/each}
      </div>

      <Pagination
        {meta}
        itemLabel="ide"
        perPageOptions={[30, 60]}
        onPageChange={(p) => { page = p; load(); }}
        onPerPageChange={(pp) => { perPage = pp; page = 1; load(); }}
      />
    {/if}
  </section>
</div>

<ConfirmDialog
  bind:open={() => pendingDeleteIdea !== null, (v) => { if (!v) pendingDeleteIdea = null; }}
  title="Hapus ide?"
  description={pendingDeleteIdea
    ? `Ide "${pendingDeleteIdea.text.length > 80 ? pendingDeleteIdea.text.slice(0, 80) + '…' : pendingDeleteIdea.text}" akan dihapus permanen.`
    : ''}
  confirmLabel="Hapus"
  busyLabel="Menghapus..."
  busy={deletingIdea}
  onconfirm={confirmRemove}
/>
