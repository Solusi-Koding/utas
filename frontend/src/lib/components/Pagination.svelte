<script lang="ts">
  import { ChevronLeft, ChevronRight } from '@lucide/svelte';
  import { formatNumber } from '$lib/format';
  import type { PaginationMeta } from '$lib/types';
  import { Button } from '$lib/components/ui/button';

  let {
    meta,
    itemLabel = 'item',
    perPageOptions = [20, 50],
    onPageChange,
    onPerPageChange
  }: {
    meta: PaginationMeta;
    itemLabel?: string;
    perPageOptions?: number[];
    onPageChange: (page: number) => void;
    onPerPageChange?: (perPage: number) => void;
  } = $props();

  const pages = $derived.by((): (number | 'ellipsis')[] => {
    const total = meta.last_page;
    const current = meta.page;
    if (total <= 7) {
      return Array.from({ length: total }, (_, i) => i + 1);
    }
    const list: (number | 'ellipsis')[] = [1];
    if (current > 3) list.push('ellipsis');
    const start = Math.max(2, current - 1);
    const end = Math.min(total - 1, current + 1);
    for (let p = start; p <= end; p++) list.push(p);
    if (current < total - 2) list.push('ellipsis');
    list.push(total);
    return list;
  });
</script>

{#if meta.total > 0}
  <div class="flex flex-col gap-3 pt-2 sm:flex-row sm:items-center sm:justify-between">
    <div class="flex items-center gap-3 text-xs text-muted-foreground tabular-nums">
      <span>
        Halaman {meta.page} dari {meta.last_page} ({formatNumber(meta.total)} {itemLabel})
      </span>
      {#if onPerPageChange && perPageOptions.length > 1}
        <label class="inline-flex items-center gap-1.5">
          <span>Tampilkan</span>
          <select
            class="h-7 rounded-md border border-input bg-background px-2 text-xs text-foreground"
            value={meta.per_page}
            onchange={(e) => onPerPageChange?.(Number((e.currentTarget as HTMLSelectElement).value))}
            aria-label="Jumlah per halaman"
          >
            {#each perPageOptions as opt (opt)}
              <option value={opt}>{opt}</option>
            {/each}
          </select>
        </label>
      {/if}
    </div>

    {#if meta.last_page > 1}
      <div class="flex items-center gap-1">
        <Button
          variant="outline"
          size="sm"
          class="h-8 px-2"
          disabled={meta.page <= 1}
          onclick={() => onPageChange(meta.page - 1)}
          aria-label="Halaman sebelumnya"
        >
          <ChevronLeft class="size-4" aria-hidden="true" />
        </Button>

        {#each pages as p, idx (idx)}
          {#if p === 'ellipsis'}
            <span class="px-1.5 text-xs text-muted-foreground select-none">…</span>
          {:else}
            <Button
              variant={p === meta.page ? 'default' : 'outline'}
              size="sm"
              class="h-8 min-w-8 px-2 tabular-nums text-xs"
              onclick={() => onPageChange(p)}
              aria-current={p === meta.page ? 'page' : undefined}
            >
              {p}
            </Button>
          {/if}
        {/each}

        <Button
          variant="outline"
          size="sm"
          class="h-8 px-2"
          disabled={meta.page >= meta.last_page}
          onclick={() => onPageChange(meta.page + 1)}
          aria-label="Halaman berikutnya"
        >
          <ChevronRight class="size-4" aria-hidden="true" />
        </Button>
      </div>
    {/if}
  </div>
{/if}
