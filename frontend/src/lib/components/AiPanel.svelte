<script lang="ts">
  import { Loader2, Upload, X, Sparkles, ArrowRight } from '@lucide/svelte';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { workspace } from '$lib/workspace.svelte';
  import type { AiThreadResponse, Media, VisualMode, VisualSize } from '$lib/types';
  import { modeOptions, sizeOptions } from '$lib/visuals';
  import { Switch } from '$lib/components/ui/switch';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Label } from '$lib/components/ui/label';

  let {
    disabled = false,
    initialBrief = '',
    onApplyDraft,
    onApplyHook
  }: {
    disabled?: boolean;
    initialBrief?: string;
    onApplyDraft: (res: AiThreadResponse) => void;
    onApplyHook: (hook: string) => void;
  } = $props();

  let brief = $state('');
  let facts = $state('');
  let count = $state(6);

  $effect(() => {
    if (initialBrief && !brief) {
      brief = initialBrief;
    }
  });
  let selectedMedia = $state<Media[]>([]);
  let hooks = $state<string[]>([]);
  let generating = $state(false);
  let uploading = $state(false);
  let fileInput: HTMLInputElement | null = $state(null);
  let withVisuals = $state(false);
  let visualMode = $state<VisualMode>('generate');
  let visualSize = $state<VisualSize>('square');
  let useTopHooks = $state(false);
  const visualBlocked = $derived(withVisuals && visualMode === 'edit' && selectedMedia.length === 0);

  async function handleFileChange(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const files = input.files;
    if (!files || files.length === 0) return;

    uploading = true;
    try {
      for (const file of Array.from(files)) {
        const fd = new FormData();
        fd.append('file', file);
        const res = await api.postForm<{ media: Media }>('/api/media', fd);
        workspace.rememberMedia(res.media);
        selectedMedia = [...selectedMedia, res.media];
      }
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengunggah gambar.');
    } finally {
      uploading = false;
      input.value = '';
    }
  }

  function removeMedia(id: number) {
    selectedMedia = selectedMedia.filter((m) => m.id !== id);
  }

  async function handleGenerate(e: SubmitEvent) {
    e.preventDefault();
    if (!brief.trim()) {
      toast.error('Isi topik atau brief utas.');
      return;
    }
    generating = true;
    try {
      const clampedCount = Math.min(10, Math.max(2, Number(count) || 6));
      const res = await api.post<AiThreadResponse>('/api/ai/thread', {
        brief: brief.trim(),
        facts: facts.trim(),
        count: clampedCount,
        media_ids: selectedMedia.map((m) => m.id),
        use_top_hooks: useTopHooks
      });
      hooks = res.hooks ?? [];
      res.visuals = withVisuals ? { mode: visualMode, size: visualSize, sources: [...selectedMedia] } : null;
      onApplyDraft(res);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membuat draf.');
    } finally {
      generating = false;
    }
  }
</script>

<div class="space-y-4">
  <form onsubmit={handleGenerate} class="space-y-3.5">
    <div class="space-y-1.5">
      <Label for="ai-brief">Brief utas</Label>
      <Textarea
        id="ai-brief"
        rows={3}
        placeholder="Ceritakan topik utas dengan kata-kata Anda sendiri..."
        bind:value={brief}
        disabled={disabled || generating}
      />
    </div>

    <div class="space-y-1.5">
      <Label for="ai-facts">Fakta atau poin penting (opsional)</Label>
      <Textarea
        id="ai-facts"
        rows={3}
        placeholder="- Daya idle 4,3 W&#10;- Remote lewat Tailscale"
        bind:value={facts}
        disabled={disabled || generating}
      />
    </div>

    <div class="flex items-center justify-between gap-2 rounded-lg border border-border px-3 py-2">
      <div>
        <p class="text-xs font-medium">Ikuti gaya hook utas terbaikku</p>
        <p class="text-[11px] text-muted-foreground">Ambil 5 hook dengan views tertinggi sebagai referensi</p>
      </div>
      <Switch bind:checked={useTopHooks} disabled={disabled || generating} />
    </div>

    <div class="space-y-1.5">
      <Label for="ai-count">Jumlah item (2-10)</Label>
      <Input
        id="ai-count"
        type="number"
        min={2}
        max={10}
        bind:value={count}
        disabled={disabled || generating}
        class="w-28"
      />
    </div>

    <div class="space-y-2">
      <div class="flex items-center justify-between">
        <Label>Screenshot referensi (opsional)</Label>
        <input
          bind:this={fileInput}
          type="file"
          accept="image/jpeg,image/png,image/webp"
          multiple
          class="hidden"
          onchange={handleFileChange}
        />
        <Button
          type="button"
          variant="outline"
          size="sm"
          disabled={disabled || uploading || generating}
          onclick={() => fileInput?.click()}
          class="gap-1.5 h-8"
        >
          {#if uploading}
            <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
          {:else}
            <Upload class="size-3.5" aria-hidden="true" />
          {/if}
          Unggah
        </Button>
      </div>

      {#if selectedMedia.length > 0}
        <div class="flex flex-wrap gap-2">
          {#each selectedMedia as m (m.id)}
            <div class="relative group">
              <img
                src={m.url}
                alt="Referensi"
                width="56"
                height="56"
                class="size-14 rounded-md object-cover border border-border"
              />
              <button
                type="button"
                onclick={() => removeMedia(m.id)}
                class="absolute -top-1.5 -right-1.5 size-5 rounded-full bg-zinc-900 text-white flex items-center justify-center shadow"
                aria-label="Hapus referensi"
              >
                <X class="size-3" aria-hidden="true" />
              </button>
            </div>
          {/each}
        </div>
      {/if}
    </div>

    <div class="rounded-lg border p-3 space-y-3">
      <div class="flex items-center justify-between gap-3">
        <div>
          <Label for="ai-visuals">Sekalian buat gambar</Label>
          <p class="text-[11px] text-muted-foreground mt-0.5">Satu gambar per item, dibuat setelah draf jadi.</p>
        </div>
        <Switch id="ai-visuals" bind:checked={withVisuals} disabled={disabled || generating} />
      </div>
      {#if withVisuals}
        <div class="grid grid-cols-3 gap-1 rounded-md bg-muted p-1" role="radiogroup" aria-label="Cara membuat gambar">
          {#each modeOptions as opt (opt.value)}
            <button
              type="button"
              role="radio"
              aria-checked={visualMode === opt.value}
              onclick={() => (visualMode = opt.value)}
              class="rounded px-1.5 py-1 text-[11px] font-medium transition-colors {visualMode === opt.value ? 'bg-background shadow-sm' : 'text-muted-foreground hover:text-foreground'}"
            >{opt.label}</button>
          {/each}
        </div>
        <p class="text-[11px] text-muted-foreground">
          {modeOptions.find((o) => o.value === visualMode)?.hint}
          {#if visualMode !== 'generate'} Memakai screenshot referensi di atas.{/if}
        </p>
        <div class="flex flex-wrap gap-1.5">
          {#each sizeOptions as opt (opt.value)}
            <button
              type="button"
              onclick={() => (visualSize = opt.value)}
              class="rounded-full border px-2.5 py-0.5 text-[11px] transition-colors {visualSize === opt.value ? 'border-foreground bg-foreground text-background' : 'hover:border-foreground/40'}"
            >{opt.label}</button>
          {/each}
        </div>
        {#if visualBlocked}
          <p class="text-[11px] text-destructive">Unggah screenshot referensi dulu untuk mode Olah foto saya.</p>
        {/if}
      {/if}
    </div>

    <Button type="submit" class="w-full h-10 gap-2" disabled={disabled || generating || visualBlocked}>
      {#if generating}
        <Loader2 class="size-4 animate-spin" aria-hidden="true" />
        Menyusun draf...
      {:else}
        <Sparkles class="size-4" aria-hidden="true" />
        Buat draf
      {/if}
    </Button>
  </form>

  {#if hooks.length > 0}
    <div class="pt-3 border-t border-border space-y-2">
      <p class="text-xs font-medium text-muted-foreground">Alternatif hook untuk item 1</p>
      <div class="space-y-2">
        {#each hooks as hook, i}
          <button
            type="button"
            disabled={disabled}
            onclick={() => onApplyHook(hook)}
            class="w-full text-left rounded-lg border border-border bg-muted/40 hover:bg-muted p-2.5 text-xs leading-relaxed transition-colors group"
          >
            <div class="flex items-start justify-between gap-2">
              <span>{hook}</span>
              <span class="inline-flex items-center gap-1 text-[11px] font-medium text-foreground shrink-0 opacity-70 group-hover:opacity-100">
                Pakai <ArrowRight class="size-3" aria-hidden="true" />
              </span>
            </div>
          </button>
        {/each}
      </div>
    </div>
  {/if}
</div>
