<script lang="ts">
  import { Heart, MessageCircle, Repeat2, Send, Ellipsis } from '@lucide/svelte';
  import { initials } from '$lib/format';
  import type { Media } from '$lib/types';

  let {
    items,
    username = 'akun.anda',
    picture = '',
    topicTag = '',
    activeIndex = -1,
    onselectitem
  }: {
    items: { text: string; media: Media[] }[];
    username?: string;
    picture?: string;
    topicTag?: string;
    activeIndex?: number;
    onselectitem?: (idx: number) => void;
  } = $props();

  const visible = $derived(
    items
      .map((it, idx) => ({ ...it, idx }))
      .filter((it) => it.text.trim() || it.media.length > 0)
  );
</script>

<div class="rounded-[30px] border-[5px] border-zinc-900 dark:border-zinc-800 bg-white dark:bg-zinc-950 text-zinc-900 dark:text-zinc-100 shadow-lg overflow-hidden">
  <div class="flex items-center justify-between px-4 pt-2.5 pb-2 text-[11px] font-semibold">
    <span>19:00</span>
    <span class="h-4 w-16 rounded-full bg-zinc-900 dark:bg-zinc-800" aria-hidden="true"></span>
    <span class="tabular-nums">100%</span>
  </div>
  <div class="px-4 pb-2 flex items-center justify-between border-b border-zinc-100 dark:border-zinc-800">
    <span class="text-sm font-semibold">Utas</span>
    <span class="text-[11px] tabular-nums text-zinc-500">{visible.length} post</span>
  </div>

  <div class="max-h-[540px] overflow-y-auto px-4 py-3">
    {#if visible.length === 0}
      <div class="py-10 space-y-4">
        <div class="flex gap-3 opacity-45">
          <span class="size-9 rounded-full bg-zinc-200 dark:bg-zinc-800 shrink-0"></span>
          <div class="flex-1 space-y-2 pt-1">
            <div class="h-3 w-24 rounded bg-zinc-200 dark:bg-zinc-800"></div>
            <div class="h-3 w-full rounded bg-zinc-200 dark:bg-zinc-800"></div>
            <div class="h-3 w-4/5 rounded bg-zinc-200 dark:bg-zinc-800"></div>
          </div>
        </div>
        <p class="text-center text-xs text-zinc-500">Mulai menulis atau tempel gambar untuk melihat pratinjau utas.</p>
      </div>
    {:else}
      {#each visible as it, i (it.idx)}
        <div
          class="flex gap-3 rounded-xl transition-colors px-2 -mx-2 py-1.5 {activeIndex === it.idx
            ? 'bg-amber-500/10 ring-1 ring-amber-500/30'
            : ''}"
        >
          <div class="flex flex-col items-center">
            {#if picture}
              <img src={picture} alt="" class="size-9 rounded-full object-cover shrink-0" />
            {:else}
              <span class="size-9 rounded-full bg-gradient-to-br from-amber-300 to-orange-500 text-zinc-950 text-[11px] font-bold flex items-center justify-center shrink-0">{initials(username)}</span>
            {/if}
            {#if i < visible.length - 1}
              <span class="w-0.5 flex-1 my-1.5 rounded-full bg-zinc-200 dark:bg-zinc-800" aria-hidden="true"></span>
            {/if}
          </div>
          <div class="min-w-0 flex-1 pb-3">
            <div class="flex items-center gap-1.5 text-[13px]">
              {#if onselectitem}
                <button
                  type="button"
                  onclick={() => onselectitem(it.idx)}
                  class="font-semibold hover:underline underline-offset-2 text-left"
                  title={`Edit post ${it.idx + 1}`}
                >
                  {username}
                </button>
              {:else}
                <span class="font-semibold">{username}</span>
              {/if}
              {#if i === 0 && topicTag}
                <span class="text-zinc-400">›</span>
                <span class="text-zinc-500 truncate">{topicTag}</span>
              {/if}
              <span class="text-zinc-400 ml-auto text-[11px]">{i === 0 ? 'baru' : ''}</span>
              <Ellipsis class="size-4 text-zinc-400" aria-hidden="true" />
            </div>
            {#if it.text.trim()}
              <p class="text-[14px] leading-snug mt-0.5 whitespace-pre-line break-words">{it.text}</p>
            {/if}
            {#if it.media.length === 1}
              <div class="mt-2 overflow-hidden rounded-xl border border-zinc-200 dark:border-zinc-800 bg-zinc-50 dark:bg-zinc-900/50">
                <img src={it.media[0].url} alt="" class="max-h-72 w-full object-contain mx-auto" />
              </div>
            {:else if it.media.length > 1}
              <div class="mt-2 flex gap-1.5 overflow-x-auto snap-x pb-1">
                {#each it.media as m (m.id)}
                  <img src={m.url} alt="" class="snap-start h-44 w-auto rounded-xl border border-zinc-200 dark:border-zinc-800 object-cover shrink-0" />
                {/each}
              </div>
            {/if}
            <div class="flex items-center gap-4 mt-2.5 text-zinc-500" aria-hidden="true">
              <Heart class="size-[17px]" /><MessageCircle class="size-[17px]" /><Repeat2 class="size-[17px]" /><Send class="size-[17px]" />
            </div>
          </div>
        </div>
      {/each}
    {/if}
  </div>
</div>
