<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Check, Pause, Play, RotateCcw } from '@lucide/svelte';
  import { inview, prefersReducedMotion } from '$lib/inview';

  const days = [
    { name: 'Sen', num: 15, active: false },
    { name: 'Sel', num: 16, active: false },
    { name: 'Rab', num: 17, active: false },
    { name: 'Kam', num: 18, active: true },
    { name: 'Jum', num: 19, active: false }
  ];

  const chainItems = [
    { part: '1/3', label: 'Pembuka: hasil ukur daya Mac mini selama 7 hari', offset: '19:00' },
    { part: '2/3', label: 'Balasan: pengaturan mode hemat daya & cron malam', offset: '19:00' },
    { part: '3/3', label: 'Penutup: ringkasan log harian dan catatan suhu', offset: '19:01' }
  ];

  // step: 0=queued, 1=publishing 1/3, 2=1/3 done & 2/3 publishing, 3=2/3 done & 3/3 publishing, 4..5=all published
  let step = $state(0);
  let simulateRetry = $state(false);
  let visible = $state(false);
  let reduced = $state(false);
  let paused = $state(false);
  let timer: ReturnType<typeof setInterval> | undefined;

  function startLoop() {
    if (timer || reduced) return;
    step = 1;
    timer = setInterval(() => {
      if (!visible || paused) return;
      step = step >= 6 ? 0 : step + 1;
    }, 950);
  }

  onMount(() => {
    reduced = prefersReducedMotion();
    if (reduced) {
      step = 4;
    }
  });

  onDestroy(() => {
    if (timer) clearInterval(timer);
  });

  function handleVisibility(isVis: boolean) {
    visible = isVis;
    if (isVis && !reduced) {
      startLoop();
    }
  }

  function itemStatus(idx: number): 'done' | 'failed' | 'sending' | 'queued' {
    if (simulateRetry) {
      if (idx === 0) return 'done';
      if (idx === 1) return step >= 4 ? 'done' : 'failed';
      return step >= 5 ? 'done' : step === 4 ? 'sending' : 'queued';
    }
    if (step >= idx + 2) return 'done';
    if (step === idx + 1) return 'sending';
    return 'queued';
  }

  function toggleRetryDemo() {
    simulateRetry = !simulateRetry;
    step = simulateRetry ? 2 : 1;
    paused = false;
  }

  function togglePlay() {
    paused = !paused;
  }
</script>

<div
  use:inview={handleVisibility}
  class="w-full rounded-2xl border border-border bg-card p-4 sm:p-5 shadow-lg space-y-4 relative overflow-hidden"
  aria-label="Simulasi penjadwalan rantai balasan Threads"
>
  <!-- Header -->
  <div class="flex flex-wrap items-center justify-between gap-2 pb-3 border-b border-border/70">
    <div>
      <p class="text-sm font-semibold">Antrean Terbit · Kamis, 18 Des</p>
      <p class="text-xs text-muted-foreground">Zona waktu Asia/Jakarta · Cron tiap 1 menit</p>
    </div>

    <div class="inline-flex items-center gap-2 rounded-md border border-border bg-muted/50 px-2.5 py-1 text-xs font-mono">
      <svg class="size-3.5 text-foreground" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <circle cx="12" cy="12" r="9" />
        <line
          x1="12"
          y1="12"
          x2="12"
          y2="7"
          stroke-linecap="round"
          class="origin-center transition-transform duration-700"
          style="transform: rotate({step >= 1 ? 210 : 90}deg);"
        />
        <line x1="12" y1="12" x2="15.5" y2="12" stroke-linecap="round" />
      </svg>
      <span class="tabular-nums font-medium">{step >= 1 ? '19:00 WIB' : '18:59 WIB'}</span>
    </div>
  </div>

  <!-- Mini 5-day calendar bar -->
  <div class="grid grid-cols-5 gap-1.5">
    {#each days as d}
      <div
        class="min-w-0 rounded-lg border px-1.5 sm:px-2 py-1.5 text-center transition-colors {d.active
          ? 'border-brand bg-brand/15 text-foreground'
          : 'border-border/60 bg-background/60 text-muted-foreground'}"
      >
        <div class="text-[10px]">{d.name}</div>
        <div class="text-xs font-semibold tabular-nums">{d.num}</div>
      </div>
    {/each}
  </div>

  <!-- Reply chain queue -->
  <div class="space-y-2">
    {#each chainItems as item, idx}
      {@const status = itemStatus(idx)}
      <div
        class="flex items-center gap-3 rounded-xl border p-2.5 transition-all duration-300 {status === 'done'
          ? 'border-emerald-500/40 bg-emerald-500/8'
          : status === 'failed'
            ? 'border-destructive/50 bg-destructive/8'
            : status === 'sending'
              ? 'border-brand bg-brand/12'
              : 'border-border/70 bg-background/70'}"
      >
        <span class="font-mono text-[11px] font-semibold px-2 py-0.5 rounded bg-muted text-foreground shrink-0">
          {item.part}
        </span>

        <div class="min-w-0 flex-1">
          <p class="text-xs font-medium truncate text-foreground">{item.label}</p>
          <p class="text-[11px] text-muted-foreground font-mono">
            {#if status === 'done'}
              Terbit ke Threads · {item.offset}
            {:else if status === 'failed'}
              Gagal sementara · siap lanjut dari item 2/3
            {:else if status === 'sending'}
              Mengirim balasan berantai...
            {:else}
              Menunggu giliran rantai
            {/if}
          </p>
        </div>

        <span class="shrink-0">
          {#if status === 'done'}
            <span class="inline-flex size-6 items-center justify-center rounded-full bg-emerald-500/20 text-emerald-700 dark:text-emerald-300">
              <Check class="size-3.5" aria-hidden="true" />
            </span>
          {:else if status === 'failed'}
            <span class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-medium bg-destructive/15 text-destructive">
              Ulang 2/3
            </span>
          {:else if status === 'sending'}
            <span class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] font-medium bg-brand text-brand-foreground">
              Proses
            </span>
          {:else}
            <span class="inline-flex items-center rounded px-1.5 py-0.5 text-[10px] text-muted-foreground bg-muted">
              Antre
            </span>
          {/if}
        </span>
      </div>
    {/each}
  </div>

  <!-- Interactive controls -->
  <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
    <button
      type="button"
      onclick={toggleRetryDemo}
      class="inline-flex items-center gap-1.5 h-8 px-3 rounded-md border border-border bg-background text-xs font-medium text-foreground hover:bg-muted transition-colors"
    >
      <RotateCcw class="size-3" aria-hidden="true" />
      <span>{simulateRetry ? 'Kembali ke mode normal' : 'Simulasi lanjut item gagal'}</span>
    </button>

    {#if !reduced}
      <button
        type="button"
        onclick={togglePlay}
        class="inline-flex items-center gap-1.5 h-8 px-2.5 rounded-md border border-border bg-background text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
        aria-label={paused ? 'Putar simulasi jadwal' : 'Jeda simulasi jadwal'}
      >
        {#if paused}
          <Play class="size-3" aria-hidden="true" />
          <span>Putar</span>
        {:else}
          <Pause class="size-3" aria-hidden="true" />
          <span>Jeda</span>
        {/if}
      </button>
    {/if}
  </div>
</div>
