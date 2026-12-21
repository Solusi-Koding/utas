<script lang="ts">
  import { onMount } from 'svelte';
  import { ChevronLeft, ChevronRight, Plus, RefreshCw, PenLine, Clock, ExternalLink } from '@lucide/svelte';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { workspace } from '$lib/workspace.svelte';
  import { formatTimeOnly, getDateKeyInTz, getTimeInputInTz, localDateTimeToUtcIso, statusBadgeClass, statusLabel } from '$lib/format';
  import type { Post, ScheduleResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Badge } from '$lib/components/ui/badge';
  import { Input } from '$lib/components/ui/input';
  import { Label } from '$lib/components/ui/label';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Card from '$lib/components/ui/card';
  import * as Dialog from '$lib/components/ui/dialog';

  const dayNames = ['Sen', 'Sel', 'Rab', 'Kam', 'Jum', 'Sab', 'Min'];

  const now = new Date();
  let viewYear = $state(now.getFullYear());
  let viewMonth = $state(now.getMonth()); // 0-11
  let mobileWeekStart = $state(getMondayOfWeek(now));

  let loading = $state(true);
  let error = $state<string | null>(null);
  let posts = $state<Post[]>([]);
  let editingPost = $state<Post | null>(null);
  let reschedDate = $state('');
  let reschedTime = $state('19:00');
  let reschedBusy = $state(false);
  let draggedPostId = $state<number | null>(null);
  let dropTargetDay = $state<string | null>(null);

  async function handleDropOnDay(dayKey: string) {
    const pid = draggedPostId;
    draggedPostId = null;
    dropTargetDay = null;
    if (!pid) return;
    const p = posts.find((item) => item.id === pid);
    if (!p || p.status !== 'scheduled' || !p.scheduled_at) return;
    const oldTime = formatTimeOnly(p.scheduled_at, tz) || '19:00';
    const currentDay = getDateKeyInTz(p.scheduled_at, tz);
    if (currentDay === dayKey) return;
    const iso = localDateTimeToUtcIso(dayKey, oldTime, tz);
    if (new Date(iso).getTime() <= Date.now()) {
      toast.error('Tidak bisa memindahkan jadwal ke waktu yang sudah lewat.');
      return;
    }
    try {
      const res = await api.post<{ post: Post }>(`/api/posts/${p.id}/schedule`, { scheduled_at: iso });
      posts = posts.map((item) => (item.id === res.post.id ? res.post : item));
      toast.success(`Jadwal dipindahkan ke ${dayKey} ${oldTime}.`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memindahkan jadwal.');
    }
  }

  const tz = $derived(appSettings.timezone);

  function pad2(n: number): string {
    return String(n).padStart(2, '0');
  }

  function formatYmd(d: Date): string {
    return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
  }

  function getMondayOfWeek(d: Date): Date {
    const copy = new Date(d.getFullYear(), d.getMonth(), d.getDate());
    const dow = copy.getDay(); // 0=Sun..6=Sat
    const diff = dow === 0 ? -6 : 1 - dow;
    copy.setDate(copy.getDate() + diff);
    return copy;
  }

  const monthTitle = $derived.by(() => {
    return new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric' }).format(
      new Date(viewYear, viewMonth, 1)
    );
  });

  const calendarDays = $derived.by(() => {
    const firstOfMonth = new Date(viewYear, viewMonth, 1);
    const start = getMondayOfWeek(firstOfMonth);
    const days: { date: Date; key: string; inMonth: boolean }[] = [];
    for (let i = 0; i < 42; i++) {
      const d = new Date(start.getFullYear(), start.getMonth(), start.getDate() + i);
      days.push({
        date: d,
        key: formatYmd(d),
        inMonth: d.getMonth() === viewMonth
      });
    }
    return days;
  });

  const mobileWeekDays = $derived.by(() => {
    const days: { date: Date; key: string; label: string }[] = [];
    for (let i = 0; i < 7; i++) {
      const d = new Date(
        mobileWeekStart.getFullYear(),
        mobileWeekStart.getMonth(),
        mobileWeekStart.getDate() + i
      );
      const label = new Intl.DateTimeFormat('id-ID', {
        weekday: 'short',
        day: 'numeric',
        month: 'short'
      }).format(d);
      days.push({ date: d, key: formatYmd(d), label });
    }
    return days;
  });

  const postsByDay = $derived.by(() => {
    const map = new Map<string, Post[]>();
    for (const p of posts) {
      const iso = p.scheduled_at ?? p.published_at;
      if (!iso) continue;
      const key = getDateKeyInTz(iso, tz);
      if (!key) continue;
      const list = map.get(key) ?? [];
      list.push(p);
      map.set(key, list);
    }
    return map;
  });

  async function fetchRange(from: string, to: string) {
    loading = true;
    error = null;
    try {
      const res = await api.get<ScheduleResponse>(`/api/schedule?from=${from}&to=${to}`);
      posts = res.data;
    } catch (err) {
      error = err instanceof ApiError ? err.message : 'Gagal memuat jadwal.';
    } finally {
      loading = false;
    }
  }

  function loadCurrentMonth() {
    const first = calendarDays[0]?.key;
    const last = calendarDays[calendarDays.length - 1]?.key;
    if (first && last) fetchRange(first, last);
  }

  onMount(() => {
    loadCurrentMonth();
  });

  function shiftMonth(delta: number) {
    const next = new Date(viewYear, viewMonth + delta, 1);
    viewYear = next.getFullYear();
    viewMonth = next.getMonth();
    mobileWeekStart = getMondayOfWeek(next);
    loadCurrentMonth();
  }

  function shiftWeek(deltaDays: number) {
    const next = new Date(
      mobileWeekStart.getFullYear(),
      mobileWeekStart.getMonth(),
      mobileWeekStart.getDate() + deltaDays
    );
    mobileWeekStart = next;
    if (next.getMonth() !== viewMonth || next.getFullYear() !== viewYear) {
      viewYear = next.getFullYear();
      viewMonth = next.getMonth();
    }
    loadCurrentMonth();
  }

  function goToday() {
    const today = new Date();
    viewYear = today.getFullYear();
    viewMonth = today.getMonth();
    mobileWeekStart = getMondayOfWeek(today);
    loadCurrentMonth();
  }

  function openPostAction(p: Post, e: MouseEvent) {
    e.preventDefault();
    if (p.status === 'scheduled' && p.scheduled_at) {
      editingPost = p;
      reschedDate = getDateKeyInTz(p.scheduled_at, tz);
      reschedTime = getTimeInputInTz(p.scheduled_at, tz);
    } else {
      router.navigate(`/posts/${p.id}`);
    }
  }

  async function saveReschedule(e: SubmitEvent) {
    e.preventDefault();
    if (!editingPost || !reschedDate || !reschedTime) return;
    reschedBusy = true;
    try {
      const scheduledAt = localDateTimeToUtcIso(reschedDate, reschedTime, tz);
      await api.post(`/api/posts/${editingPost.id}/schedule`, { scheduled_at: scheduledAt });
      toast.success('Jadwal utas diperbarui.');
      editingPost = null;
      loadCurrentMonth();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengubah jadwal.');
    } finally {
      reschedBusy = false;
    }
  }

  async function handleUnschedule() {
    if (!editingPost) return;
    reschedBusy = true;
    try {
      await api.post(`/api/posts/${editingPost.id}/unschedule`);
      toast.success('Jadwal dibatalkan (kembali ke Draf).');
      editingPost = null;
      loadCurrentMonth();
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membatalkan jadwal.');
    } finally {
      reschedBusy = false;
    }
  }

  function createForDay(dayKey: string, slotTime?: string) {
    workspace.editorDraft = null;
    workspace.prefillScheduleDate = slotTime ? `${dayKey} ${slotTime}` : dayKey;
    router.navigate('/posts/new');
  }

  const queueSlots = $derived(appSettings.data?.queue_slots ?? []);
  const todayKey = formatYmd(new Date());

  function openSlotsForDay(dayKey: string, dayPosts: Post[]): string[] {
    if (dayKey < todayKey || queueSlots.length === 0) return [];
    const taken = new Set(
      dayPosts
        .map((p) => formatTimeOnly(p.scheduled_at ?? p.published_at, tz))
        .filter(Boolean)
    );
    return queueSlots.filter((s) => !taken.has(s));
  }
</script>

<div class="space-y-4">
  <div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight">Jadwal</h1>
      <p class="text-sm text-muted-foreground">Kalender terbit dan jadwal utas ({tz}).</p>
    </div>

    <div class="flex flex-wrap items-center gap-2">
      <Button
        size="sm"
        href="/posts/new"
        onclick={(e: MouseEvent) => {
          e.preventDefault();
          workspace.editorDraft = null;
          workspace.prefillScheduleDate = null;
          router.navigate('/posts/new');
        }}
        class="h-9 gap-1.5"
      >
        <PenLine class="size-3.5" aria-hidden="true" />
        Tulis utas
      </Button>
      <Button variant="outline" size="sm" onclick={goToday} class="h-9">Hari ini</Button>
      <div class="hidden md:flex items-center gap-1">
        <Button
          variant="outline"
          size="icon"
          class="size-9"
          onclick={() => shiftMonth(-1)}
          aria-label="Bulan sebelumnya"
        >
          <ChevronLeft class="size-4" aria-hidden="true" />
        </Button>
        <span class="min-w-36 text-center text-sm font-semibold capitalize">{monthTitle}</span>
        <Button
          variant="outline"
          size="icon"
          class="size-9"
          onclick={() => shiftMonth(1)}
          aria-label="Bulan berikutnya"
        >
          <ChevronRight class="size-4" aria-hidden="true" />
        </Button>
      </div>
      <div class="flex md:hidden items-center gap-1 ml-auto">
        <Button
          variant="outline"
          size="icon"
          class="size-9"
          onclick={() => shiftWeek(-7)}
          aria-label="Minggu sebelumnya"
        >
          <ChevronLeft class="size-4" aria-hidden="true" />
        </Button>
        <span class="text-xs font-semibold capitalize px-1">{monthTitle}</span>
        <Button
          variant="outline"
          size="icon"
          class="size-9"
          onclick={() => shiftWeek(7)}
          aria-label="Minggu berikutnya"
        >
          <ChevronRight class="size-4" aria-hidden="true" />
        </Button>
      </div>
    </div>
  </div>

  {#if loading}
    <Skeleton class="h-96 w-full rounded-xl" />
  {:else if error}
    <Card.Root>
      <Card.Content class="py-8 text-center space-y-3">
        <p class="text-sm text-destructive">{error}</p>
        <Button variant="outline" size="sm" onclick={loadCurrentMonth} class="gap-2">
          <RefreshCw class="size-4" aria-hidden="true" />
          Coba lagi
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    <!-- Desktop Month Grid -->
    <div class="hidden md:flex items-center justify-between text-xs text-muted-foreground">
      <div class="flex items-center gap-3">
        <span class="inline-flex items-center gap-1.5"><span class="size-2 rounded-full bg-amber-500" aria-hidden="true"></span> Terjadwal</span>
        <span class="inline-flex items-center gap-1.5"><span class="size-2 rounded-full bg-emerald-500" aria-hidden="true"></span> Terbit</span>
        <span class="inline-flex items-center gap-1.5"><span class="size-2 rounded-full bg-rose-500" aria-hidden="true"></span> Gagal</span>
      </div>
      <span class="tabular-nums">{posts.length} utas di rentang ini</span>
    </div>
    <div class="hidden md:block rounded-xl border border-border bg-card overflow-hidden">
      <div class="grid grid-cols-7 border-b border-border bg-muted/40">
        {#each dayNames as dn}
          <div class="px-2.5 py-2 text-xs font-semibold text-muted-foreground">{dn}</div>
        {/each}
      </div>
      <div class="grid grid-cols-7 divide-x divide-y divide-border">
        {#each calendarDays as cell (cell.key)}
          {@const dayPosts = postsByDay.get(cell.key) ?? []}
          {@const isToday = cell.key === todayKey}
          <div
            role="region"
            aria-label={`Kalender ${cell.key}`}
            ondragover={(e) => {
              if (draggedPostId) {
                e.preventDefault();
                dropTargetDay = cell.key;
              }
            }}
            ondragleave={() => {
              if (dropTargetDay === cell.key) dropTargetDay = null;
            }}
            ondrop={(e) => {
              e.preventDefault();
              handleDropOnDay(cell.key);
            }}
            class="group min-h-28 p-2 flex flex-col gap-1.5 transition-colors {dropTargetDay === cell.key
              ? 'bg-brand/15 ring-1 ring-inset ring-brand'
              : isToday
                ? 'bg-brand/5'
                : cell.inMonth
                  ? ''
                  : 'bg-muted/20 text-muted-foreground'}"
          >
            <div class="flex items-center justify-between">
              <span
                class="text-xs font-medium inline-flex size-6 items-center justify-center rounded-full tabular-nums {isToday
                  ? 'bg-brand text-brand-foreground font-semibold'
                  : ''}"
              >
                {cell.date.getDate()}
              </span>
              <button
                type="button"
                onclick={() => createForDay(cell.key)}
                class="size-6 rounded hover:bg-muted flex items-center justify-center text-muted-foreground hover:text-foreground opacity-0 group-hover:opacity-100 focus:opacity-100 transition-opacity"
                aria-label={`Tambah jadwal pada ${cell.key}`}
                title="Jadwalkan utas di tanggal ini"
              >
                <Plus class="size-3.5" aria-hidden="true" />
              </button>
            </div>

            <div class="space-y-1">
              {#each dayPosts.slice(0, 3) as p (p.id)}
                {@const iso = p.scheduled_at ?? p.published_at}
                <a
                  href={`/posts/${p.id}`}
                  draggable={p.status === 'scheduled'}
                  ondragstart={(e) => {
                    if (p.status !== 'scheduled') return;
                    draggedPostId = p.id;
                    e.dataTransfer?.setData('text/plain', String(p.id));
                  }}
                  ondragend={() => {
                    draggedPostId = null;
                    dropTargetDay = null;
                  }}
                  onclick={(e) => openPostAction(p, e)}
                  class="block rounded px-1.5 py-1 text-[11px] leading-tight border truncate hover:opacity-80 transition-opacity {p.status === 'scheduled' ? 'cursor-grab active:cursor-grabbing' : ''} {statusBadgeClass(p.status)}"
                >
                  <span class="font-mono">{formatTimeOnly(iso, tz)}</span>
                  <span class="ml-1 font-medium">{p.title || 'Tanpa judul'}</span>
                </a>
              {/each}
              {#if dayPosts.length > 3}
                <a
                  href="/posts"
                  onclick={(e) => {
                    e.preventDefault();
                    router.navigate('/posts');
                  }}
                  class="block px-1.5 text-[11px] font-medium text-muted-foreground hover:text-foreground"
                >
                  +{dayPosts.length - 3} lainnya
                </a>
              {/if}
              {#each openSlotsForDay(cell.key, dayPosts).slice(0, Math.max(0, 3 - dayPosts.length)) as slot (slot)}
                <button
                  type="button"
                  onclick={() => createForDay(cell.key, slot)}
                  class="w-full text-left rounded px-1.5 py-0.5 text-[10px] leading-tight border border-dashed border-border/80 text-muted-foreground hover:border-brand hover:text-foreground transition-colors truncate"
                  title={`Jadwalkan di slot ${slot}`}
                >
                  <span class="font-mono">{slot}</span> · Slot kosong
                </button>
              {/each}
            </div>
          </div>
        {/each}
      </div>
    </div>

    <!-- Mobile Week List -->
    <div class="md:hidden space-y-2.5">
      {#each mobileWeekDays as day (day.key)}
        {@const dayPosts = postsByDay.get(day.key) ?? []}
        {@const isToday = day.key === todayKey}
        <Card.Root class={isToday ? 'border-brand' : ''}>
          <Card.Content class="p-3.5 space-y-2.5">
            <div class="flex items-center justify-between">
              <div class="flex items-center gap-2">
                <span class="text-sm font-semibold capitalize">{day.label}</span>
                {#if isToday}
                  <Badge class="bg-brand text-brand-foreground border-transparent text-[10px]">
                    Hari ini
                  </Badge>
                {/if}
              </div>
              <Button
                variant="outline"
                size="sm"
                class="h-8 gap-1 px-2.5 text-xs"
                onclick={() => createForDay(day.key)}
              >
                <Plus class="size-3.5" aria-hidden="true" />
                Jadwalkan
              </Button>
            </div>

            {#if dayPosts.length === 0 && openSlotsForDay(day.key, dayPosts).length === 0}
              <p class="text-xs text-muted-foreground">Belum ada jadwal di hari ini.</p>
            {:else}
              <div class="space-y-1.5">
                {#each dayPosts as p (p.id)}
                  {@const iso = p.scheduled_at ?? p.published_at}
                  <a
                    href={`/posts/${p.id}`}
                    onclick={(e) => openPostAction(p, e)}
                    class="flex items-center justify-between gap-2 rounded-lg border border-border p-2.5 hover:bg-muted/40"
                  >
                    <div class="min-w-0">
                      <p class="text-sm font-medium truncate">{p.title || 'Tanpa judul'}</p>
                      <p class="text-xs text-muted-foreground">{formatTimeOnly(iso, tz)}</p>
                    </div>
                    <Badge class={statusBadgeClass(p.status)}>{statusLabel(p.status)}</Badge>
                  </a>
                {/each}
                {#each openSlotsForDay(day.key, dayPosts) as slot (slot)}
                  <button
                    type="button"
                    onclick={() => createForDay(day.key, slot)}
                    class="w-full flex items-center justify-between gap-2 rounded-lg border border-dashed border-border p-2 text-xs text-muted-foreground hover:border-brand hover:text-foreground"
                  >
                    <span class="font-mono">{slot}</span>
                    <span>+ Isi slot antrean</span>
                  </button>
                {/each}
              </div>
            {/if}
          </Card.Content>
        </Card.Root>
      {/each}
    </div>
  {/if}
</div>

<Dialog.Root
  open={editingPost !== null}
  onOpenChange={(open) => {
    if (!open) editingPost = null;
  }}
>
  <Dialog.Content class="sm:max-w-md">
    {#if editingPost}
      <Dialog.Header>
        <Dialog.Title class="flex items-center gap-2">
          <Clock class="size-4" />
          Quick Reschedule
        </Dialog.Title>
        <Dialog.Description class="truncate">
          {editingPost.title || editingPost.items[0]?.text || 'Utas terjadwal'}
        </Dialog.Description>
      </Dialog.Header>

      <form onsubmit={saveReschedule} class="space-y-4">
        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <Label for="resched-date">Tanggal</Label>
            <Input id="resched-date" type="date" bind:value={reschedDate} required />
          </div>
          <div class="space-y-1.5">
            <Label for="resched-time">Jam ({tz})</Label>
            <Input id="resched-time" type="time" bind:value={reschedTime} required />
          </div>
        </div>

        <Dialog.Footer class="flex-wrap gap-2 sm:justify-between">
          <div class="flex items-center gap-2">
            <Button type="button" variant="outline" size="sm" disabled={reschedBusy} onclick={handleUnschedule}>
              Batalkan jadwal
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="sm"
              onclick={() => {
                const id = editingPost!.id;
                editingPost = null;
                router.navigate(`/posts/${id}`);
              }}
            >
              <ExternalLink class="size-3.5" />
              Editor
            </Button>
          </div>
          <Button type="submit" size="sm" disabled={reschedBusy}>
            {reschedBusy ? 'Menyimpan...' : 'Simpan Jadwal'}
          </Button>
        </Dialog.Footer>
      </form>
    {/if}
  </Dialog.Content>
</Dialog.Root>
