<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import {
    Upload,
    Sparkles,
    Save,
    ArrowLeft,
    Loader2,
    RotateCcw,
    Check,
    Images,
    Download
  } from '@lucide/svelte';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { workspace } from '$lib/workspace.svelte';
  import type { AiOverlayResponse, ComposeBox, ComposeInput, ComposeRatio, ComposeTheme, Media, MediaListResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Label } from '$lib/components/ui/label';
  import { Switch } from '$lib/components/ui/switch';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Card from '$lib/components/ui/card';
  import * as Dialog from '$lib/components/ui/dialog';

  const accentPresets = [
    { label: 'Kuning', value: '#FFCC00' },
    { label: 'Biru', value: '#38BDF8' },
    { label: 'Hijau', value: '#4ADE80' },
    { label: 'Merah muda', value: '#FB7185' },
    { label: 'Putih', value: '#FFFFFF' }
  ];

  let sourceMedia = $state<Media | null>(null);
  let drawMode = $state<'target' | 'crop'>('target');
  let targetBox = $state<ComposeBox | null>(null);
  let cropBox = $state<ComposeBox | null>(null);

  let big = $state('');
  let line1 = $state('');
  let line2 = $state('');
  let label = $state('');
  let accent = $state('#FFCC00');
  let theme = $state<ComposeTheme>('dark');
  let ratio = $state<ComposeRatio>('1:1');
  let enhance = $state(false);

  // Pointer drawing state
  let stageEl: HTMLDivElement | null = $state(null);
  let isDrawing = $state(false);
  let startPx = $state<[number, number] | null>(null);
  let currentPx = $state<[number, number] | null>(null);

  // Preview state
  let previewUrl = $state<string | null>(null);
  let previewLoading = $state(false);
  let previewError = $state<string | null>(null);
  let previewTimer: ReturnType<typeof setTimeout> | null = null;
  let previewController: AbortController | null = null;

  // Upload & save state
  let uploading = $state(false);
  let saving = $state(false);
  let savedMedia = $state<Media | null>(null);
  let composedHistory = $state<Media[]>([]);
  let fileInput: HTMLInputElement | null = $state(null);
  let pickerOpen = $state(false);

  // AI overlay dialog
  let aiDialogOpen = $state(false);
  let aiBrief = $state('');
  let aiFocus = $state('');
  let aiLoading = $state(false);

  const enhancerAvailable = $derived(appSettings.enhancerAvailable);
  const returnTarget = $derived(workspace.composerReturnTarget);
  const uploadedScreenshots = $derived(
    workspace.recentMedia.filter((m) => m.kind === 'upload')
  );

  async function loadComposedHistory() {
    try {
      const res = await api.get<MediaListResponse>('/api/media?kind=composed&per_page=12');
      composedHistory = res.data;
    } catch {
      // non-fatal
    }
  }

  onMount(async () => {
    try {
      const rawPreset = localStorage.getItem('utas_composer_preset');
      if (rawPreset) {
        const p = JSON.parse(rawPreset);
        if (p.accent) accent = p.accent;
        if (p.theme === 'dark' || p.theme === 'light' || p.theme === 'paper') theme = p.theme;
        if (p.ratio === '1:1' || p.ratio === '4:5') ratio = p.ratio;
      }
    } catch {
      // ignore
    }
    if (!appSettings.loaded) {
      appSettings.load();
    }
    loadComposedHistory();
    const uploads = await workspace.fetchMedia('upload');
    if (!sourceMedia && uploads.length > 0) {
      selectSource(uploads[0]);
    }
  });

  onDestroy(() => {
    if (previewTimer) clearTimeout(previewTimer);
    previewController?.abort();
    if (previewUrl) URL.revokeObjectURL(previewUrl);
  });

  function selectSource(m: Media) {
    sourceMedia = m;
    savedMedia = null;
    // Default target in center if not set
    const w = m.width || 1080;
    const h = m.height || 1920;
    targetBox = [
      Math.round(w * 0.25),
      Math.round(h * 0.4),
      Math.round(w * 0.75),
      Math.round(h * 0.5)
    ];
    cropBox = null;
    schedulePreview();
  }

  async function handleFileUpload(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;
    uploading = true;
    try {
      const fd = new FormData();
      fd.append('file', file);
      const res = await api.postForm<{ media: Media }>('/api/media', fd);
      workspace.rememberMedia(res.media);
      selectSource(res.media);
      toast.success('Screenshot diunggah.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengunggah gambar.');
    } finally {
      uploading = false;
      input.value = '';
    }
  }

  function clientToSourcePx(clientX: number, clientY: number): [number, number] | null {
    if (!stageEl || !sourceMedia) return null;
    const rect = stageEl.getBoundingClientRect();
    if (rect.width <= 0 || rect.height <= 0) return null;
    const w = sourceMedia.width || 1080;
    const h = sourceMedia.height || 1920;
    const rx = Math.max(0, Math.min(1, (clientX - rect.left) / rect.width));
    const ry = Math.max(0, Math.min(1, (clientY - rect.top) / rect.height));
    return [Math.round(rx * w), Math.round(ry * h)];
  }

  function normalizeBox(a: [number, number], b: [number, number]): ComposeBox {
    return [
      Math.min(a[0], b[0]),
      Math.min(a[1], b[1]),
      Math.max(a[0], b[0]),
      Math.max(a[1], b[1])
    ];
  }

  function ensureCropContainsTarget(crop: ComposeBox, target: ComposeBox): ComposeBox {
    return [
      Math.min(crop[0], target[0]),
      Math.min(crop[1], target[1]),
      Math.max(crop[2], target[2]),
      Math.max(crop[3], target[3])
    ];
  }

  function onPointerDown(e: PointerEvent) {
    if (!sourceMedia || !stageEl) return;
    const pt = clientToSourcePx(e.clientX, e.clientY);
    if (!pt) return;
    stageEl.setPointerCapture(e.pointerId);
    isDrawing = true;
    startPx = pt;
    currentPx = pt;
  }

  function onPointerMove(e: PointerEvent) {
    if (!isDrawing || !startPx) return;
    const pt = clientToSourcePx(e.clientX, e.clientY);
    if (!pt) return;
    currentPx = pt;
  }

  function onPointerUp(e: PointerEvent) {
    if (!isDrawing || !startPx || !currentPx) return;
    if (stageEl?.hasPointerCapture(e.pointerId)) {
      stageEl.releasePointerCapture(e.pointerId);
    }
    const box = normalizeBox(startPx, currentPx);
    isDrawing = false;
    startPx = null;
    currentPx = null;

    // Ignore tiny accidental taps (< 8px in source coords)
    if (box[2] - box[0] < 8 || box[3] - box[1] < 8) return;

    if (drawMode === 'target') {
      targetBox = box;
      if (cropBox) {
        cropBox = ensureCropContainsTarget(cropBox, box);
      }
    } else {
      cropBox = targetBox ? ensureCropContainsTarget(box, targetBox) : box;
    }
    savedMedia = null;
    schedulePreview();
  }

  const activeDraftBox = $derived.by((): ComposeBox | null => {
    if (!isDrawing || !startPx || !currentPx) return null;
    return normalizeBox(startPx, currentPx);
  });

  function boxStyle(box: ComposeBox | null): string {
    if (!box || !sourceMedia) return 'display:none;';
    const w = sourceMedia.width || 1080;
    const h = sourceMedia.height || 1920;
    const left = (box[0] / w) * 100;
    const top = (box[1] / h) * 100;
    const width = ((box[2] - box[0]) / w) * 100;
    const height = ((box[3] - box[1]) / h) * 100;
    return `left:${left}%;top:${top}%;width:${width}%;height:${height}%;`;
  }

  function buildComposePayload(): ComposeInput | null {
    if (!sourceMedia || !targetBox) return null;
    const payload: ComposeInput = {
      source_id: sourceMedia.id,
      target: targetBox,
      big,
      line1,
      line2,
      label,
      accent,
      theme,
      ratio,
      enhance: enhancerAvailable ? enhance : false
    };
    if (cropBox) {
      payload.crop = ensureCropContainsTarget(cropBox, targetBox);
    }
    return payload;
  }

  function nudgeActiveBox(dx: number, dy: number, dw = 0, dh = 0) {
    if (!sourceMedia) return;
    const maxW = sourceMedia.width || 1080;
    const maxH = sourceMedia.height || 1920;
    const active = drawMode === 'target' ? targetBox : cropBox;
    if (!active) return;
    const minSize = 12;
    let [x0, y0, x1, y1] = active;
    x0 = Math.max(0, Math.min(maxW - minSize, x0 + dx));
    y0 = Math.max(0, Math.min(maxH - minSize, y0 + dy));
    x1 = Math.max(x0 + minSize, Math.min(maxW, x1 + dx + dw));
    y1 = Math.max(y0 + minSize, Math.min(maxH, y1 + dy + dh));
    const next: ComposeBox = [x0, y0, x1, y1];
    if (drawMode === 'target') {
      targetBox = next;
      if (cropBox) cropBox = ensureCropContainsTarget(cropBox, next);
    } else {
      cropBox = targetBox ? ensureCropContainsTarget(next, targetBox) : next;
    }
    onFieldChange();
  }

  function saveStylePreset() {
    try {
      localStorage.setItem('utas_composer_preset', JSON.stringify({ accent, theme, ratio }));
      toast.success('Gaya favorit disimpan.');
    } catch {
      toast.error('Gagal menyimpan gaya.');
    }
  }

  function schedulePreview() {
    if (previewTimer) clearTimeout(previewTimer);
    if (!sourceMedia || !targetBox) return;
    previewTimer = setTimeout(() => {
      runPreview();
    }, 600);
  }

  async function runPreview() {
    const payload = buildComposePayload();
    if (!payload) return;

    previewController?.abort();
    const controller = new AbortController();
    previewController = controller;
    previewLoading = true;
    previewError = null;

    try {
      const blob = await api.postBlob('/api/compose/preview', payload, controller.signal);
      if (previewUrl) URL.revokeObjectURL(previewUrl);
      previewUrl = URL.createObjectURL(blob);
    } catch (err) {
      if (err instanceof DOMException && err.name === 'AbortError') return;
      previewError = err instanceof ApiError ? err.message : 'Gagal membuat pratinjau.';
    } finally {
      if (previewController === controller) {
        previewLoading = false;
      }
    }
  }

  async function handleSaveComposed() {
    const payload = buildComposePayload();
    if (!payload) {
      toast.error('Unggah screenshot dan tandai area terlebih dahulu.');
      return;
    }
    saving = true;
    try {
      const res = await api.post<{ media: Media }>('/api/compose', payload);
      savedMedia = res.media;
      workspace.rememberMedia(res.media);
      toast.success('Gambar disimpan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menyimpan gambar.');
    } finally {
      saving = false;
    }
  }

  function handleUseInThread() {
    if (!savedMedia) return;
    if (returnTarget) {
      workspace.attachComposedToEditor(savedMedia);
      const dest = returnTarget.route;
      workspace.clearComposerReturn();
      toast.success('Gambar dipasang ke utas.');
      router.navigate(dest);
    } else {
      workspace.editorDraft = {
        key: 'new',
        title: '',
        topicTag: appSettings.defaultTopicTag,
        items: [{ localId: crypto.randomUUID(), text: '', media: [savedMedia] }]
      };
      toast.success('Gambar disiapkan di utas baru.');
      router.navigate('/posts/new');
    }
  }

  async function handleAiOverlay(e: SubmitEvent) {
    e.preventDefault();
    if (!sourceMedia) return;
    aiLoading = true;
    try {
      const res = await api.post<AiOverlayResponse>('/api/ai/overlay', {
        brief: aiBrief.trim(),
        media_id: sourceMedia.id,
        focus: aiFocus.trim()
      });
      big = res.big;
      line1 = res.line1;
      line2 = res.line2;
      aiDialogOpen = false;
      savedMedia = null;
      schedulePreview();
      toast.success('Saran teks diterapkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal meminta saran teks AI.');
    } finally {
      aiLoading = false;
    }
  }

  function onFieldChange() {
    savedMedia = null;
    schedulePreview();
  }
</script>

<div class="space-y-4">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="flex items-center gap-2">
      {#if returnTarget}
        <Button
          variant="ghost"
          size="sm"
          onclick={() => {
            const dest = returnTarget.route;
            workspace.clearComposerReturn();
            router.navigate(dest);
          }}
          class="gap-1.5 px-2"
        >
          <ArrowLeft class="size-4" aria-hidden="true" />
          Kembali ke utas
        </Button>
      {/if}
      <div>
        <h1 class="text-2xl font-semibold tracking-tight">Komposer gambar</h1>
        <p class="text-sm text-muted-foreground">
          Tandai bagian screenshot untuk kartu zoom 1:1.
        </p>
      </div>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <input
        bind:this={fileInput}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        class="hidden"
        onchange={handleFileUpload}
      />
      <Button
        variant="outline"
        size="sm"
        disabled={uploading}
        onclick={() => fileInput?.click()}
        class="h-10 gap-1.5"
      >
        {#if uploading}
          <Loader2 class="size-4 animate-spin" aria-hidden="true" />
        {:else}
          <Upload class="size-4" aria-hidden="true" />
        {/if}
        Unggah screenshot
      </Button>

      <Button
        variant="outline"
        size="sm"
        onclick={() => {
          pickerOpen = true;
          workspace.fetchMedia('upload');
        }}
        class="h-10 gap-1.5"
      >
        <Images class="size-4" aria-hidden="true" />
        Pilih screenshot
      </Button>
    </div>
  </div>

  {#if !sourceMedia}
    <Card.Root>
      <Card.Content class="py-8 space-y-6">
        <div class="text-center space-y-3">
          <p class="text-base font-medium">Pilih atau unggah screenshot.</p>
          <p class="text-sm text-muted-foreground">
            Unggah screenshot ponsel baru atau pilih dari yang sudah pernah diunggah.
          </p>
          <Button onclick={() => fileInput?.click()} disabled={uploading} class="gap-2">
            <Upload class="size-4" aria-hidden="true" />
            Unggah screenshot
          </Button>
        </div>

        {#if workspace.mediaLoading}
          <div class="grid grid-cols-3 sm:grid-cols-5 gap-2">
            <Skeleton class="aspect-square rounded-lg" />
            <Skeleton class="aspect-square rounded-lg" />
            <Skeleton class="aspect-square rounded-lg" />
          </div>
        {:else if uploadedScreenshots.length > 0}
          <div class="space-y-2 pt-2 border-t border-border">
            <p class="text-xs font-medium text-muted-foreground">Screenshot yang sudah diunggah</p>
            <div class="grid grid-cols-3 sm:grid-cols-5 gap-2">
              {#each uploadedScreenshots as m (m.id)}
                <button
                  type="button"
                  onclick={() => selectSource(m)}
                  class="aspect-square rounded-lg overflow-hidden border border-border hover:border-foreground transition-colors"
                >
                  <img src={m.url} alt="" class="size-full object-cover" />
                </button>
              {/each}
            </div>
          </div>
        {/if}
      </Card.Content>
    </Card.Root>
  {:else}
    <div class="grid gap-6 lg:grid-cols-[1fr_360px] items-start">
      <!-- Left: Screenshot Canvas + Preview -->
      <div class="grid gap-4 md:grid-cols-2 items-start">
        <!-- Interactive Screenshot Stage -->
        <Card.Root>
          <Card.Header class="pb-3">
            <div class="flex items-center justify-between gap-2">
              <Card.Title class="text-sm font-medium">1. Tandai screenshot</Card.Title>
              <div class="flex items-center gap-1">
                <Button
                  type="button"
                  size="sm"
                  variant={drawMode === 'target' ? 'default' : 'outline'}
                  onclick={() => (drawMode = 'target')}
                  class="h-8 text-xs px-2.5"
                >
                  Penanda
                </Button>
                <Button
                  type="button"
                  size="sm"
                  variant={drawMode === 'crop' ? 'default' : 'outline'}
                  onclick={() => (drawMode = 'crop')}
                  class="h-8 text-xs px-2.5"
                >
                  Area zoom
                </Button>
                <Button
                  type="button"
                  size="icon"
                  variant="ghost"
                  class="size-8"
                  onclick={() => {
                    cropBox = null;
                    schedulePreview();
                  }}
                  title="Reset area zoom"
                  aria-label="Reset area zoom"
                >
                  <RotateCcw class="size-3.5" aria-hidden="true" />
                </Button>
              </div>
            </div>
          </Card.Header>
          <Card.Content class="space-y-2">
            <div
              bind:this={stageEl}
              role="application"
              aria-label="Kanvas penanda screenshot"
              onpointerdown={onPointerDown}
              onpointermove={onPointerMove}
              onpointerup={onPointerUp}
              onpointercancel={onPointerUp}
              class="relative w-full select-none touch-none overflow-hidden rounded-lg border border-border bg-zinc-950 cursor-crosshair"
            >
              <img
                src={sourceMedia.url}
                alt="Screenshot sumber"
                width={sourceMedia.width}
                height={sourceMedia.height}
                draggable="false"
                class="w-full h-auto block pointer-events-none select-none"
              />

              <!-- Crop Box (dashed white) -->
              {#if drawMode === 'crop' && activeDraftBox}
                <div
                  style={boxStyle(activeDraftBox)}
                  class="absolute border-2 border-dashed border-white bg-white/10 pointer-events-none"
                ></div>
              {:else if cropBox}
                <div
                  style={boxStyle(cropBox)}
                  class="absolute border-2 border-dashed border-white/90 bg-white/10 pointer-events-none"
                ></div>
              {/if}

              <!-- Target Box (yellow/accent) -->
              {#if drawMode === 'target' && activeDraftBox}
                <div
                  style="{boxStyle(activeDraftBox)}border-color:{accent};"
                  class="absolute border-2 bg-brand/15 pointer-events-none"
                ></div>
              {:else if targetBox}
                <div
                  style="{boxStyle(targetBox)}border-color:{accent};"
                  class="absolute border-2 bg-brand/15 pointer-events-none"
                ></div>
              {/if}
            </div>

            <div class="text-[11px] text-muted-foreground font-mono flex flex-wrap gap-x-3 gap-y-1">
              <span>Penanda: {targetBox ? `[${targetBox.join(', ')}]` : '-'}</span>
              <span>Zoom: {cropBox ? `[${cropBox.join(', ')}]` : 'otomatis'}</span>
            </div>
            {#if (drawMode === 'target' && targetBox) || (drawMode === 'crop' && cropBox)}
              <div class="flex flex-wrap items-center justify-between gap-2 rounded-lg border border-border bg-muted/30 px-2.5 py-2 text-xs">
                <span class="text-muted-foreground">Geser halus ({drawMode === 'target' ? 'Penanda' : 'Zoom'}):</span>
                <div class="flex items-center gap-1">
                  <Button type="button" size="sm" variant="outline" class="h-7 px-2 text-xs" onclick={() => nudgeActiveBox(-8, 0)} aria-label="Geser kiri">←</Button>
                  <Button type="button" size="sm" variant="outline" class="h-7 px-2 text-xs" onclick={() => nudgeActiveBox(0, -8)} aria-label="Geser atas">↑</Button>
                  <Button type="button" size="sm" variant="outline" class="h-7 px-2 text-xs" onclick={() => nudgeActiveBox(0, 8)} aria-label="Geser bawah">↓</Button>
                  <Button type="button" size="sm" variant="outline" class="h-7 px-2 text-xs" onclick={() => nudgeActiveBox(8, 0)} aria-label="Geser kanan">→</Button>
                  <Button type="button" size="sm" variant="outline" class="h-7 px-2 text-xs" onclick={() => nudgeActiveBox(-4, -4, 8, 8)} title="Perbesar kotak">+</Button>
                  <Button type="button" size="sm" variant="outline" class="h-7 px-2 text-xs" onclick={() => nudgeActiveBox(4, 4, -8, -8)} title="Perkecil kotak">−</Button>
                </div>
              </div>
            {/if}
          </Card.Content>
        </Card.Root>

        <!-- Live Preview -->
        <Card.Root>
          <Card.Header class="pb-3">
            <div class="flex items-center justify-between gap-2">
              <Card.Title class="text-sm font-medium">2. Pratinjau {ratio}</Card.Title>
              {#if previewLoading}
                <span class="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
                  <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
                  {enhance ? 'Menajamkan (AI)...' : 'Memuat...'}
                </span>
              {/if}
            </div>
          </Card.Header>
          <Card.Content>
            <div class="{ratio === '4:5' ? 'aspect-[4/5]' : 'aspect-square'} w-full rounded-lg border border-border bg-muted/40 overflow-hidden flex items-center justify-center relative">
              {#if previewUrl}
                <img
                  src={previewUrl}
                  alt="Pratinjau komposer"
                  width="1080"
                  height="1080"
                  class="size-full object-contain"
                />
              {:else if previewError}
                <p class="text-xs text-destructive px-4 text-center">{previewError}</p>
              {:else}
                <p class="text-xs text-muted-foreground px-4 text-center">
                  Menyiapkan pratinjau...
                </p>
              {/if}

              {#if previewLoading}
                <div class="absolute inset-0 bg-background/40 flex items-center justify-center">
                  <Loader2 class="size-6 animate-spin text-foreground" aria-hidden="true" />
                </div>
              {/if}
            </div>
          </Card.Content>
        </Card.Root>
      </div>

      <!-- Right: Controls -->
      <Card.Root>
        <Card.Header class="pb-3">
          <div class="flex items-center justify-between gap-2">
            <Card.Title class="text-base">Teks & gaya</Card.Title>
            <Button
              type="button"
              variant="outline"
              size="sm"
              onclick={() => (aiDialogOpen = true)}
              class="h-8 gap-1.5 text-xs"
            >
              <Sparkles class="size-3.5" aria-hidden="true" />
              Saran teks AI
            </Button>
          </div>
        </Card.Header>
        <Card.Content class="space-y-4">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label for="comp-big">Angka besar</Label>
              <Input
                id="comp-big"
                placeholder="4,3 W"
                bind:value={big}
                oninput={onFieldChange}
              />
            </div>
            <div class="space-y-1.5">
              <Label for="comp-label">Label halaman</Label>
              <Input
                id="comp-label"
                placeholder="1 / 3"
                bind:value={label}
                oninput={onFieldChange}
              />
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="comp-line1">Baris 1</Label>
            <Textarea
              id="comp-line1"
              rows={2}
              placeholder="listrik Mac mini&#10;pas lagi kerja"
              bind:value={line1}
              oninput={onFieldChange}
            />
          </div>

          <div class="space-y-1.5">
            <Label for="comp-line2">Baris 2</Label>
            <Textarea
              id="comp-line2"
              rows={2}
              placeholder="diremote dari HP,&#10;AI-nya lagi ngoding"
              bind:value={line2}
              oninput={onFieldChange}
            />
          </div>

          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label>Tema kartu</Label>
              <div class="flex gap-1">
                {#each [{ id: 'dark', label: 'Gelap' }, { id: 'light', label: 'Terang' }, { id: 'paper', label: 'Kertas' }] as opt}
                  <button
                    type="button"
                    onclick={() => {
                      theme = opt.id as ComposeTheme;
                      onFieldChange();
                    }}
                    class="flex-1 h-8 rounded-md border text-xs font-medium transition-colors {theme === opt.id
                      ? 'border-primary bg-primary text-primary-foreground'
                      : 'border-border bg-background text-muted-foreground hover:text-foreground'}"
                  >
                    {opt.label}
                  </button>
                {/each}
              </div>
            </div>
            <div class="space-y-1.5">
              <Label>Rasio</Label>
              <div class="flex gap-1">
                {#each [{ id: '1:1', label: '1:1' }, { id: '4:5', label: '4:5' }] as rOpt}
                  <button
                    type="button"
                    onclick={() => {
                      ratio = rOpt.id as ComposeRatio;
                      onFieldChange();
                    }}
                    class="flex-1 h-8 rounded-md border text-xs font-medium transition-colors {ratio === rOpt.id
                      ? 'border-primary bg-primary text-primary-foreground'
                      : 'border-border bg-background text-muted-foreground hover:text-foreground'}"
                  >
                    {rOpt.label}
                  </button>
                {/each}
              </div>
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <Label>Warna aksen</Label>
              <button
                type="button"
                onclick={saveStylePreset}
                class="text-[11px] font-medium text-muted-foreground hover:text-foreground underline underline-offset-2"
              >
                Simpan gaya default
              </button>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              {#each accentPresets as p}
                <button
                  type="button"
                  onclick={() => {
                    accent = p.value;
                    onFieldChange();
                  }}
                  aria-label={`Warna ${p.label}`}
                  class="size-8 rounded-full border transition-transform {accent.toUpperCase() === p.value
                    ? 'ring-2 ring-foreground ring-offset-2 ring-offset-background scale-105'
                    : 'border-border'}"
                  style="background-color: {p.value};"
                ></button>
              {/each}
              <input
                type="color"
                bind:value={accent}
                oninput={onFieldChange}
                aria-label="Pilih warna aksen"
                class="size-8 rounded cursor-pointer border border-border bg-transparent p-0.5"
              />
            </div>
          </div>

          <div class="flex items-center justify-between gap-3 rounded-lg border border-border p-3">
            <div class="space-y-0.5">
              <Label for="comp-enhance" class="cursor-pointer">Tajamkan zoom (AI)</Label>
              <p class="text-xs text-muted-foreground">
                {enhancerAvailable
                  ? 'Memakai Real-ESRGAN, butuh beberapa detik.'
                  : 'Enhancer belum tersedia di server ini.'}
              </p>
            </div>
            <Switch
              id="comp-enhance"
              bind:checked={enhance}
              disabled={!enhancerAvailable}
              onCheckedChange={onFieldChange}
            />
          </div>

          <div class="space-y-2 pt-1">
            <Button
              type="button"
              class="w-full h-11 gap-2"
              disabled={saving}
              onclick={handleSaveComposed}
            >
              {#if saving}
                <Loader2 class="size-4 animate-spin" aria-hidden="true" />
                Menyimpan...
              {:else}
                <Save class="size-4" aria-hidden="true" />
                Simpan gambar
              {/if}
            </Button>

            {#if savedMedia}
              <Button
                type="button"
                variant="secondary"
                class="w-full h-11 gap-2"
                onclick={handleUseInThread}
              >
                <Check class="size-4" aria-hidden="true" />
                Pakai di utas
              </Button>
            {/if}
          </div>
        </Card.Content>
      </Card.Root>
    </div>
  {/if}

  {#if composedHistory.length > 0}
    <section class="space-y-3 pt-2">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-base font-semibold">Riwayat kartu komposer</h2>
          <p class="text-xs text-muted-foreground">Kartu 1:1 yang sudah pernah dibuat dan siap diunduh.</p>
        </div>
      </div>
      <div class="grid grid-cols-2 sm:grid-cols-4 md:grid-cols-6 gap-3">
        {#each composedHistory as item (item.id)}
          <div class="group relative aspect-square rounded-xl border border-border bg-muted/30 overflow-hidden">
            <img src={item.url} alt="" class="size-full object-cover" loading="lazy" />
            <a
              href={item.url}
              download={`utas-card-${item.id}.jpg`}
              class="absolute bottom-2 right-2 inline-flex size-7 items-center justify-center rounded-md bg-black/75 text-white opacity-0 transition-opacity group-hover:opacity-100"
              title="Unduh kartu"
              aria-label="Unduh kartu"
            >
              <Download class="size-3.5" />
            </a>
          </div>
        {/each}
      </div>
    </section>
  {/if}
</div>

<!-- AI Overlay Suggestion Dialog -->
<Dialog.Root bind:open={aiDialogOpen}>
  <Dialog.Content class="max-w-sm">
    <Dialog.Header>
      <Dialog.Title>Saran teks AI</Dialog.Title>
      <Dialog.Description>
        AI akan membaca screenshot dan menyarankan angka besar serta dua baris teks.
      </Dialog.Description>
    </Dialog.Header>
    <form onsubmit={handleAiOverlay} class="space-y-3">
      <div class="space-y-1.5">
        <Label for="ai-ov-brief">Konteks utas</Label>
        <Input
          id="ai-ov-brief"
          placeholder="Misal: Pemakaian listrik Mac mini saat remote"
          bind:value={aiBrief}
          disabled={aiLoading}
        />
      </div>
      <div class="space-y-1.5">
        <Label for="ai-ov-focus">Bagian yang ditandai</Label>
        <Input
          id="ai-ov-focus"
          placeholder="Misal: Angka watt 4,3 W di pojok kiri"
          bind:value={aiFocus}
          disabled={aiLoading}
        />
      </div>
      <Dialog.Footer class="gap-2">
        <Button type="button" variant="outline" onclick={() => (aiDialogOpen = false)}>
          Batal
        </Button>
        <Button type="submit" disabled={aiLoading} class="gap-1.5">
          {#if aiLoading}
            <Loader2 class="size-4 animate-spin" aria-hidden="true" />
            Memproses...
          {:else}
            Buat saran
          {/if}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Screenshot Picker -->
<Dialog.Root bind:open={pickerOpen}>
  <Dialog.Content class="max-w-md">
    <Dialog.Header>
      <Dialog.Title>Pilih screenshot</Dialog.Title>
      <Dialog.Description>Screenshot yang sudah diunggah sebelumnya.</Dialog.Description>
    </Dialog.Header>
    {#if workspace.mediaLoading && uploadedScreenshots.length === 0}
      <div class="grid grid-cols-3 gap-2 py-2">
        <Skeleton class="aspect-square rounded-lg" />
        <Skeleton class="aspect-square rounded-lg" />
        <Skeleton class="aspect-square rounded-lg" />
      </div>
    {:else if workspace.mediaError && uploadedScreenshots.length === 0}
      <div class="py-6 text-center space-y-2">
        <p class="text-sm text-destructive">{workspace.mediaError}</p>
        <Button type="button" variant="outline" size="sm" onclick={() => workspace.fetchMedia('upload')}>
          Coba lagi
        </Button>
      </div>
    {:else if uploadedScreenshots.length === 0}
      <p class="text-sm text-muted-foreground py-6 text-center">Belum ada screenshot diunggah.</p>
    {:else}
      <div class="space-y-2">
        <div class="grid grid-cols-3 gap-2 max-h-72 overflow-y-auto py-1">
          {#each uploadedScreenshots as m (m.id)}
            <button
              type="button"
              onclick={() => {
                selectSource(m);
                pickerOpen = false;
              }}
              class="aspect-square rounded-lg overflow-hidden border border-border hover:border-foreground transition-colors"
            >
              <img src={m.url} alt="" class="size-full object-cover" />
            </button>
          {/each}
        </div>
        {#if workspace.mediaMeta.page < workspace.mediaMeta.last_page}
          <div class="flex justify-center pt-1">
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="h-8 text-xs"
              disabled={workspace.mediaLoading}
              onclick={() => workspace.fetchMedia('upload', { page: workspace.mediaMeta.page + 1, append: true })}
            >
              {workspace.mediaLoading ? 'Memuat...' : `Muat lebih banyak (${uploadedScreenshots.length}/${workspace.mediaMeta.total})`}
            </Button>
          </div>
        {/if}
      </div>
    {/if}
  </Dialog.Content>
</Dialog.Root>
