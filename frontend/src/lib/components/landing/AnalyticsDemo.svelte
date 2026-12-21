<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Pause, Play } from '@lucide/svelte';
  import { inview, prefersReducedMotion } from '$lib/inview';

  const kpis = [
    { label: 'Tayangan', target: 1420 },
    { label: 'Suka', target: 86 },
    { label: 'Balasan', target: 19 },
    { label: 'Pengikut baru', target: 24 }
  ];

  const dayNames = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

  const curvePoints = [
    { x: 10, y: 74, day: 'Sen', views: 120 },
    { x: 64, y: 62, day: 'Sel', views: 165 },
    { x: 118, y: 48, day: 'Rab', views: 210 },
    { x: 172, y: 52, day: 'Kam', views: 195 },
    { x: 226, y: 26, day: 'Jum', views: 270 },
    { x: 280, y: 22, day: 'Sab', views: 295 },
    { x: 334, y: 12, day: 'Min', views: 345 }
  ];

  // Smooth Catmull-Rom-like cubic bezier path
  const splinePath =
    'M 10 74 C 37 74, 37 62, 64 62 C 91 62, 91 48, 118 48 C 145 48, 145 52, 172 52 C 199 52, 199 26, 226 26 C 253 26, 253 22, 280 22 C 307 22, 307 12, 334 12';
  const areaPath = `${splinePath} L 334 84 L 10 84 Z`;

  // Deterministic 7x24 illustrative intensity matrix (0..3)
  const heatmapRows = Array.from({ length: 7 }, (_, r) =>
    Array.from({ length: 24 }, (_, c) => {
      const eveningPeak = c >= 18 && c <= 21;
      const lunchPeak = c >= 11 && c <= 13;
      const score = (r * 7 + c * 5) % 10;
      if (eveningPeak && score > 2) return 3;
      if (eveningPeak || (lunchPeak && score > 3)) return 2;
      if (c >= 7 && c <= 22 && score > 4) return 1;
      return 0;
    })
  );

  let progress = $state(0);
  let visible = $state(false);
  let reduced = $state(false);
  let paused = $state(false);
  let hoveredIdx = $state<number | null>(null);
  let hoveredCell = $state<{ day: string; hour: number; level: number } | null>(null);
  let timer: ReturnType<typeof setInterval> | undefined;

  function startLoop() {
    if (timer || reduced) return;
    timer = setInterval(() => {
      if (!visible || paused) return;
      if (progress < 135) {
        progress += 2;
      } else {
        progress = 0;
      }
    }, 55);
  }

  onMount(() => {
    reduced = prefersReducedMotion();
    if (reduced) {
      progress = 100;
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

  function togglePlay() {
    paused = !paused;
  }

  const clamped = $derived(Math.min(100, progress));
  const activePoint = $derived.by(() => {
    if (hoveredIdx !== null) return curvePoints[hoveredIdx];
    const idx = Math.min(
      curvePoints.length - 1,
      Math.floor((clamped / 100) * (curvePoints.length - 1))
    );
    return curvePoints[idx];
  });

  function heatColor(level: number, revealed: boolean): string {
    if (!revealed) return 'bg-muted/30 opacity-30';
    if (level === 3) return 'bg-brand opacity-100';
    if (level === 2) return 'bg-brand/60 opacity-100';
    if (level === 1) return 'bg-muted-foreground/35 opacity-100';
    return 'bg-muted/60 opacity-100';
  }

  function levelText(level: number): string {
    if (level === 3) return 'Sangat ramai';
    if (level === 2) return 'Ramai';
    if (level === 1) return 'Sedang';
    return 'Sepi';
  }
</script>

<div
  use:inview={handleVisibility}
  class="w-full rounded-2xl border border-border bg-card p-5 sm:p-6 shadow-lg space-y-5"
  aria-label="Simulasi dasbor analitik Threads"
>
  <!-- Top Bar -->
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div>
      <p class="text-sm font-semibold">Ringkasan Performa 7 Hari</p>
      <p class="text-xs text-muted-foreground">Sinkronisasi otomatis tiap 3 jam dari Threads API</p>
    </div>

    <div class="flex items-center gap-2">
      <span class="rounded-md border border-border bg-muted px-2.5 py-1 text-[11px] font-medium text-muted-foreground">
        Simulasi tampilan
      </span>
      {#if !reduced}
        <button
          type="button"
          onclick={togglePlay}
          class="inline-flex items-center gap-1.5 h-7 px-2.5 rounded-md border border-border bg-background text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
          aria-label={paused ? 'Putar simulasi analitik' : 'Jeda simulasi analitik'}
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

  <!-- 4 Illustrative KPI tiles -->
  <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
    {#each kpis as k}
      {@const val = Math.round((k.target * clamped) / 100)}
      <div class="rounded-xl border border-border/70 bg-background/80 p-3">
        <p class="text-xs text-muted-foreground">{k.label}</p>
        <p class="mt-1 text-lg sm:text-xl font-semibold tabular-nums">
          {new Intl.NumberFormat('id-ID').format(val)}
        </p>
      </div>
    {/each}
  </div>

  <!-- 2-Column Visuals on Desktop: Spline Chart + 7x24 Heatmap -->
  <div class="grid grid-cols-1 gap-4 lg:grid-cols-2">
    <!-- Spline Area Chart -->
    <div class="min-w-0 rounded-xl border border-border/70 bg-background/80 p-3.5 space-y-2">
      <div class="flex items-center justify-between text-xs">
        <span class="font-medium text-foreground">Tren tayangan harian</span>
        <span class="font-mono text-[11px] text-muted-foreground tabular-nums">
          {activePoint.day}: {activePoint.views} tayangan
        </span>
      </div>

      <svg viewBox="0 0 344 92" class="w-full h-28 overflow-visible" role="img" aria-label="Grafik tren tayangan harian">
        <defs>
          <linearGradient id="utas-spline-grad" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stop-color="#FFCC00" stop-opacity="0.32" />
            <stop offset="100%" stop-color="#FFCC00" stop-opacity="0.0" />
          </linearGradient>
        </defs>

        <line x1="8" y1="84" x2="336" y2="84" stroke="currentColor" class="text-border" stroke-width="1" />
        <line x1="8" y1="48" x2="336" y2="48" stroke="currentColor" class="text-border/50" stroke-dasharray="3 3" stroke-width="1" />

        <path
          d={areaPath}
          fill="url(#utas-spline-grad)"
          class="transition-opacity duration-500"
          style="opacity: {clamped > 10 ? 1 : 0};"
        />

        <path
          d={splinePath}
          fill="none"
          stroke="#FFCC00"
          stroke-width="2.5"
          stroke-linecap="round"
          stroke-dasharray="420"
          stroke-dashoffset={420 - (420 * clamped) / 100}
        />

        <!-- Interactive points -->
        {#each curvePoints as pt, i}
          <g>
            <circle
              cx={pt.x}
              cy={pt.y}
              r="12"
              fill="transparent"
              role="presentation"
              class="cursor-pointer"
              onmouseenter={() => (hoveredIdx = i)}
              onmouseleave={() => (hoveredIdx = null)}
              onclick={() => (hoveredIdx = hoveredIdx === i ? null : i)}
            />
            <circle
              cx={pt.x}
              cy={pt.y}
              r={activePoint.day === pt.day ? 4 : 2.5}
              fill={activePoint.day === pt.day ? '#FFCC00' : 'currentColor'}
              class={activePoint.day === pt.day ? '' : 'text-muted-foreground/50'}
            />
          </g>
        {/each}

        <!-- Active ring -->
        <circle
          cx={activePoint.x}
          cy={activePoint.y}
          r="8"
          fill="#FFCC00"
          fill-opacity="0.22"
          class="pointer-events-none transition-all duration-150"
        />
      </svg>

      <div class="flex items-center justify-between text-[10px] font-mono text-muted-foreground px-1">
        {#each curvePoints as pt}
          <span>{pt.day}</span>
        {/each}
      </div>
    </div>

    <!-- 7x24 Best-hours Heatmap -->
    <div class="min-w-0 rounded-xl border border-border/70 bg-background/80 p-3.5 space-y-2.5">
      <div class="flex items-center justify-between text-xs gap-2">
        <span class="font-medium text-foreground">Peta jam terbaik (7 × 24)</span>
        <span class="font-mono text-[11px] text-muted-foreground tabular-nums">
          {#if hoveredCell}
            {hoveredCell.day} {String(hoveredCell.hour).padStart(2, '0')}:00 · {levelText(hoveredCell.level)}
          {:else}
            Puncak 19:00 – 21:00
          {/if}
        </span>
      </div>

      <div class="space-y-1">
        {#each heatmapRows as row, r}
          <div class="grid grid-cols-[26px_minmax(0,1fr)] items-center gap-1.5">
            <span class="text-[10px] font-mono text-muted-foreground">{dayNames[r]}</span>
            <div class="grid grid-cols-24 gap-0.5 min-w-0">
              {#each row as cell, c}
                {@const cellThreshold = ((r * 24 + c) / (7 * 24)) * 95}
                <span
                  role="presentation"
                  onmouseenter={() => (hoveredCell = { day: dayNames[r], hour: c, level: cell })}
                  onmouseleave={() => (hoveredCell = null)}
                  onclick={() => (hoveredCell = { day: dayNames[r], hour: c, level: cell })}
                  class="h-2.5 rounded-[2px] transition-colors duration-200 cursor-pointer {heatColor(
                    cell,
                    clamped >= cellThreshold
                  )}"
                ></span>
              {/each}
            </div>
          </div>
        {/each}
      </div>

      <div class="grid grid-cols-[26px_minmax(0,1fr)] items-center gap-1.5 pt-0.5">
        <span></span>
        <div class="flex items-center justify-between text-[10px] font-mono text-muted-foreground">
          <span>00:00</span>
          <span>06:00</span>
          <span>12:00</span>
          <span>18:00</span>
          <span>23:00</span>
        </div>
      </div>
    </div>
  </div>
</div>
