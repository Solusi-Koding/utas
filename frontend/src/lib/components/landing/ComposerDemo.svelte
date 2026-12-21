<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Pause, Play } from '@lucide/svelte';
  import { inview, prefersReducedMotion } from '$lib/inview';

  const stepLabels = [
    { id: 0, label: 'Screenshot' },
    { id: 1, label: 'Tandai' },
    { id: 2, label: 'Zoom' },
    { id: 3, label: 'Real-ESRGAN' },
    { id: 4, label: 'Kartu 1:1' }
  ];

  let phase = $state(0);
  let visible = $state(false);
  let reduced = $state(false);
  let paused = $state(false);
  let timer: ReturnType<typeof setInterval> | undefined;

  function startLoop() {
    if (timer || reduced) return;
    phase = 1;
    timer = setInterval(() => {
      if (!visible || paused) return;
      phase = phase >= 6 ? 0 : phase + 1;
    }, 1000);
  }

  onMount(() => {
    reduced = prefersReducedMotion();
    if (reduced) {
      phase = 4;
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

  function selectStep(targetPhase: number) {
    paused = true;
    phase = targetPhase;
  }

  function togglePlay() {
    paused = !paused;
  }

  const activeTab = $derived(Math.min(4, phase));
</script>

<div use:inview={handleVisibility} class="mx-auto w-full max-w-[440px] space-y-3">
  <!-- 1:1 Dark Canvas (min-h on mobile so content never clips, 1:1 square on sm+) -->
  <div
    class="min-h-[370px] sm:aspect-square w-full rounded-2xl border border-zinc-800 bg-zinc-950 text-white p-4 sm:p-5 flex flex-col justify-between gap-4 relative overflow-hidden shadow-2xl"
    aria-label="Simulasi komposer gambar 1:1"
  >
    <!-- Canvas top bar -->
    <div class="flex items-center justify-between text-[10px] font-mono text-zinc-400">
      <span class="inline-flex items-center gap-2">
        <span class="size-1.5 rounded-full bg-brand"></span>
        <span>1080 × 1080 · JPEG</span>
      </span>
      <span class="rounded bg-zinc-900 border border-zinc-800 px-2 py-0.5 text-zinc-200">
        {phase >= 3 ? 'Real-ESRGAN 4x' : 'Pratinjau Kanvas'}
      </span>
    </div>

    <!-- Main visual stage -->
    <div class="relative grid grid-cols-[minmax(0,1.08fr)_minmax(0,1fr)] gap-2.5 sm:gap-3 items-center">
      <!-- Left: Clean System Monitor Screenshot Card -->
      <div class="min-w-0 rounded-xl border border-zinc-800 bg-zinc-900/95 p-2.5 shadow-inner relative">
        <div class="flex items-center justify-between border-b border-zinc-800 pb-1.5 mb-1.5 text-[8.5px] font-mono text-zinc-400">
          <span>mac-mini.local</span>
          <span class="rounded bg-emerald-500/15 text-emerald-400 px-1.5 py-0.5">aktif</span>
        </div>

        <div class="font-mono text-[9.5px] space-y-1.5">
          <div class="flex justify-between text-zinc-400">
            <span>CPU</span>
            <span class="text-zinc-200 tabular-nums">12%</span>
          </div>
          <div class="flex justify-between text-zinc-400">
            <span>Suhu SoC</span>
            <span class="text-zinc-200 tabular-nums">41°C</span>
          </div>

          <!-- Highlighted target row with animated reticle -->
          <div class="relative rounded-md bg-zinc-950 px-2 py-1.5 border border-zinc-800">
            <div class="flex items-center justify-between gap-1">
              <span class="text-zinc-400">Daya</span>
              <span class="text-xs font-bold text-white tabular-nums">4,3 W</span>
            </div>

            <!-- Yellow selection box + corner handles -->
            <div
              class="pointer-events-none absolute -inset-0.5 rounded-md border-2 border-brand transition-all duration-500 ease-out {phase >= 1
                ? 'opacity-100 scale-100'
                : 'opacity-0 scale-95'}"
              aria-hidden="true"
            >
              <span class="absolute -top-1 -left-1 size-1.5 bg-brand"></span>
              <span class="absolute -top-1 -right-1 size-1.5 bg-brand"></span>
              <span class="absolute -bottom-1 -left-1 size-1.5 bg-brand"></span>
              <span class="absolute -bottom-1 -right-1 size-1.5 bg-brand"></span>
            </div>
          </div>

          <div class="flex justify-between text-zinc-500 text-[8.5px]">
            <span>Uptime</span>
            <span class="tabular-nums">14j 22m</span>
          </div>
        </div>
      </div>

      <!-- Curved Bezier Connector -->
      <svg
        class="pointer-events-none absolute left-[46%] top-[46%] w-[15%] h-12 z-10 overflow-visible"
        viewBox="0 0 60 32"
        aria-hidden="true"
      >
        <path
          d="M 2 22 C 20 22, 34 6, 56 6"
          fill="none"
          stroke="#FFCC00"
          stroke-width="2"
          stroke-linecap="round"
          stroke-dasharray="80"
          stroke-dashoffset={phase >= 2 ? 0 : 80}
          class="transition-all duration-500 ease-out"
        />
        <circle
          cx="56"
          cy="6"
          r="3"
          fill="#FFCC00"
          class="transition-opacity duration-300 {phase >= 2 ? 'opacity-100' : 'opacity-0'}"
        />
      </svg>

      <!-- Right: Zoom Card with Real-ESRGAN Wipe -->
      <div
        class="rounded-xl border-2 border-brand bg-zinc-900 p-2.5 sm:p-3 relative overflow-hidden transition-all duration-500 ease-out {phase >= 2
          ? 'opacity-100 translate-y-0'
          : 'opacity-0 translate-y-2'}"
      >
        <!-- Pixelated source layer -->
        <div
          class="transition-opacity duration-500 {phase >= 3 ? 'opacity-0' : 'opacity-100'}"
          style="image-rendering: pixelated; filter: blur(1.8px) contrast(1.15);"
        >
          <div class="text-[9px] font-mono text-zinc-400">Daya Idle</div>
          <div class="mt-0.5 font-mono text-xl sm:text-2xl font-extrabold tracking-tight text-white tabular-nums">4,3 W</div>
          <div class="mt-1 text-[9px] font-mono text-zinc-500">mac-mini.local</div>
        </div>

        <!-- Crisp upscaled layer -->
        <div
          class="absolute inset-0 p-2.5 sm:p-3 flex flex-col justify-start bg-zinc-900 transition-opacity duration-500 {phase >= 3
            ? 'opacity-100'
            : 'opacity-0'}"
        >
          <div class="text-[9px] font-mono text-zinc-400">Daya Idle</div>
          <div class="mt-0.5 font-mono text-xl sm:text-2xl font-extrabold tracking-tight text-white tabular-nums">4,3 W</div>
          <div class="mt-1 text-[9px] font-mono text-emerald-400">mac-mini · tajam</div>
        </div>

        <!-- Scanning laser sweep -->
        {#if !reduced}
          <div
            class="pointer-events-none absolute inset-y-0 w-10 bg-gradient-to-r from-transparent via-brand/50 to-transparent transition-transform duration-700 ease-in-out {phase === 3
              ? 'translate-x-40 opacity-100'
              : '-translate-x-12 opacity-0'}"
            aria-hidden="true"
          ></div>
        {/if}

        <div class="mt-3 pt-1.5 border-t border-zinc-800 flex items-center justify-between text-[8.5px] sm:text-[9px] font-mono relative z-10">
          <span class="text-zinc-400">Real-ESRGAN</span>
          <span class={phase >= 3 ? 'text-brand font-semibold' : 'text-zinc-500'}>
            {phase >= 3 ? '4x Tajam' : 'Proses'}
          </span>
        </div>
      </div>
    </div>

    <!-- Bottom Big Headline -->
    <div
      class="space-y-1 transition-all duration-500 ease-out {phase >= 4
        ? 'opacity-100 translate-y-0'
        : 'opacity-0 translate-y-3'}"
    >
      <div class="text-2xl sm:text-3xl font-extrabold tracking-tight text-brand leading-none tabular-nums">4,3 W</div>
      <p class="text-xs sm:text-sm font-semibold text-white leading-snug pt-0.5">
        listrik Mac mini pas lagi standby remote
      </p>
      <p class="text-[11px] text-zinc-400 leading-snug">
        Siap tempel ke item pertama utas tanpa crop manual.
      </p>
    </div>
  </div>

  <!-- Interactive step selector + Play/Pause -->
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="flex flex-wrap items-center gap-1" role="tablist" aria-label="Tahapan Komposer 1:1">
      {#each stepLabels as s}
        <button
          type="button"
          role="tab"
          aria-selected={activeTab === s.id}
          onclick={() => selectStep(s.id)}
          class="min-h-[36px] px-2.5 rounded-md text-xs font-medium transition-colors {activeTab === s.id
            ? 'bg-brand text-brand-foreground'
            : 'bg-zinc-900 text-zinc-300 hover:text-white border border-zinc-800'}"
        >
          {s.label}
        </button>
      {/each}
    </div>

    {#if !reduced}
      <button
        type="button"
        onclick={togglePlay}
        class="inline-flex items-center gap-1.5 min-h-[36px] px-2.5 rounded-md border border-zinc-800 bg-zinc-900 text-xs font-medium text-zinc-300 hover:text-white transition-colors"
        aria-label={paused ? 'Putar animasi komposer' : 'Jeda animasi komposer'}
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
