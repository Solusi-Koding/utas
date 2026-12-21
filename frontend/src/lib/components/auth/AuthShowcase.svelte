<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Check, Pause, Play } from '@lucide/svelte';
  import { prefersReducedMotion } from '$lib/inview';

  const scenes = [
    { id: 'draft', label: 'Draf AI' },
    { id: 'composer', label: 'Komposer 1:1' },
    { id: 'schedule', label: 'Jadwal Rantai' }
  ] as const;

  type SceneId = (typeof scenes)[number]['id'];

  const draftLines = [
    'Mac mini dipakai remote seharian, daya listriknya ternyata cuma 4,3 W.',
    'Kuncinya di mode hemat daya dan jadwal otomatis pas malam.',
    'Ini catatan pengukurannya selama seminggu penuh.'
  ];

  let activeScene = $state<SceneId>('draft');
  let tick = $state(0);
  let paused = $state(false);
  let reduced = $state(false);
  let timer: ReturnType<typeof setInterval> | undefined;

  function startLoop() {
    if (timer || reduced) return;
    timer = setInterval(() => {
      if (paused) return;
      tick += 1;
      if (tick >= 44) {
        tick = 0;
        const idx = scenes.findIndex((s) => s.id === activeScene);
        activeScene = scenes[(idx + 1) % scenes.length].id;
      }
    }, 110);
  }

  onMount(() => {
    reduced = prefersReducedMotion();
    if (reduced) {
      tick = 36;
    } else {
      startLoop();
    }
  });

  onDestroy(() => {
    if (timer) clearInterval(timer);
  });

  function selectScene(id: SceneId) {
    activeScene = id;
    tick = reduced ? 36 : 0;
    paused = false;
  }

  function togglePlay() {
    paused = !paused;
  }

  const typedLine1 = $derived(draftLines[0].slice(0, Math.min(draftLines[0].length, tick * 3)));
  const typedLine2 = $derived(
    tick > 16 ? draftLines[1].slice(0, Math.min(draftLines[1].length, (tick - 16) * 3)) : ''
  );
  const typedLine3 = $derived(
    tick > 28 ? draftLines[2].slice(0, Math.min(draftLines[2].length, (tick - 28) * 3)) : ''
  );
</script>

<div class="w-full space-y-6" aria-label="Pratinjau animasi fitur Utas">
  <!-- Scene Switcher Pills -->
  <div class="flex flex-wrap items-center justify-between gap-2">
    <div class="inline-flex items-center gap-1.5" role="tablist" aria-label="Fitur Utas">
      {#each scenes as s}
        <button
          type="button"
          role="tab"
          aria-selected={activeScene === s.id}
          onclick={() => selectScene(s.id)}
          class="h-8 px-3 rounded-full text-xs font-medium transition-all {activeScene === s.id
            ? 'bg-brand text-brand-foreground shadow-xs'
            : 'text-muted-foreground hover:text-foreground hover:bg-muted/60'}"
        >
          {s.label}
        </button>
      {/each}
    </div>

    {#if !reduced}
      <button
        type="button"
        onclick={togglePlay}
        class="inline-flex items-center gap-1.5 h-8 px-2.5 rounded-full text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-muted/60 transition-colors"
        aria-label={paused ? 'Putar pratinjau' : 'Jeda pratinjau'}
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

  <!-- Open Animated Stage (No Outer Box) -->
  <div class="min-h-[250px] relative">
    {#if activeScene === 'draft'}
      <div class="space-y-0">
        {#each [
          { part: '1/3', text: typedLine1, active: true, done: tick >= 16 },
          { part: '2/3', text: typedLine2, active: tick > 16, done: tick >= 28 },
          { part: '3/3', text: typedLine3, active: tick > 28, done: tick >= 38 }
        ] as item, idx}
          <div class="flex gap-3 transition-opacity duration-300 {item.active ? 'opacity-100' : 'opacity-30'} {idx < 2 ? 'pb-4' : ''}">
            <div class="flex flex-col items-center shrink-0">
              <span
                class="size-7 rounded-full flex items-center justify-center text-[10px] font-bold text-zinc-950"
                style="background: linear-gradient(135deg, #FFCC00 0%, #F59E0B 100%);"
              >
                {item.part}
              </span>
              {#if idx < 2}
                <div class="w-[2px] flex-1 bg-border/60 mt-1.5 rounded-full overflow-hidden">
                  <div
                    class="w-full bg-brand transition-all duration-500"
                    style="height: {item.done ? '100%' : '0%'};"
                  ></div>
                </div>
              {/if}
            </div>
            <div class="min-w-0 flex-1 pt-0.5">
              <p class="text-sm leading-relaxed text-foreground/95 min-h-[42px]">
                {item.text}{#if item.active && !item.done && !reduced && !paused}<span class="inline-block w-0.5 h-4 bg-brand align-middle ml-0.5"></span>{/if}
              </p>
            </div>
          </div>
        {/each}
      </div>
    {:else if activeScene === 'composer'}
      <div class="relative rounded-2xl bg-zinc-950 text-white p-5 overflow-hidden border border-zinc-800/80 shadow-xl">
        <div class="flex items-center justify-between text-[11px] font-mono text-zinc-400 mb-4">
          <span>1080 × 1080 · Komposer 1:1</span>
          <span class={tick >= 16 ? 'text-brand font-semibold' : 'text-zinc-500'}>
            {tick >= 16 ? 'Real-ESRGAN 4x Tajam' : 'Menandai area zoom...'}
          </span>
        </div>

        <div class="grid grid-cols-[1fr_auto] items-center gap-4">
          <div class="space-y-1.5">
            <div class="text-3xl font-extrabold tracking-tight text-brand tabular-nums">4,3 W</div>
            <p class="text-sm font-medium text-zinc-200">listrik Mac mini pas standby remote</p>
          </div>

          <div class="relative rounded-xl border-2 border-brand bg-zinc-900 px-4 py-3 overflow-hidden">
            <div
              class="font-mono text-lg font-bold text-white transition-all duration-500"
              style="filter: {tick >= 16 ? 'blur(0px)' : 'blur(2px)'};"
            >
              4,3 W
            </div>
            {#if !reduced && tick >= 12 && tick <= 22}
              <div
                class="pointer-events-none absolute inset-y-0 w-8 bg-gradient-to-r from-transparent via-brand/60 to-transparent animate-pulse"
                aria-hidden="true"
              ></div>
            {/if}
          </div>
        </div>
      </div>
    {:else}
      <div class="space-y-3">
        {#each [
          { part: '1/3', title: 'Pembuka: hasil ukur daya Mac mini', threshold: 8 },
          { part: '2/3', title: 'Balasan: mode hemat daya & cron malam', threshold: 18 },
          { part: '3/3', title: 'Penutup: ringkasan log 7 hari', threshold: 28 }
        ] as row}
          {@const published = tick >= row.threshold}
          <div
            class="flex items-center justify-between gap-3 py-2.5 border-b border-border/60 transition-all duration-300 {published
              ? 'opacity-100'
              : 'opacity-55'}"
          >
            <div class="flex items-center gap-3 min-w-0">
              <span class="font-mono text-xs font-semibold text-brand shrink-0">{row.part}</span>
              <span class="text-sm truncate text-foreground">{row.title}</span>
            </div>
            <span
              class="inline-flex items-center gap-1 text-xs font-mono shrink-0 {published
                ? 'text-emerald-600 dark:text-emerald-400'
                : 'text-muted-foreground'}"
            >
              {#if published}
                <Check class="size-3.5" aria-hidden="true" />
                <span>Terbit</span>
              {:else}
                <span>19:00</span>
              {/if}
            </span>
          </div>
        {/each}
      </div>
    {/if}
  </div>
</div>
