<script lang="ts">
  import { onMount } from 'svelte';
  import { toast } from 'svelte-sonner';
  import {
    RefreshCw,
    Sparkles,
    Send,
    Check,
    ExternalLink,
    MessagesSquare,
    CornerDownRight,
    Loader2,
    Undo2,
    Search,
    X,
    CheckCheck
  } from '@lucide/svelte';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { inbox } from '$lib/inbox.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { timeAgo, initials } from '$lib/format';
  import type { PaginationMeta, Reply, RepliesResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Tabs from '$lib/components/ui/tabs';
  import Pagination from '$lib/components/Pagination.svelte';
  import ConfirmDialog from '$lib/components/ConfirmDialog.svelte';

  type Draft = { text: string; suggestions: string[]; suggesting: boolean; sending: boolean };

  let status = $state<'open' | 'answered' | 'all'>('open');
  let postFilter = $state<string>('');
  let searchInput = $state('');
  let page = $state(1);
  let perPage = $state(20);
  let rows = $state<Reply[]>([]);
  let replyPosts = $state<{ id: number; title: string }[]>([]);
  let meta = $state<PaginationMeta>({ page: 1, per_page: 20, total: 0, last_page: 1 });
  let loading = $state(true);
  let refreshing = $state(false);
  let markingAll = $state(false);
  let markAllConfirmOpen = $state(false);
  let drafts = $state<Record<number, Draft>>({});
  let debounceTimer: ReturnType<typeof setTimeout> | null = null;
  let activeController: AbortController | null = null;

  const connected = $derived(appSettings.data?.threads.connected ?? false);
  const replyTemplates = $derived(appSettings.data?.reply_templates ?? []);

  function draft(id: number): Draft {
    return drafts[id];
  }

  function ensureDrafts(list: Reply[]) {
    for (const r of list) {
      if (!drafts[r.id]) drafts[r.id] = { text: '', suggestions: [], suggesting: false, sending: false };
    }
  }

  async function load() {
    activeController?.abort();
    const controller = new AbortController();
    activeController = controller;
    loading = true;
    try {
      const params = new URLSearchParams({ status, page: String(page), per_page: String(perPage) });
      if (postFilter) params.set('post_id', postFilter);
      if (searchInput.trim()) params.set('q', searchInput.trim());
      const res = await api.get<RepliesResponse>(`/api/replies?${params.toString()}`, controller.signal);
      ensureDrafts(res.data);
      rows = res.data;
      inbox.open = res.open;
      if (res.meta) meta = res.meta;
      if (res.posts) replyPosts = res.posts;
    } catch (e) {
      if (e instanceof DOMException && e.name === 'AbortError') return;
      toast.error(e instanceof ApiError ? e.message : 'Gagal memuat balasan.');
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

  async function markAllDone() {
    markingAll = true;
    try {
      const body: { post_id?: number } = {};
      if (postFilter) body.post_id = Number(postFilter);
      const res = await api.post<{ marked: number }>('/api/replies/bulk-done', body);
      markAllConfirmOpen = false;
      toast.success(`${res.marked} balasan ditandai beres.`);
      page = 1;
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal menandai semua.');
    } finally {
      markingAll = false;
    }
  }

  async function refresh() {
    refreshing = true;
    try {
      const res = await api.post<{ added: number }>('/api/replies/refresh');
      toast.success(res.added > 0 ? `${res.added} balasan baru masuk.` : 'Belum ada balasan baru.');
      await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal mengambil balasan.');
    } finally {
      refreshing = false;
    }
  }

  async function suggest(r: Reply) {
    const d = draft(r.id);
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
    const d = draft(r.id);
    if (!d.text.trim()) return;
    d.sending = true;
    try {
      await api.post(`/api/replies/${r.id}/answer`, { text: d.text.trim() });
      toast.success(`Terkirim ke @${r.username}.`);
      rows = rows.filter((x) => x.id !== r.id || status !== 'open');
      inbox.open = Math.max(0, inbox.open - 1);
      if (status !== 'open') await load();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal mengirim balasan.');
    } finally {
      d.sending = false;
    }
  }

  async function markDone(r: Reply, done: boolean) {
    try {
      await api.post(`/api/replies/${r.id}/done`, { done });
      if (status === 'open' && done) {
        rows = rows.filter((x) => x.id !== r.id);
        inbox.open = Math.max(0, inbox.open - 1);
      } else {
        await load();
      }
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Gagal memperbarui.');
    }
  }

  function isFresh(iso: string) {
    return Date.now() - new Date(iso).getTime() < 60 * 60 * 1000;
  }

  async function syncRepliesInBackground() {
    try {
      const res = await api.post<{ updated: boolean }>('/api/sync/context', { context: 'replies' });
      if (res?.updated) {
        await load();
      }
    } catch {
      // silent background sync
    }
  }

  onMount(() => {
    appSettings.load();
    load().then(() => syncRepliesInBackground());
    return () => activeController?.abort();
  });
</script>

<div class="space-y-6">
  <div class="flex flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Balasan</h1>
      <p class="text-sm text-muted-foreground mt-1">Jawab pembaca selagi hangat. Satu jam pertama paling berpengaruh.</p>
    </div>
    <div class="flex flex-wrap items-center gap-2">
      <Tabs.Root bind:value={status} onValueChange={() => { page = 1; load(); }}>
        <Tabs.List>
          <Tabs.Trigger value="open">Belum dijawab</Tabs.Trigger>
          <Tabs.Trigger value="answered">Dijawab</Tabs.Trigger>
          <Tabs.Trigger value="all">Semua</Tabs.Trigger>
        </Tabs.List>
      </Tabs.Root>
      <Button variant="outline" size="icon" onclick={refresh} disabled={refreshing || !connected} aria-label="Ambil balasan baru" title="Ambil balasan baru">
        <RefreshCw class="size-4 {refreshing ? 'animate-spin' : ''}" />
      </Button>
    </div>
  </div>

  <div class="flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between">
    <div class="flex flex-wrap items-center gap-2 flex-1">
      <div class="relative flex-1 sm:max-w-xs">
        <Search class="size-4 text-muted-foreground absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none" aria-hidden="true" />
        <Input
          type="search"
          placeholder="Cari @username atau isi balasan..."
          bind:value={searchInput}
          oninput={onSearchInput}
          class="pl-9 pr-8 h-9"
          aria-label="Cari balasan"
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
      {#if replyPosts.length > 0}
        <select
          class="h-9 max-w-full sm:max-w-64 rounded-md border border-input bg-background px-2.5 text-sm text-foreground truncate"
          value={postFilter}
          onchange={(e) => { postFilter = (e.currentTarget as HTMLSelectElement).value; page = 1; load(); }}
          aria-label="Filter berdasarkan utas"
        >
          <option value="">Semua utas</option>
          {#each replyPosts as rp (rp.id)}
            <option value={String(rp.id)}>{rp.title || `Utas #${rp.id}`}</option>
          {/each}
        </select>
      {/if}
    </div>
    {#if status === 'open' && rows.length > 0}
      <Button variant="outline" size="sm" class="gap-1.5 self-start sm:self-auto" onclick={() => (markAllConfirmOpen = true)} disabled={markingAll}>
        {#if markingAll}<Loader2 class="size-3.5 animate-spin" />{:else}<CheckCheck class="size-3.5" />{/if}
        Tandai semua beres
      </Button>
    {/if}
  </div>

  {#if appSettings.loaded && !connected}
    <div class="rounded-xl border border-dashed p-6 text-center space-y-3">
      <p class="font-medium">Hubungkan akun Threads dulu</p>
      <p class="text-sm text-muted-foreground">Balasan diambil otomatis tiap 10 menit setelah token terpasang. Token butuh izin <code class="text-xs">threads_read_replies</code> dan <code class="text-xs">threads_manage_replies</code>.</p>
      <Button href="/settings" onclick={(e: MouseEvent) => { e.preventDefault(); router.navigate('/settings'); }}>Buka Pengaturan</Button>
    </div>
  {/if}

  {#if loading}
    <div class="space-y-3">
      {#each [1, 2, 3] as i (i)}
        <Skeleton class="h-36 w-full rounded-xl" />
      {/each}
    </div>
  {:else if rows.length === 0}
    <div class="rounded-xl border bg-card p-10 text-center space-y-3">
      <div class="mx-auto size-12 rounded-full bg-brand/15 text-foreground flex items-center justify-center">
        <MessagesSquare class="size-6" />
      </div>
      <p class="font-medium">{status === 'open' ? 'Semua balasan sudah beres' : 'Belum ada balasan di sini'}</p>
      <p class="text-sm text-muted-foreground">Balasan baru dari utas 3 hari terakhir masuk otomatis.</p>
    </div>
  {:else}
    <ul class="space-y-3">
      {#each rows as r (r.id)}
        {@const d = drafts[r.id]}
        <li class="rounded-xl border bg-card overflow-hidden {isFresh(r.replied_at) && !r.answered_at ? 'border-brand/60' : ''}">
          <div class="px-4 pt-3 pb-2 text-xs text-muted-foreground flex items-center gap-1.5 border-b bg-muted/30">
            <CornerDownRight class="size-3.5 shrink-0" />
            <span class="truncate">Membalas: <span class="text-foreground/80">{r.post_text || r.post_title}</span></span>
          </div>
          <div class="p-4 space-y-3">
            <div class="flex items-start gap-3">
              <div class="size-9 shrink-0 rounded-full bg-gradient-to-br from-amber-300 to-rose-400 text-zinc-950 text-xs font-semibold flex items-center justify-center">
                {initials(r.username)}
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2 flex-wrap">
                  <span class="font-semibold text-sm">@{r.username}</span>
                  <span class="text-xs text-muted-foreground">{timeAgo(r.replied_at)}</span>
                  {#if isFresh(r.replied_at) && !r.answered_at}
                    <span class="text-[11px] px-1.5 py-0.5 rounded-full bg-brand/25 font-medium">Masih hangat</span>
                  {/if}
                  {#if r.permalink}
                    <a href={r.permalink} target="_blank" rel="noopener" class="ml-auto text-muted-foreground hover:text-foreground" aria-label="Buka di Threads"><ExternalLink class="size-3.5" /></a>
                  {/if}
                </div>
                <p class="text-sm mt-1 whitespace-pre-line break-words">{r.text}</p>
              </div>
            </div>

            {#if r.answered_at}
              <div class="ml-12 rounded-lg bg-emerald-500/10 border border-emerald-500/25 px-3 py-2 text-sm">
                <span class="text-xs font-medium text-emerald-700 dark:text-emerald-300">Jawaban Anda · {timeAgo(r.answered_at)}</span>
                <p class="mt-0.5 whitespace-pre-line">{r.answer_text}</p>
              </div>
            {:else if d}
              <div class="sm:ml-12 space-y-2">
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
                {#if replyTemplates.length > 0}
                  <div class="flex flex-wrap items-center gap-1.5">
                    <span class="text-[11px] text-muted-foreground">Template:</span>
                    {#each replyTemplates as tpl (tpl.id)}
                      <button
                        type="button"
                        onclick={() => (d.text = tpl.text)}
                        class="rounded-full border border-border bg-muted/40 px-2.5 py-0.5 text-[11px] hover:border-brand hover:bg-brand/10 transition-colors"
                      >
                        {tpl.label}
                      </button>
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
          </div>
        </li>
      {/each}
    </ul>

    <Pagination
      {meta}
      itemLabel="balasan"
      onPageChange={(p) => { page = p; load(); }}
      onPerPageChange={(pp) => { perPage = pp; page = 1; load(); }}
    />
  {/if}
</div>

<ConfirmDialog
  bind:open={markAllConfirmOpen}
  title="Tandai semua balasan beres?"
  description={postFilter
    ? 'Semua balasan terbuka pada utas yang dipilih akan ditandai beres.'
    : 'Semua balasan terbuka di kotak masuk akan ditandai beres sekaligus.'}
  confirmLabel="Tandai beres"
  busyLabel="Memproses..."
  variant="default"
  busy={markingAll}
  onconfirm={markAllDone}
/>
