<script lang="ts">
  import { onMount } from 'svelte';
  import {
    Loader2,
    RefreshCw,
    CheckCircle2,
    AlertCircle,
    Clock,
    X,
    Plus,
    ChevronDown,
    Trash2,
    KeyRound,
    Eye,
    EyeOff,
    Plug,
    PenLine,
    CalendarClock,
    Shield,
    Save
  } from '@lucide/svelte';
  import { router } from '$lib/router.svelte';
  import * as Dialog from '$lib/components/ui/dialog';
  import * as Tabs from '$lib/components/ui/tabs';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { auth } from '$lib/auth.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { formatDateTime } from '$lib/format';
  import type { ReplyTemplate, SettingsResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Label } from '$lib/components/ui/label';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Card from '$lib/components/ui/card';

  const timezoneOptions = [
    'Asia/Jakarta',
    'Asia/Makassar',
    'Asia/Jayapura',
    'Asia/Singapore',
    'UTC'
  ];

  let loading = $state(true);
  let error = $state<string | null>(null);
  let settings = $state<SettingsResponse | null>(null);

  let threadsToken = $state('');
  let openaiKey = $state('');
  let openaiModel = $state('gpt-5');
  let writingStyle = $state('');
  let defaultTopicTag = $state('');
  let ctaSnippet = $state('');
  let replyTemplates = $state<ReplyTemplate[]>([]);
  let newTplLabel = $state('');
  let newTplText = $state('');
  let timezone = $state('Asia/Jakarta');

  let saving = $state(false);
  let testingThreads = $state(false);
  let refreshingThreads = $state(false);
  let testingOpenai = $state(false);

  // Password form
  let currentPassword = $state('');
  let newPassword = $state('');
  let confirmPassword = $state('');
  let savingPassword = $state(false);
  let pwErrors = $state<Record<string, string[]>>({});

  let queueSlots = $state<string[]>([]);
  let newSlot = $state('09:00');
  let savingSlots = $state(false);
  let syncingNow = $state(false);
  let guideOpen = $state(false);
  let deleteOpen = $state(false);
  let deleteConfirm = $state('');
  let deleting = $state(false);

  let activeTab = $state<'integrations' | 'writing' | 'schedule' | 'account'>('integrations');
  let showThreadsToken = $state(false);
  let showOpenaiKey = $state(false);

  const settingsDirty = $derived.by(() => {
    if (!settings) return false;
    return (
      threadsToken.trim() !== '' ||
      openaiKey.trim() !== '' ||
      openaiModel.trim() !== (settings.openai.model || 'gpt-5') ||
      writingStyle !== (settings.writing_style || '') ||
      defaultTopicTag.trim() !== (settings.default_topic_tag || '') ||
      ctaSnippet !== (settings.cta_snippet || '') ||
      timezone !== (settings.timezone || 'Asia/Jakarta') ||
      JSON.stringify(replyTemplates) !== JSON.stringify(settings.reply_templates ?? [])
    );
  });

  async function saveSlots(next: string[]) {
    savingSlots = true;
    try {
      const res = await api.put<SettingsResponse>('/api/settings', { queue_slots: next });
      applySettings(res);
      toast.success('Jam antrean disimpan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan jam antrean.');
    } finally {
      savingSlots = false;
    }
  }

  async function handleFullSync() {
    syncingNow = true;
    try {
      await api.post('/api/analytics/refresh');
      toast.success('Sinkronisasi penuh selesai.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menjalankan sinkronisasi.');
    } finally {
      syncingNow = false;
    }
  }

  function addSlot() {
    if (!newSlot || queueSlots.includes(newSlot)) return;
    saveSlots([...queueSlots, newSlot].sort());
  }

  async function deleteAccount() {
    deleting = true;
    try {
      await api.del('/api/account', { confirm: deleteConfirm });
      appSettings.reset();
      auth.user = null;
      router.navigate('/', { replace: true });
      toast.success('Akun dan workspace sudah dihapus.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus akun.');
    } finally {
      deleting = false;
    }
  }

  function applySettings(s: SettingsResponse) {
    settings = s;
    appSettings.set(s);
    openaiModel = s.openai.model || 'gpt-5';
    writingStyle = s.writing_style || '';
    defaultTopicTag = s.default_topic_tag || '';
    ctaSnippet = s.cta_snippet || '';
    replyTemplates = s.reply_templates ?? [];
    timezone = s.timezone || 'Asia/Jakarta';
    queueSlots = s.queue_slots ?? [];
  }

  async function loadSettings() {
    loading = true;
    error = null;
    try {
      const res = await api.get<SettingsResponse>('/api/settings');
      applySettings(res);
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Gagal memuat pengaturan.';
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadSettings();
  });

  function addReplyTemplate() {
    const label = newTplLabel.trim();
    const text = newTplText.trim();
    if (!label || !text) return;
    replyTemplates = [...replyTemplates, { id: crypto.randomUUID(), label, text }];
    newTplLabel = '';
    newTplText = '';
  }

  function removeReplyTemplate(id: string) {
    replyTemplates = replyTemplates.filter((t) => t.id !== id);
  }

  async function handleSaveSettings(e: SubmitEvent) {
    e.preventDefault();
    saving = true;
    try {
      const payload: Record<string, unknown> = {
        openai_model: openaiModel.trim(),
        writing_style: writingStyle,
        default_topic_tag: defaultTopicTag.trim(),
        cta_snippet: ctaSnippet,
        reply_templates: replyTemplates,
        timezone: timezone.trim() || 'Asia/Jakarta'
      };
      if (threadsToken.trim()) {
        payload.threads_access_token = threadsToken.trim();
      }
      if (openaiKey.trim()) {
        payload.openai_api_key = openaiKey.trim();
      }

      const res = await api.put<SettingsResponse>('/api/settings', payload);
      applySettings(res);
      threadsToken = '';
      openaiKey = '';
      toast.success('Pengaturan disimpan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan pengaturan.');
    } finally {
      saving = false;
    }
  }

  async function handleTestThreads() {
    testingThreads = true;
    try {
      const res = await api.post<{ ok: boolean; username: string }>('/api/settings/threads/test');
      toast.success(`Terhubung ke @${res.username}.`);
      await loadSettings();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Tes koneksi Threads gagal.');
    } finally {
      testingThreads = false;
    }
  }

  async function handleRefreshThreads() {
    refreshingThreads = true;
    try {
      const res = await api.post<{ ok: boolean; token_expires_at: string }>(
        '/api/settings/threads/refresh'
      );
      toast.success('Token Threads diperpanjang.');
      await loadSettings();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memperpanjang token.');
    } finally {
      refreshingThreads = false;
    }
  }

  async function handleTestOpenai() {
    testingOpenai = true;
    try {
      const res = await api.post<{ ok: boolean; model: string }>('/api/settings/openai/test');
      toast.success(`OpenAI siap (${res.model}).`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Tes koneksi OpenAI gagal.');
    } finally {
      testingOpenai = false;
    }
  }

  async function handleChangePassword(e: SubmitEvent) {
    e.preventDefault();
    pwErrors = {};
    savingPassword = true;
    try {
      await api.put('/api/auth/password', {
        current_password: currentPassword,
        new_password: newPassword,
        confirm_password: confirmPassword
      });
      currentPassword = '';
      newPassword = '';
      confirmPassword = '';
      toast.success('Password diperbarui.');
    } catch (err) {
      if (err instanceof ApiError) {
        pwErrors = err.errors;
        toast.error(err.message);
      } else {
        toast.error('Gagal mengganti password.');
      }
    } finally {
      savingPassword = false;
    }
  }
</script>

<div class="space-y-6 max-w-4xl">
  <div class="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Pengaturan</h1>
      <p class="text-sm text-muted-foreground">
        Kelola koneksi Threads, OpenAI, gaya penulisan, antrean, dan keamanan akun.
      </p>
    </div>
    {#if settings}
      <div class="flex flex-wrap items-center gap-2 text-xs">
        {#if settings.threads.connected}
          <Badge variant="outline" class="gap-1.5 text-emerald-700 dark:text-emerald-300 border-emerald-500/40">
            <CheckCircle2 class="size-3.5" aria-hidden="true" />
            @{settings.threads.username ?? '-'}
          </Badge>
        {:else}
          <Badge variant="outline" class="gap-1.5 text-muted-foreground">
            <AlertCircle class="size-3.5" aria-hidden="true" />
            Threads belum terhubung
          </Badge>
        {/if}
        <Badge variant="outline" class="text-muted-foreground">
          {timezone}
        </Badge>
      </div>
    {/if}
  </div>

  {#if loading}
    <div class="space-y-4">
      <Skeleton class="h-10 w-full rounded-lg" />
      <Skeleton class="h-52 w-full rounded-xl" />
      <Skeleton class="h-44 w-full rounded-xl" />
    </div>
  {:else if error}
    <Card.Root>
      <Card.Content class="py-8 text-center space-y-3">
        <p class="text-sm text-destructive">{error}</p>
        <Button variant="outline" size="sm" onclick={loadSettings} class="gap-2">
          <RefreshCw class="size-4" aria-hidden="true" />
          Coba lagi
        </Button>
      </Card.Content>
    </Card.Root>
  {:else if settings}
    <Tabs.Root bind:value={activeTab} class="space-y-5">
      <Tabs.List class="w-full justify-start overflow-x-auto h-auto p-1 gap-1">
        <Tabs.Trigger value="integrations" class="gap-1.5 py-2 px-3 text-xs sm:text-sm">
          <Plug class="size-3.5" aria-hidden="true" />
          Integrasi
        </Tabs.Trigger>
        <Tabs.Trigger value="writing" class="gap-1.5 py-2 px-3 text-xs sm:text-sm">
          <PenLine class="size-3.5" aria-hidden="true" />
          Penulisan
        </Tabs.Trigger>
        <Tabs.Trigger value="schedule" class="gap-1.5 py-2 px-3 text-xs sm:text-sm">
          <CalendarClock class="size-3.5" aria-hidden="true" />
          Jadwal & Sync
        </Tabs.Trigger>
        <Tabs.Trigger value="account" class="gap-1.5 py-2 px-3 text-xs sm:text-sm">
          <Shield class="size-3.5" aria-hidden="true" />
          Akun
        </Tabs.Trigger>
      </Tabs.List>

      {#if activeTab === 'integrations' || activeTab === 'writing'}
        <form onsubmit={handleSaveSettings} class="space-y-5">
          {#if activeTab === 'integrations'}
            <!-- Threads -->
            <Card.Root>
              <Card.Header class="pb-3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <Card.Title class="text-base">Akun Threads</Card.Title>
                    <Card.Description>
                      {#if settings.threads.token_expires_at}
                        Token berlaku hingga {formatDateTime(settings.threads.token_expires_at, timezone)}
                      {:else}
                        Hubungkan token workspace untuk menerbitkan utas dan membaca analitik.
                      {/if}
                    </Card.Description>
                  </div>
                  {#if settings.threads.connected}
                    <Badge variant="outline" class="gap-1 text-emerald-700 dark:text-emerald-300 border-emerald-500/40">
                      <CheckCircle2 class="size-3.5" aria-hidden="true" />
                      @{settings.threads.username ?? '-'}
                    </Badge>
                  {:else}
                    <Badge variant="outline" class="gap-1 text-muted-foreground">
                      <AlertCircle class="size-3.5" aria-hidden="true" />
                      Belum terhubung
                    </Badge>
                  {/if}
                </div>
              </Card.Header>
              <Card.Content class="space-y-4">
                <div class="space-y-1.5">
                  <Label for="set-threads-token">Token akses Threads (khusus workspace Anda)</Label>
                  <div class="relative">
                    <Input
                      id="set-threads-token"
                      type={showThreadsToken ? 'text' : 'password'}
                      autocomplete="off"
                      class="pr-10"
                      placeholder={settings.threads.has_token
                        ? 'Kosongkan untuk mempertahankan token workspace saat ini'
                        : 'Tempel token Threads Anda'}
                      bind:value={threadsToken}
                    />
                    <button
                      type="button"
                      onclick={() => (showThreadsToken = !showThreadsToken)}
                      class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground p-1"
                      aria-label={showThreadsToken ? 'Sembunyikan token Threads' : 'Tampilkan token Threads'}
                    >
                      {#if showThreadsToken}
                        <EyeOff class="size-4" aria-hidden="true" />
                      {:else}
                        <Eye class="size-4" aria-hidden="true" />
                      {/if}
                    </button>
                  </div>
                </div>

                <div class="flex flex-wrap gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={testingThreads || !settings.threads.has_token}
                    onclick={handleTestThreads}
                    class="gap-1.5 h-8 text-xs"
                  >
                    {#if testingThreads}
                      <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
                    {/if}
                    Tes koneksi
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={refreshingThreads || !settings.threads.has_token}
                    onclick={handleRefreshThreads}
                    class="gap-1.5 h-8 text-xs"
                  >
                    {#if refreshingThreads}
                      <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
                    {/if}
                    Perpanjang token
                  </Button>
                </div>

                <div class="rounded-lg border bg-muted/30">
                  <button
                    type="button"
                    aria-expanded={guideOpen}
                    onclick={() => (guideOpen = !guideOpen)}
                    class="w-full flex items-center justify-between gap-2 px-3 py-2.5 text-sm font-medium text-left"
                  >
                    <span class="flex items-center gap-2"><KeyRound class="size-4 text-muted-foreground" aria-hidden="true" /> Cara mendapatkan token Threads</span>
                    <ChevronDown class="size-4 text-muted-foreground transition-transform {guideOpen ? 'rotate-180' : ''}" aria-hidden="true" />
                  </button>
                  {#if guideOpen}
                    <ol class="px-4 pb-4 space-y-2 text-sm text-muted-foreground list-decimal list-inside border-t border-border/60 pt-3">
                      <li>Buka <a class="underline text-foreground" href="https://developers.facebook.com/apps" target="_blank" rel="noopener">developers.facebook.com/apps</a>, buat app dengan use case <span class="text-foreground">Access the Threads API</span>.</li>
                      <li>Di bagian izin, aktifkan <code class="text-xs">threads_basic</code>, <code class="text-xs">threads_content_publish</code>, <code class="text-xs">threads_manage_insights</code>, <code class="text-xs">threads_read_replies</code>, dan <code class="text-xs">threads_manage_replies</code>.</li>
                      <li>Tambahkan akun Threads Anda sebagai tester, lalu terima undangannya di Threads: Pengaturan, Akun, Izin situs web.</li>
                      <li>Buat token di User Token Generator, lalu tukar jadi token berumur panjang (60 hari).</li>
                      <li>Tempel tokennya di kolom di atas dan simpan. Utas memperpanjangnya otomatis sebelum habis.</li>
                    </ol>
                  {/if}
                </div>
              </Card.Content>
            </Card.Root>

            <!-- OpenAI -->
            <Card.Root>
              <Card.Header class="pb-3">
                <div class="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <Card.Title class="text-base">OpenAI</Card.Title>
                    <Card.Description>Digunakan untuk asisten penulisan utas, rewrite, dan pembuatan visual.</Card.Description>
                  </div>
                  <Badge variant="outline">
                    {settings.openai.has_key ? 'API key tersimpan' : 'Belum ada API key'}
                  </Badge>
                </div>
              </Card.Header>
              <Card.Content class="space-y-4">
                <div class="grid gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label for="set-openai-key">OpenAI API Key (khusus workspace Anda)</Label>
                    <div class="relative">
                      <Input
                        id="set-openai-key"
                        type={showOpenaiKey ? 'text' : 'password'}
                        autocomplete="off"
                        class="pr-10"
                        placeholder={settings.openai.has_key
                          ? 'Kosongkan untuk mempertahankan key workspace saat ini'
                          : 'sk-...'}
                        bind:value={openaiKey}
                      />
                      <button
                        type="button"
                        onclick={() => (showOpenaiKey = !showOpenaiKey)}
                        class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground p-1"
                        aria-label={showOpenaiKey ? 'Sembunyikan API key' : 'Tampilkan API key'}
                      >
                        {#if showOpenaiKey}
                          <EyeOff class="size-4" aria-hidden="true" />
                        {:else}
                          <Eye class="size-4" aria-hidden="true" />
                        {/if}
                      </button>
                    </div>
                  </div>
                  <div class="space-y-1.5">
                    <Label for="set-openai-model">Model</Label>
                    <Input id="set-openai-model" placeholder="gpt-5" bind:value={openaiModel} />
                  </div>
                </div>

                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={testingOpenai || !settings.openai.has_key}
                  onclick={handleTestOpenai}
                  class="gap-1.5 h-8 text-xs"
                >
                  {#if testingOpenai}
                    <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
                  {/if}
                  Tes OpenAI
                </Button>
              </Card.Content>
            </Card.Root>
          {:else}
            <!-- Writing & General Preferences -->
            <Card.Root>
              <Card.Header class="pb-3">
                <Card.Title class="text-base">Preferensi penulisan & waktu</Card.Title>
                <Card.Description>Atur gaya bahasa AI, tag topik default, CTA penutup, dan zona waktu.</Card.Description>
              </Card.Header>
              <Card.Content class="space-y-4">
                <div class="space-y-1.5">
                  <Label for="set-writing-style">Gaya penulisan AI</Label>
                  <Textarea
                    id="set-writing-style"
                    rows={3}
                    placeholder="Aturan tambahan untuk AI, misal: hindari kata baku, pakai sudut pandang orang pertama."
                    bind:value={writingStyle}
                  />
                </div>

                <div class="grid gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label for="set-topic">Tag topik default</Label>
                    <Input
                      id="set-topic"
                      placeholder="Misal: Kerja Remote"
                      bind:value={defaultTopicTag}
                    />
                  </div>
                  <div class="space-y-1.5">
                    <Label for="set-tz">Zona waktu</Label>
                    <select
                      id="set-tz"
                      bind:value={timezone}
                      class="flex h-10 w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                    >
                      {#each timezoneOptions as tzOpt}
                        <option value={tzOpt}>{tzOpt}</option>
                      {/each}
                      {#if !timezoneOptions.includes(timezone)}
                        <option value={timezone}>{timezone}</option>
                      {/if}
                    </select>
                  </div>
                </div>

                <div class="space-y-1.5">
                  <Label for="set-cta">CTA penutup default (opsional)</Label>
                  <Textarea
                    id="set-cta"
                    rows={2}
                    placeholder="Misal: Baca catatan lengkapnya di newsletterku: https://..."
                    bind:value={ctaSnippet}
                  />
                  <p class="text-xs text-muted-foreground">Bisa ditempel 1-klik sebagai item terakhir di editor utas.</p>
                </div>
              </Card.Content>
            </Card.Root>

            <Card.Root>
              <Card.Header class="pb-3">
                <Card.Title class="text-base">Template balasan cepat</Card.Title>
                <Card.Description>Dipakai di kotak masuk balasan untuk menjawab komentar berulang lebih cepat.</Card.Description>
              </Card.Header>
              <Card.Content class="space-y-3">
                {#if replyTemplates.length > 0}
                  <div class="space-y-2">
                    {#each replyTemplates as tpl (tpl.id)}
                      <div class="flex items-start justify-between gap-2 rounded-lg border border-border/70 bg-muted/30 px-3 py-2.5 text-xs">
                        <div class="min-w-0">
                          <p class="font-semibold text-foreground">{tpl.label}</p>
                          <p class="text-muted-foreground mt-0.5 break-words">{tpl.text}</p>
                        </div>
                        <button
                          type="button"
                          onclick={() => removeReplyTemplate(tpl.id)}
                          class="text-muted-foreground hover:text-destructive p-1 shrink-0"
                          aria-label={`Hapus template ${tpl.label}`}
                        >
                          <X class="size-3.5" aria-hidden="true" />
                        </button>
                      </div>
                    {/each}
                  </div>
                {:else}
                  <p class="text-xs text-muted-foreground py-2">Belum ada template balasan cepat.</p>
                {/if}
                <div class="grid gap-2 sm:grid-cols-[160px_1fr_auto]">
                  <Input
                    placeholder="Label (mis. Link)"
                    aria-label="Label template balasan"
                    bind:value={newTplLabel}
                  />
                  <Input
                    placeholder="Isi balasan cepat..."
                    aria-label="Isi template balasan"
                    bind:value={newTplText}
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    onclick={addReplyTemplate}
                    disabled={!newTplLabel.trim() || !newTplText.trim()}
                    class="h-10 gap-1"
                  >
                    <Plus class="size-3.5" aria-hidden="true" /> Tambah
                  </Button>
                </div>
              </Card.Content>
            </Card.Root>
          {/if}

          <!-- Sticky Save Bar -->
          <div class="sticky bottom-3 z-10 flex items-center justify-between gap-3 rounded-xl border border-border bg-card/95 backdrop-blur-sm px-4 py-3 shadow-sm">
            <span class="text-xs {settingsDirty ? 'text-amber-600 dark:text-amber-400 font-medium' : 'text-muted-foreground'}">
              {settingsDirty ? 'Ada perubahan yang belum disimpan.' : 'Semua pengaturan tersimpan.'}
            </span>
            <Button type="submit" disabled={saving} class="h-9 gap-2">
              {#if saving}
                <Loader2 class="size-4 animate-spin" aria-hidden="true" />
                Menyimpan...
              {:else}
                <Save class="size-4" aria-hidden="true" />
                Simpan pengaturan
              {/if}
            </Button>
          </div>
        </form>
      {:else if activeTab === 'schedule'}
        <Card.Root>
          <Card.Header class="pb-3">
            <Card.Title class="text-base flex items-center gap-2"><Clock class="size-4" aria-hidden="true" /> Jam antrean</Card.Title>
            <Card.Description>Tombol "Antrekan" mengisi slot kosong terdekat dari jam-jam ini, setiap hari ({timezone}).</Card.Description>
          </Card.Header>
          <Card.Content class="space-y-4">
            <div class="flex flex-wrap gap-2">
              {#each queueSlots as slot (slot)}
                <span class="inline-flex items-center gap-1 rounded-full border pl-3 pr-1 py-1 text-sm tabular-nums bg-muted/30">
                  {slot}
                  <button
                    type="button"
                    class="size-6 rounded-full hover:bg-muted flex items-center justify-center disabled:opacity-40"
                    aria-label="Hapus jam {slot}"
                    disabled={savingSlots || queueSlots.length <= 1}
                    onclick={() => saveSlots(queueSlots.filter((x) => x !== slot))}
                  >
                    <X class="size-3.5" aria-hidden="true" />
                  </button>
                </span>
              {/each}
            </div>
            <div class="space-y-1.5">
              <form class="flex gap-2 max-w-xs" onsubmit={(e) => { e.preventDefault(); addSlot(); }}>
                <Input type="time" aria-label="Jam slot baru" bind:value={newSlot} />
                <Button type="submit" variant="outline" disabled={savingSlots || queueSlots.length >= 12} class="gap-1.5">
                  <Plus class="size-4" aria-hidden="true" /> Tambah
                </Button>
              </form>
              <p class="text-xs text-muted-foreground">Minimal 1 slot, maksimal 12 slot per hari.</p>
            </div>
          </Card.Content>
        </Card.Root>

        <Card.Root>
          <Card.Header class="pb-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <Card.Title class="text-base">Status Smart Sync</Card.Title>
                <Card.Description>
                  Sinkronisasi otomatis berjalan bertingkat agar data selalu segar tanpa membebani API Threads.
                </Card.Description>
              </div>
              <Button variant="outline" size="sm" onclick={handleFullSync} disabled={syncingNow || !settings.threads.connected} class="gap-1.5 h-8 text-xs">
                <RefreshCw class="size-3.5 {syncingNow ? 'animate-spin' : ''}" aria-hidden="true" />
                {syncingNow ? 'Menyinkronkan...' : 'Sync Penuh Sekarang'}
              </Button>
            </div>
          </Card.Header>
          <Card.Content>
            <div class="grid gap-2.5 sm:grid-cols-2 lg:grid-cols-4 text-xs">
              <div class="rounded-lg border bg-muted/30 p-3">
                <p class="font-medium text-foreground">Hot Sync</p>
                <p class="text-muted-foreground mt-0.5">Tiap 10 menit · Utas ≤ 48 jam</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-3">
                <p class="font-medium text-foreground">Warm Sync</p>
                <p class="text-muted-foreground mt-0.5">Tiap 2 jam · Utas 2–14 hari</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-3">
                <p class="font-medium text-foreground">Cold Sync</p>
                <p class="text-muted-foreground mt-0.5">Tiap 24 jam · Backfill 90 hari</p>
              </div>
              <div class="rounded-lg border bg-muted/30 p-3">
                <p class="font-medium text-foreground">Balasan & Konteks</p>
                <p class="text-muted-foreground mt-0.5">Tiap 10 menit + saat buka halaman</p>
              </div>
            </div>
          </Card.Content>
        </Card.Root>
      {:else if activeTab === 'account'}
        {#if auth.providers.password}
          <Card.Root>
            <Card.Header class="pb-3">
              <Card.Title class="text-base">Ganti password</Card.Title>
              <Card.Description>Gunakan password yang kuat dan berbeda dari layanan lain.</Card.Description>
            </Card.Header>
            <Card.Content>
              <form onsubmit={handleChangePassword} class="space-y-4">
                <div class="space-y-1.5">
                  <Label for="pw-current">Password saat ini</Label>
                  <Input
                    id="pw-current"
                    type="password"
                    autocomplete="current-password"
                    bind:value={currentPassword}
                    required
                  />
                  {#if pwErrors.current_password?.[0]}
                    <p class="text-xs text-destructive">{pwErrors.current_password[0]}</p>
                  {/if}
                </div>

                <div class="grid gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label for="pw-new">Password baru</Label>
                    <Input
                      id="pw-new"
                      type="password"
                      autocomplete="new-password"
                      bind:value={newPassword}
                      required
                    />
                    {#if pwErrors.new_password?.[0]}
                      <p class="text-xs text-destructive">{pwErrors.new_password[0]}</p>
                    {/if}
                  </div>
                  <div class="space-y-1.5">
                    <Label for="pw-confirm">Konfirmasi password baru</Label>
                    <Input
                      id="pw-confirm"
                      type="password"
                      autocomplete="new-password"
                      bind:value={confirmPassword}
                      required
                    />
                    {#if pwErrors.confirm_password?.[0]}
                      <p class="text-xs text-destructive">{pwErrors.confirm_password[0]}</p>
                    {/if}
                  </div>
                </div>

                <Button type="submit" variant="outline" disabled={savingPassword} class="h-9">
                  {savingPassword ? 'Menyimpan...' : 'Perbarui password'}
                </Button>
              </form>
            </Card.Content>
          </Card.Root>
        {/if}

        <Card.Root class="border-destructive/40">
          <Card.Header class="pb-3">
            <Card.Title class="text-base text-destructive">Hapus akun</Card.Title>
            <Card.Description>Menghapus akun Utas beserta semua utas, gambar, ide, balasan, dan token. Akun Threads Anda sendiri tidak tersentuh.</Card.Description>
          </Card.Header>
          <Card.Content>
            <Button variant="outline" class="text-destructive border-destructive/40 hover:bg-destructive/10 gap-2" onclick={() => (deleteOpen = true)}>
              <Trash2 class="size-4" aria-hidden="true" /> Hapus akun dan workspace
            </Button>
          </Card.Content>
        </Card.Root>
      {/if}
    </Tabs.Root>
  {/if}
</div>

<Dialog.Root bind:open={deleteOpen}>
  <Dialog.Content class="max-w-sm">
    <Dialog.Header>
      <Dialog.Title>Hapus akun?</Dialog.Title>
      <Dialog.Description>Tidak bisa dibatalkan. Ketik <span class="font-medium text-foreground">{auth.user?.email}</span> untuk konfirmasi.</Dialog.Description>
    </Dialog.Header>
    <Input bind:value={deleteConfirm} placeholder={auth.user?.email ?? ''} autocomplete="off" />
    <Dialog.Footer class="gap-2">
      <Button variant="outline" onclick={() => (deleteOpen = false)}>Batal</Button>
      <Button variant="destructive" disabled={deleting || deleteConfirm.trim().toLowerCase() !== (auth.user?.email ?? '').toLowerCase()} onclick={deleteAccount}>
        {deleting ? 'Menghapus...' : 'Hapus permanen'}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>
