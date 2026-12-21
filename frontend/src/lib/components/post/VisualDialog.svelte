<script lang="ts">
  import { untrack } from 'svelte';
  import { toast } from 'svelte-sonner';
  import { Loader2, Sparkles, Upload, Check, RefreshCw, Code2, Wand2 } from '@lucide/svelte';
  import { api, ApiError } from '$lib/api';
  import { workspace } from '$lib/workspace.svelte';
  import { designDocument, modeOptions, requestDesign, requestPicture, sizeOptions, uploadDesign, type Design } from '$lib/visuals';
  import type { Media, VisualMode, VisualSize } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Label } from '$lib/components/ui/label';
  import * as Dialog from '$lib/components/ui/dialog';

  let {
    open = $bindable(false),
    itemNumber = 1,
    text = '',
    hint = '',
    itemMedia = [],
    onattach
  }: {
    open?: boolean;
    itemNumber?: number;
    text?: string;
    hint?: string;
    itemMedia?: Media[];
    onattach: (media: Media) => void;
  } = $props();

  let mode = $state<VisualMode>('generate');
  let size = $state<VisualSize>('square');
  let instruction = $state('');
  let selected = $state<number[]>([]);
  let busy = $state(false);
  let attaching = $state(false);
  let uploading = $state(false);
  let result = $state<Media | null>(null);
  let design = $state<Design | null>(null);
  let showCode = $state(false);
  let revision = $state('');
  let fileInput: HTMLInputElement | null = $state(null);
  let previewWidth = $state(360);

  const candidates = $derived.by(() => {
    const seen = new Set<number>();
    const out: Media[] = [];
    for (const m of [...itemMedia, ...workspace.recentMedia]) {
      if (seen.has(m.id)) continue;
      seen.add(m.id);
      out.push(m);
    }
    return out.slice(0, 16);
  });
  const sources = $derived(candidates.filter((m) => selected.includes(m.id)));
  const needsSources = $derived(mode === 'edit' && sources.length === 0);
  const scale = $derived(design ? previewWidth / design.width : 1);

  $effect(() => {
    const isOpen = open;
    untrack(() => {
      if (isOpen) {
        void workspace.fetchMedia(undefined, { page: 1 }).catch(() => {});
        selected = itemMedia.slice(0, 1).map((m) => m.id);
        if (itemMedia.length > 0 && mode === 'generate') mode = 'edit';
        return;
      }
      result = null;
      design = null;
      instruction = '';
      revision = '';
      showCode = false;
    });
  });

  function toggle(id: number) {
    selected = selected.includes(id) ? selected.filter((x) => x !== id) : [...selected, id].slice(-4);
  }

  async function handleFiles(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    if (!input.files?.length) return;
    uploading = true;
    try {
      for (const file of Array.from(input.files)) {
        const fd = new FormData();
        fd.append('file', file);
        const res = await api.postForm<{ media: Media }>('/api/media', fd);
        workspace.rememberMedia(res.media);
        selected = [...selected, res.media.id].slice(-4);
      }
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengunggah foto.');
    } finally {
      uploading = false;
      input.value = '';
    }
  }

  async function generate() {
    busy = true;
    try {
      const req = { text, hint, instruction, size, sources };
      if (mode === 'html') {
        design = await requestDesign(req);
        result = null;
      } else {
        result = await requestPicture(mode, req);
        design = null;
      }
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'AI gagal membuat gambar.');
    } finally {
      busy = false;
    }
  }

  async function revise() {
    if (!design || !revision.trim()) return;
    busy = true;
    try {
      design = await requestDesign({ text, hint, instruction: revision, size, sources }, design.html);
      revision = '';
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'AI gagal merevisi desain.');
    } finally {
      busy = false;
    }
  }

  async function attach() {
    attaching = true;
    try {
      const media = design ? await uploadDesign(design) : result;
      if (!media) return;
      onattach(media);
      toast.success(`Gambar dipasang di item ${itemNumber}.`);
      open = false;
    } catch (err) {
      toast.error(err instanceof ApiError || err instanceof Error ? err.message : 'Gagal memasang gambar.');
    } finally {
      attaching = false;
    }
  }
</script>

<Dialog.Root bind:open>
  <Dialog.Content class="sm:max-w-3xl max-h-[92dvh] overflow-y-auto">
    <Dialog.Header>
      <Dialog.Title>Gambar untuk item {itemNumber}</Dialog.Title>
      <Dialog.Description>Pilih cara membuatnya. Hasilnya bisa dicek dulu sebelum dipasang.</Dialog.Description>
    </Dialog.Header>

    <div class="grid gap-5 md:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] [&>*]:min-w-0">
      <div class="space-y-4">
        <div class="grid grid-cols-3 gap-1 rounded-lg bg-muted p-1" role="radiogroup" aria-label="Cara membuat gambar">
          {#each modeOptions as opt (opt.value)}
            <button
              type="button"
              role="radio"
              aria-checked={mode === opt.value}
              onclick={() => (mode = opt.value)}
              class="rounded-md px-2 py-1.5 text-xs font-medium transition-colors {mode === opt.value ? 'bg-background shadow-sm' : 'text-muted-foreground hover:text-foreground'}"
            >{opt.label}</button>
          {/each}
        </div>
        <p class="text-xs text-muted-foreground -mt-2">{modeOptions.find((o) => o.value === mode)?.hint}</p>

        {#if hint}
          <div class="rounded-lg bg-muted/60 px-3 py-2 text-xs text-muted-foreground">Saran gambar: {hint}</div>
        {/if}

        {#if mode !== 'generate'}
          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <Label>Foto {mode === 'edit' ? 'yang diolah' : '(opsional)'}</Label>
              <input bind:this={fileInput} type="file" accept="image/jpeg,image/png,image/webp" multiple class="hidden" onchange={handleFiles} />
              <Button type="button" variant="outline" size="sm" class="h-7 gap-1 text-xs" disabled={uploading} onclick={() => fileInput?.click()}>
                {#if uploading}<Loader2 class="size-3.5 animate-spin" />{:else}<Upload class="size-3.5" />{/if}
                Unggah
              </Button>
            </div>
            {#if candidates.length === 0}
              <p class="text-xs text-muted-foreground">Belum ada foto. Unggah screenshot atau foto Anda.</p>
            {:else}
              <div class="grid grid-cols-4 gap-2">
                {#each candidates as m (m.id)}
                  <button
                    type="button"
                    onclick={() => toggle(m.id)}
                    aria-pressed={selected.includes(m.id)}
                    class="relative aspect-square overflow-hidden rounded-md border-2 transition-colors {selected.includes(m.id) ? 'border-brand' : 'border-transparent hover:border-border'}"
                  >
                    <img src={m.url} alt="" class="size-full object-cover" loading="lazy" />
                    {#if selected.includes(m.id)}
                      <span class="absolute right-1 top-1 rounded-full bg-brand p-0.5 text-zinc-950"><Check class="size-3" /></span>
                    {/if}
                  </button>
                {/each}
              </div>
            {/if}
          </div>
        {/if}

        <div class="space-y-1.5">
          <Label for="visual-instruction">Arahan (opsional)</Label>
          <Textarea
            id="visual-instruction"
            rows={3}
            bind:value={instruction}
            placeholder={mode === 'html' ? 'Mis. angka 4,3 W besar di tengah, latar krem, zoom bagian daya' : mode === 'edit' ? 'Mis. zoom ke angka CPU 7%, sorot dengan kotak kuning' : 'Mis. mac mini di meja kayu, cahaya sore, dari atas'}
          />
        </div>

        <div class="flex flex-wrap items-center gap-2">
          {#each sizeOptions as opt (opt.value)}
            <button
              type="button"
              onclick={() => (size = opt.value)}
              class="rounded-full border px-3 py-1 text-xs transition-colors {size === opt.value ? 'border-foreground bg-foreground text-background' : 'hover:border-foreground/40'}"
            >{opt.label}</button>
          {/each}
        </div>

        <Button class="w-full gap-2" onclick={generate} disabled={busy || needsSources}>
          {#if busy}<Loader2 class="size-4 animate-spin" />{:else}<Sparkles class="size-4" />{/if}
          {result || design ? 'Buat ulang' : mode === 'html' ? 'Susun desain' : 'Buat gambar'}
        </Button>
        {#if needsSources}
          <p class="text-xs text-muted-foreground -mt-2">Pilih minimal satu foto untuk diolah.</p>
        {/if}
      </div>

      <div class="space-y-3">
        <div class="rounded-xl border bg-muted/40 min-h-64 flex items-center justify-center overflow-hidden" bind:clientWidth={previewWidth}>
          {#if busy && !design && !result}
            <div class="flex flex-col items-center gap-2 py-16 text-xs text-muted-foreground">
              <Loader2 class="size-5 animate-spin" />
              {mode === 'html' ? 'AI sedang menyusun desain...' : 'AI sedang membuat gambar, bisa sampai 1 menit...'}
            </div>
          {:else if design}
            <div class="relative w-full" style="height: {design.height * scale}px">
              <iframe
                title="Pratinjau desain"
                sandbox="allow-same-origin"
                srcdoc={designDocument(design.html)}
                class="absolute left-0 top-0 origin-top-left border-0 bg-white"
                style="width: {design.width}px; height: {design.height}px; transform: scale({scale})"
              ></iframe>
            </div>
          {:else if result}
            <img src={result.url} alt="Hasil gambar AI" class="w-full h-auto" />
          {:else}
            <p class="px-6 py-16 text-center text-xs text-muted-foreground">Hasil muncul di sini.</p>
          {/if}
        </div>

        {#if design}
          <div class="flex gap-2">
            <Textarea rows={2} bind:value={revision} placeholder="Minta revisi, mis. judul lebih kecil, latar gelap" class="resize-none text-sm" />
            <Button variant="outline" class="shrink-0 self-stretch gap-1.5" onclick={revise} disabled={busy || !revision.trim()}>
              {#if busy}<Loader2 class="size-4 animate-spin" />{:else}<Wand2 class="size-4" />{/if}
              Revisi
            </Button>
          </div>
          <button type="button" class="inline-flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground" onclick={() => (showCode = !showCode)}>
            <Code2 class="size-3.5" />
            {showCode ? 'Tutup HTML' : 'Edit HTML langsung'}
          </button>
          {#if showCode}
            <Textarea rows={10} bind:value={design.html} class="font-mono text-[11px] leading-snug" spellcheck="false" />
          {/if}
        {/if}

        {#if design || result}
          <Button class="w-full gap-2" onclick={attach} disabled={attaching || busy}>
            {#if attaching}<Loader2 class="size-4 animate-spin" />{:else}<Check class="size-4" />{/if}
            Pasang di item {itemNumber}
          </Button>
          <Button variant="ghost" size="sm" class="w-full gap-1.5 text-xs" onclick={generate} disabled={busy}>
            <RefreshCw class="size-3.5" /> Coba versi lain
          </Button>
        {/if}
      </div>
    </div>
  </Dialog.Content>
</Dialog.Root>
