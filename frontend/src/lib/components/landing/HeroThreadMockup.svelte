<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Check, Pause, Play, RotateCcw, CalendarClock } from '@lucide/svelte';
  import { inview, prefersReducedMotion } from '$lib/inview';

  interface ThreadItem {
    part: string;
    text: string;
    hasAttachment: boolean;
    targetLikes: number;
    targetReplies: number;
    targetReposts: number;
  }

  const posts: ThreadItem[] = [
    {
      part: '1/3',
      text: 'Mac mini dipakai remote seharian, ternyata daya listriknya cuma segini.',
      hasAttachment: true,
      targetLikes: 42,
      targetReplies: 6,
      targetReposts: 5
    },
    {
      part: '2/3',
      text: 'Kuncinya di mode hemat daya dan jadwal otomatis pas malam hari.',
      hasAttachment: false,
      targetLikes: 18,
      targetReplies: 3,
      targetReposts: 2
    },
    {
      part: '3/3',
      text: 'Ini catatan lengkap pengukurannya selama seminggu penuh.',
      hasAttachment: false,
      targetLikes: 11,
      targetReplies: 2,
      targetReposts: 1
    }
  ];

  const totalChars = posts.reduce((sum, p) => sum + p.text.length, 0);

  let visible = $state(false);
  let reduced = $state(false);
  let paused = $state(false);
  let charProgress = $state(0);
  let likeTick = $state(0);
  let tiltX = $state(0);
  let tiltY = $state(0);
  let timer: ReturnType<typeof setInterval> | undefined;

  function startLoop() {
    if (timer || reduced) return;
    timer = setInterval(() => {
      if (!visible || paused) return;
      if (charProgress < totalChars) {
        charProgress += 2;
      } else if (likeTick < 58) {
        likeTick += 1;
      } else {
        charProgress = 0;
        likeTick = 0;
      }
    }, 42);
  }

  onMount(() => {
    reduced = prefersReducedMotion();
    if (reduced) {
      charProgress = totalChars;
      likeTick = 24;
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

  function replay() {
    charProgress = 0;
    likeTick = 0;
    paused = false;
    if (!timer && !reduced) startLoop();
  }

  function handlePointerMove(e: PointerEvent) {
    if (reduced || e.pointerType !== 'mouse') return;
    const el = e.currentTarget as HTMLElement;
    const rect = el.getBoundingClientRect();
    const nx = (e.clientX - rect.left) / rect.width - 0.5;
    const ny = (e.clientY - rect.top) / rect.height - 0.5;
    tiltY = nx * 4;
    tiltX = -ny * 4;
  }

  function resetTilt() {
    tiltX = 0;
    tiltY = 0;
  }

  function sliceForPost(index: number) {
    let offset = 0;
    for (let i = 0; i < index; i++) {
      offset += posts[i].text.length;
    }
    const len = posts[index].text.length;
    const local = Math.max(0, Math.min(len, charProgress - offset));
    const started = charProgress > offset || index === 0;
    const typing = charProgress >= offset && charProgress < offset + len && !reduced && !paused;
    const finished = charProgress >= offset + len;
    const likeFactor = finished ? Math.min(1, likeTick / 20) : 0;
    return {
      text: posts[index].text.slice(0, local),
      charCount: local,
      started,
      typing,
      finished,
      likes: Math.round(posts[index].targetLikes * likeFactor),
      replies: Math.round(posts[index].targetReplies * likeFactor),
      reposts: Math.round(posts[index].targetReposts * likeFactor)
    };
  }

  const allFinished = $derived(charProgress >= totalChars);
  const progressPct = $derived(Math.min(100, Math.round((charProgress / totalChars) * 100)));
</script>

<div
  use:inview={handleVisibility}
  role="region"
  onpointermove={handlePointerMove}
  onpointerleave={resetTilt}
  class="mx-auto w-full max-w-[460px] [perspective:1100px]"
  aria-label="Pratinjau langsung studio penyusun utas"
>
  <!-- Real App Window Frame (no awkward phone/tablet bezel) -->
  <div
    class="rounded-2xl border border-border bg-card text-card-foreground shadow-[0_20px_50px_-15px_rgba(0,0,0,0.22)] dark:shadow-[0_24px_60px_-15px_rgba(0,0,0,0.6)] overflow-hidden transition-transform duration-200 ease-out will-change-transform"
    style="transform: rotateX({tiltX}deg) rotateY({tiltY}deg);"
  >
    <!-- Studio Window Top Bar -->
    <div class="flex items-center justify-between gap-2 px-4 py-2.5 border-b border-border bg-muted/40">
      <div class="flex items-center gap-2 min-w-0">
        <span class="inline-flex size-5 items-center justify-center rounded bg-zinc-900 dark:bg-zinc-950 shrink-0" aria-hidden="true">
          <span class="size-2 rounded-full bg-brand"></span>
        </span>
        <span class="text-xs font-semibold truncate">Editor Utas</span>
        <span class="hidden sm:inline text-[11px] font-mono text-muted-foreground">· Rantai 3 item</span>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <span class="font-mono text-[10px] text-muted-foreground tabular-nums">{progressPct}%</span>
        <span
          class="inline-flex items-center gap-1 rounded-md px-2 py-0.5 text-[10px] font-medium transition-colors {allFinished
            ? 'bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
            : 'bg-brand/20 text-foreground'}"
        >
          {#if allFinished}
            <Check class="size-3" aria-hidden="true" />
            <span>Siap terbit</span>
          {:else}
            <span>Menyusun AI</span>
          {/if}
        </span>
      </div>
    </div>

    <!-- Thin progress line -->
    <div class="h-0.5 w-full bg-border/50 overflow-hidden" aria-hidden="true">
      <div
        class="h-full bg-brand transition-all duration-150 ease-out"
        style="width: {progressPct}%;"
      ></div>
    </div>

    <!-- Live Threads Chain Content -->
    <div class="px-4 py-4 sm:px-5 space-y-0">
      {#each posts as post, idx}
        {@const item = sliceForPost(idx)}
        <div
          class="flex gap-3 transition-all duration-300 {item.started ? 'opacity-100 translate-y-0' : 'opacity-30 translate-y-1'} {idx < posts.length - 1 ? 'pb-3.5' : ''}"
        >
          <!-- Avatar + animated reply connector -->
          <div class="flex flex-col items-center shrink-0">
            <div
              class="size-8 rounded-full flex items-center justify-center text-[11px] font-bold text-zinc-950 ring-2 ring-background shadow-xs"
              style="background: linear-gradient(135deg, #FFCC00 0%, #F59E0B 100%);"
            >
              AU
            </div>
            {#if idx < posts.length - 1}
              <div class="w-[2px] flex-1 bg-border/60 mt-1.5 rounded-full overflow-hidden">
                <div
                  class="w-full bg-brand transition-all duration-500 ease-out"
                  style="height: {item.finished ? '100%' : '0%'};"
                ></div>
              </div>
            {/if}
          </div>

          <!-- Post body -->
          <div class="min-w-0 flex-1">
            <div class="flex items-center justify-between gap-2">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="text-xs font-semibold truncate">@akun.anda</span>
                <svg class="size-3.5 text-sky-500 shrink-0" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
                  <path d="M9 12.75 11.25 15 15 9.75M21 12c0 1.268-.63 2.39-1.593 3.068a3.745 3.745 0 0 1-1.043 3.296 3.745 3.745 0 0 1-3.296 1.043A3.745 3.745 0 0 1 12 21c-1.268 0-2.39-.63-3.068-1.593a3.746 3.746 0 0 1-3.296-1.043 3.745 3.745 0 0 1-1.043-3.296A3.745 3.745 0 0 1 3 12c0-1.268.63-2.39 1.593-3.068a3.745 3.745 0 0 1 1.043-3.296 3.746 3.746 0 0 1 3.296-1.043A3.746 3.746 0 0 1 12 3c1.268 0 2.39.63 3.068 1.593a3.746 3.746 0 0 1 3.296 1.043 3.746 3.746 0 0 1 1.043 3.296A3.745 3.745 0 0 1 21 12Z" />
                </svg>
              </div>
              <span class="text-[10px] font-mono text-muted-foreground shrink-0">{post.part}</span>
            </div>

            <p class="mt-1 text-[13px] leading-relaxed text-foreground/95 min-h-[38px]">
              {item.text}{#if item.typing}<span class="inline-block w-0.5 h-3.5 bg-brand align-middle ml-0.5"></span>{/if}
            </p>

            <!-- 1:1 Composer Card Attachment -->
            {#if post.hasAttachment}
              <div
                class="mt-2.5 rounded-xl border border-zinc-800 bg-zinc-950 text-white p-3 transition-all duration-500 ease-out {item.finished
                  ? 'opacity-100 translate-y-0'
                  : 'opacity-0 translate-y-2'}"
              >
                <div class="flex items-center justify-between text-[9.5px] font-mono text-zinc-400 mb-1.5">
                  <span>Kartu Komposer 1:1</span>
                  <span class="text-brand">Real-ESRGAN 4x</span>
                </div>
                <div class="grid grid-cols-[1fr_auto] items-center gap-3">
                  <div>
                    <div class="text-lg font-bold text-brand leading-none tabular-nums">4,3 W</div>
                    <div class="text-[11px] text-zinc-300 mt-1">rata-rata daya Mac mini idle</div>
                  </div>
                  <div class="rounded-lg border border-brand/70 bg-zinc-900 px-2.5 py-1.5 text-right font-mono">
                    <div class="text-[8.5px] text-zinc-400">ZOOM</div>
                    <div class="text-xs font-bold text-brand tabular-nums">4,3 W</div>
                  </div>
                </div>
              </div>
            {/if}

            <!-- Engagement preview row -->
            <div class="mt-2 flex items-center gap-4 text-muted-foreground">
              <span class="inline-flex items-center gap-1 text-[11px] tabular-nums">
                <svg
                  class="size-3.5 transition-all duration-300 {item.likes > 0 ? 'text-rose-500 scale-110' : ''}"
                  viewBox="0 0 24 24"
                  fill={item.likes > 0 ? 'currentColor' : 'none'}
                  stroke="currentColor"
                  stroke-width="1.8"
                  aria-hidden="true"
                >
                  <path d="M12 21s-7-4.35-9.33-8.28C.93 9.78 2.47 5.5 6.5 5.5c2.14 0 3.74 1.15 4.5 2.38.76-1.23 2.36-2.38 4.5-2.38 4.03 0 5.57 4.28 3.83 7.22C19 16.65 12 21 12 21Z" />
                </svg>
                <span>{item.likes}</span>
              </span>
              <span class="inline-flex items-center gap-1 text-[11px] tabular-nums">
                <svg class="size-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                  <path d="M21 11.5a8.38 8.38 0 0 1-.9 3.8 8.5 8.5 0 0 1-7.6 4.7 8.38 8.38 0 0 1-3.8-.9L3 21l1.9-5.7a8.38 8.38 0 0 1-.9-3.8 8.5 8.5 0 0 1 4.7-7.6 8.38 8.38 0 0 1 3.8-.9h.5a8.48 8.48 0 0 1 8 8v.5Z" />
                </svg>
                <span>{item.replies}</span>
              </span>
              <span class="inline-flex items-center gap-1 text-[11px] tabular-nums">
                <svg class="size-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                  <path d="m17 2 4 4-4 4" />
                  <path d="M3 11v-1a4 4 0 0 1 4-4h14" />
                  <path d="m7 22-4-4 4-4" />
                  <path d="M21 13v1a4 4 0 0 1-4 4H3" />
                </svg>
                <span>{item.reposts}</span>
              </span>
            </div>
          </div>
        </div>
      {/each}
    </div>

    <!-- Bottom Studio Footer Bar -->
    <div class="px-4 py-2.5 border-t border-border bg-muted/30 flex items-center justify-between gap-2 text-[11px]">
      <div class="inline-flex items-center gap-1.5 text-muted-foreground min-w-0">
        <CalendarClock class="size-3.5 text-brand shrink-0" aria-hidden="true" />
        <span class="truncate">Jadwal: Kam 19:00 WIB</span>
      </div>
      <span class="font-mono text-[10px] text-muted-foreground shrink-0">Simulasi</span>
    </div>
  </div>

  <!-- Playback controls (R-39 compliant) -->
  {#if !reduced}
    <div class="mt-3 flex items-center justify-center gap-2">
      <button
        type="button"
        onclick={togglePlay}
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-md border border-border bg-card text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
        aria-label={paused ? 'Putar simulasi utas' : 'Jeda simulasi utas'}
      >
        {#if paused}
          <Play class="size-3" aria-hidden="true" />
          <span>Putar</span>
        {:else}
          <Pause class="size-3" aria-hidden="true" />
          <span>Jeda</span>
        {/if}
      </button>
      <button
        type="button"
        onclick={replay}
        class="inline-flex items-center gap-1.5 h-8 px-3 rounded-md border border-border bg-card text-xs font-medium text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
        aria-label="Ulangi simulasi utas"
      >
        <RotateCcw class="size-3" aria-hidden="true" />
        <span>Ulangi</span>
      </button>
    </div>
  {/if}
</div>
