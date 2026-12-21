<script lang="ts">
  import { onMount } from 'svelte';
  import {
    ArrowLeft,
    ArrowUp,
    ArrowDown,
    Plus,
    Trash2,
    Upload,
    ImagePlus,
    Images,
    Wand2,
    Sparkles,
    CalendarClock,
    Send,
    Copy,
    Save,
    ExternalLink,
    RefreshCw,
    Loader2,
    X,
    Eye,
    Heart,
    MessageCircle,
    Repeat2,
    Palette,
    Download,
    FolderKanban,
    Maximize2,
    Minimize2,
    Scissors,
    ChevronLeft,
    ChevronRight,
    ChevronDown,
    ChevronUp,
    SlidersHorizontal,
    MessageSquareLock,
    BookmarkCheck
  } from '@lucide/svelte';
  import { toast } from 'svelte-sonner';
  import { api, ApiError } from '$lib/api';
  import { router } from '$lib/router.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { workspace, type DraftItemState } from '$lib/workspace.svelte';
  import {
    formatDateTime,
    formatNumber,
    getDateKeyInTz,
    getTimeInputInTz,
    localDateTimeToUtcIso,
    statusBadgeClass,
    statusLabel
  } from '$lib/format';
  import type { AiThreadResponse, Campaign, CampaignListResponse, Media, Post, PostInput, ReplyControl } from '$lib/types';
  import AiPanel from '$lib/components/AiPanel.svelte';
  import ThreadsPreview from '$lib/components/ThreadsPreview.svelte';
  import PublishedPost from '$lib/components/post/PublishedPost.svelte';
  import VisualDialog from '$lib/components/post/VisualDialog.svelte';
  import ConfirmDialog from '$lib/components/ConfirmDialog.svelte';
  import { requestDesign, requestPicture, uploadDesign } from '$lib/visuals';
  import type { VisualOptions } from '$lib/types';
  import * as Tabs from '$lib/components/ui/tabs';
  import { countdown } from '$lib/format';
  import type { QueueNextResponse } from '$lib/types';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Textarea } from '$lib/components/ui/textarea';
  import { Label } from '$lib/components/ui/label';
  import { Badge } from '$lib/components/ui/badge';
  import { Skeleton } from '$lib/components/ui/skeleton';
  import * as Card from '$lib/components/ui/card';
  import * as Dialog from '$lib/components/ui/dialog';
  import * as Sheet from '$lib/components/ui/sheet';

  let { postId = null }: { postId?: number | null } = $props();

  let loading = $state(false);
  let loadError = $state<string | null>(null);
  let post = $state<Post | null>(null);

  let title = $state('');
  let topicTag = $state('');
  let replyControl = $state<ReplyControl>('');
  let availableCampaigns = $state<Campaign[]>([]);
  let selectedCampaignIds = $state<number[]>([]);
  let items = $state<DraftItemState[]>([
    { localId: crypto.randomUUID(), text: '', media: [] }
  ]);
  let fieldErrors = $state<Record<string, string[]>>({});
  let focusMode = $state(false);
  let metaExpanded = $state(true);
  let activeItemIdx = $state(-1);
  let dragOverIdx = $state<number | null>(null);
  let restorableDraft = $state<{ title: string; topicTag: string; replyControl?: ReplyControl; items: DraftItemState[]; savedAt: number } | null>(null);

  let saving = $state(false);
  let scheduling = $state(false);
  let publishing = $state(false);
  let duplicating = $state(false);
  let deleting = $state(false);
  let uploadingIndex = $state<number | null>(null);

  // Dialogs & sheets
  let aiSheetOpen = $state(false);
  let confirmReplaceOpen = $state(false);
  let pendingAiDraft = $state<AiThreadResponse | null>(null);

  let scheduleOpen = $state(false);
  let scheduleDate = $state('');
  let scheduleTime = $state('19:00');

  let publishConfirmOpen = $state(false);
  let previewSheetOpen = $state(false);
  let sideTab = $state<'preview' | 'ai'>('preview');
  let queue = $state<QueueNextResponse | null>(null);
  let queueing = $state(false);

  $effect(() => {
    if (scheduleOpen) {
      api.get<QueueNextResponse>('/api/queue/next').then((r) => (queue = r)).catch(() => (queue = null));
    }
  });

  async function handleQueue() {
    queueing = true;
    try {
      const saved = await savePost(true);
      if (!saved) return;
      const res = await api.post<{ post: Post }>(`/api/posts/${saved.id}/queue`);
      post = res.post;
      selectedCampaignIds = (res.post.campaigns ?? []).map((c) => c.id);
      scheduleOpen = false;
      toast.success(`Masuk antrean: ${formatDateTime(res.post.scheduled_at, tz)}.`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal memasukkan ke antrean.');
    } finally {
      queueing = false;
    }
  }
  let deleteConfirmOpen = $state(false);
  let pendingRemoveItemIdx = $state<number | null>(null);
  let cleanupMediaConfirmOpen = $state(false);
  let savedSnapshot = $state('');
  let visualIndex = $state<number | null>(null);
  let visualOpen = $state(false);
  let autoVisual = $state<Record<string, boolean>>({});
  let exporting = $state(false);

  function openVisual(idx: number) {
    visualIndex = idx;
    visualOpen = true;
  }

  function attachVisual(media: Media) {
    if (visualIndex === null || !items[visualIndex]) return;
    items[visualIndex].media = [...items[visualIndex].media, media];
  }

  // Runs one item at a time: image calls are slow and costly, and parallel ones hit rate limits.
  async function runAutoVisuals(opts: VisualOptions) {
    let failed = 0;
    for (const item of [...items]) {
      if (!item.text.trim()) continue;
      autoVisual[item.localId] = true;
      try {
        const req = { text: item.text, hint: item.imageHint ?? '', size: opts.size, sources: opts.sources };
        const media =
          opts.mode === 'html' ? await uploadDesign(await requestDesign(req)) : await requestPicture(opts.mode, req);
        const target = items.find((it) => it.localId === item.localId);
        if (target) target.media = [...target.media, media];
      } catch (err) {
        failed++;
        if (failed === 1) toast.error(err instanceof ApiError || err instanceof Error ? err.message : 'Gagal membuat gambar.');
      } finally {
        delete autoVisual[item.localId];
      }
    }
    if (failed === 0) toast.success('Gambar AI terpasang di semua item.');
  }

  async function handleExport() {
    const saved = isReadOnly ? post : await savePost(true);
    if (!saved) return;
    exporting = true;
    try {
      const res = await fetch(`/api/posts/${saved.id}/export`, { credentials: 'same-origin' });
      if (!res.ok) throw new Error('Gagal mengekspor utas.');
      const name = /filename="([^"]+)"/.exec(res.headers.get('Content-Disposition') ?? '')?.[1] ?? `utas-${saved.id}.zip`;
      const url = URL.createObjectURL(await res.blob());
      const a = document.createElement('a');
      a.href = url;
      a.download = name;
      a.click();
      setTimeout(() => URL.revokeObjectURL(url), 2000);
      toast.success('Ekspor siap: naskah + gambar dalam satu ZIP.');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Gagal mengekspor utas.');
    } finally {
      exporting = false;
    }
  }

  // Rewrite per item
  let rewriteIndex = $state<number | null>(null);
  let rewriteInstruction = $state('');
  let rewriting = $state(false);

  // Media picker from GET /api/media
  let pickerIndex = $state<number | null>(null);
  let pickerKind = $state<'all' | 'composed' | 'upload'>('all');
  let pickerUnused = $state(false);
  let cleaningMedia = $state(false);
  let initialAiBrief = $state('');

  function loadPickerMedia(page = 1, append = false) {
    const kind = pickerKind === 'all' ? undefined : pickerKind;
    workspace.fetchMedia(kind, { page, unused: pickerUnused, append });
  }

  function openMediaPicker(idx: number) {
    pickerIndex = idx;
    pickerKind = 'all';
    pickerUnused = false;
    loadPickerMedia(1, false);
  }

  async function cleanupUnused() {
    cleaningMedia = true;
    try {
      const deleted = await workspace.cleanupUnusedMedia();
      cleanupMediaConfirmOpen = false;
      toast.success(`${deleted} gambar tidak terpakai dihapus.`);
      loadPickerMedia(1, false);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membersihkan media.');
    } finally {
      cleaningMedia = false;
    }
  }

  const filteredPickerMedia = $derived.by(() => {
    let list = workspace.recentMedia;
    if (pickerKind !== 'all') list = list.filter((m) => m.kind === pickerKind);
    if (pickerUnused) list = list.filter((m) => m.in_use === false);
    return list;
  });

  let fileInputs: Record<string, HTMLInputElement | null> = {};

  const tz = $derived(appSettings.timezone);
  const draftKey = $derived(postId ? String(postId) : 'new');
  const isReadOnly = $derived(
    post?.status === 'published' || post?.status === 'publishing'
  );

  function serializeDraft() {
    return JSON.stringify({
      title,
      topicTag,
      replyControl,
      items: items.map((it) => ({
        text: it.text,
        mediaIds: it.media.map((m) => m.id)
      }))
    });
  }

  const localDraftKey = $derived(`utas_autosave_${draftKey}`);

  $effect(() => {
    if (loading || isReadOnly || savedSnapshot === '') return;
    const current = serializeDraft();
    if (current === savedSnapshot) return;
    try {
      localStorage.setItem(
        localDraftKey,
        JSON.stringify({ title, topicTag, replyControl, items, savedAt: Date.now() })
      );
    } catch {
      // ignore quota errors
    }
  });

  function checkRestorableDraft() {
    try {
      const raw = localStorage.getItem(localDraftKey);
      if (!raw) return;
      const parsed = JSON.parse(raw);
      if (!parsed || !Array.isArray(parsed.items)) return;
      const hasContent = parsed.title?.trim() || parsed.items.some((it: DraftItemState) => it.text?.trim() || it.media?.length);
      if (hasContent) {
        restorableDraft = parsed;
      }
    } catch {
      // ignore parse errors
    }
  }

  function applyRestoredDraft() {
    if (!restorableDraft) return;
    title = restorableDraft.title || '';
    topicTag = restorableDraft.topicTag || '';
    replyControl = restorableDraft.replyControl || '';
    if (restorableDraft.items.length > 0) {
      items = restorableDraft.items.map((it) => ({
        localId: it.localId || crypto.randomUUID(),
        text: it.text || '',
        media: it.media || []
      }));
    }
    restorableDraft = null;
    toast.success('Draf lokal dipulihkan.');
  }

  function dismissRestoredDraft() {
    restorableDraft = null;
    try {
      localStorage.removeItem(localDraftKey);
    } catch {
      // ignore
    }
  }

  const isDirty = $derived(
    !loading && !isReadOnly && savedSnapshot !== '' && serializeDraft() !== savedSnapshot
  );

  function handleEditorKeydown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 's') {
      e.preventDefault();
      if (!isReadOnly && !saving && !loading) {
        savePost(false);
      }
    }
  }

  function handleBeforeUnload(e: BeforeUnloadEvent) {
    if (isDirty && !saving) {
      e.preventDefault();
      e.returnValue = '';
    }
  }

  function initScheduleDefaults(existingIso: string | null) {
    if (existingIso) {
      scheduleDate = getDateKeyInTz(existingIso, tz);
      scheduleTime = getTimeInputInTz(existingIso, tz);
    } else if (workspace.prefillScheduleDate) {
      const [d, t] = workspace.prefillScheduleDate.split(' ');
      scheduleDate = d;
      scheduleTime = t || '19:00';
    } else {
      const tomorrow = new Date(Date.now() + 24 * 60 * 60 * 1000).toISOString();
      scheduleDate = getDateKeyInTz(tomorrow, tz);
      scheduleTime = '19:00';
    }
  }

  async function loadCampaignOptions() {
    try {
      const res = await api.get<CampaignListResponse>('/api/campaigns');
      availableCampaigns = res.data;
    } catch {
      // non-fatal
    }
  }

  function toggleCampaignId(cid: number) {
    if (isReadOnly) return;
    if (selectedCampaignIds.includes(cid)) {
      selectedCampaignIds = selectedCampaignIds.filter((id) => id !== cid);
    } else {
      selectedCampaignIds = [...selectedCampaignIds, cid];
    }
  }

  async function loadPost() {
    loadCampaignOptions();
    if (!postId) {
      // Check if returning from /composer with an unsaved draft
      if (workspace.editorDraft && workspace.editorDraft.key === 'new') {
        title = workspace.editorDraft.title;
        topicTag = workspace.editorDraft.topicTag;
        items = workspace.editorDraft.items;
      } else {
        title = '';
        topicTag = appSettings.defaultTopicTag;
        items = [{ localId: crypto.randomUUID(), text: '', media: [] }];
      }
      const campParam = Number(router.query.get('campaign_id') ?? '0');
      selectedCampaignIds = campParam > 0 ? [campParam] : [];
      const hook = router.query.get('hook');
      if (hook) {
        items = [{ localId: crypto.randomUUID(), text: hook, media: [] }, ...items.filter((it) => it.text.trim() || it.media.length)];
        if (!title) title = hook.split('\n')[0].slice(0, 60);
        router.navigate('/posts/new', { replace: true });
      }
      const briefParam = router.query.get('brief');
      if (briefParam) {
        const angleParam = router.query.get('angle');
        initialAiBrief = angleParam ? `${briefParam} (sudut: ${angleParam})` : briefParam;
        sideTab = 'ai';
        aiSheetOpen = true;
        router.navigate('/posts/new', { replace: true });
      }
      initScheduleDefaults(null);
      if (workspace.prefillScheduleDate) {
        scheduleOpen = true;
        workspace.prefillScheduleDate = null;
      }
      savedSnapshot = serializeDraft();
      checkRestorableDraft();
      return;
    }

    loading = true;
    loadError = null;
    try {
      const res = await api.get<{ post: Post }>(`/api/posts/${postId}`);
      post = res.post;
      selectedCampaignIds = (res.post.campaigns ?? []).map((c) => c.id);
      replyControl = res.post.reply_control ?? '';

      if (workspace.editorDraft && workspace.editorDraft.key === String(postId)) {
        title = workspace.editorDraft.title;
        topicTag = workspace.editorDraft.topicTag;
        items = workspace.editorDraft.items;
      } else {
        title = res.post.title;
        topicTag = res.post.topic_tag ?? '';
        items =
          res.post.items.length > 0
            ? res.post.items
                .slice()
                .sort((a, b) => a.position - b.position)
                .map((it) => ({
                  localId: String(it.id),
                  text: it.text,
                  media: it.media
                }))
            : [{ localId: crypto.randomUUID(), text: '', media: [] }];
      }
      initScheduleDefaults(res.post.scheduled_at);
      savedSnapshot = serializeDraft();
      checkRestorableDraft();
    } catch (err) {
      loadError = err instanceof ApiError ? err.message : 'Gagal memuat utas.';
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    loadPost();
  });

  function snapshotDraft() {
    workspace.editorDraft = {
      key: draftKey,
      title,
      topicTag,
      items
    };
  }

  function addItemAfter(idx: number) {
    if (items.length >= 20) {
      toast.error('Maksimal 20 item per utas.');
      return;
    }
    const next = items.slice();
    next.splice(idx + 1, 0, { localId: crypto.randomUUID(), text: '', media: [] });
    items = next;
  }

  function removeItem(idx: number) {
    if (items.length <= 1) {
      toast.error('Utas minimal memiliki 1 item.');
      return;
    }
    const target = items[idx];
    if (target && (target.text.trim() !== '' || target.media.length > 0)) {
      pendingRemoveItemIdx = idx;
      return;
    }
    items = items.filter((_, i) => i !== idx);
  }

  function confirmRemoveItem() {
    if (pendingRemoveItemIdx === null) return;
    items = items.filter((_, i) => i !== pendingRemoveItemIdx);
    pendingRemoveItemIdx = null;
  }

  function moveItem(idx: number, dir: -1 | 1) {
    const target = idx + dir;
    if (target < 0 || target >= items.length) return;
    const next = items.slice();
    const [moved] = next.splice(idx, 1);
    next.splice(target, 0, moved);
    items = next;
  }

  async function handleUploadForItem(idx: number, e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const files = input.files;
    if (!files || files.length === 0) return;
    uploadingIndex = idx;
    try {
      for (const file of Array.from(files)) {
        if (items[idx].media.length >= 20) {
          toast.error('Maksimal 20 gambar per item.');
          break;
        }
        const fd = new FormData();
        fd.append('file', file);
        const res = await api.postForm<{ media: Media }>('/api/media', fd);
        workspace.rememberMedia(res.media);
        items[idx].media = [...items[idx].media, res.media];
      }
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengunggah gambar.');
    } finally {
      uploadingIndex = null;
      input.value = '';
    }
  }

  function removeItemMedia(idx: number, mediaId: number) {
    items[idx].media = items[idx].media.filter((m) => m.id !== mediaId);
  }

  function moveItemMedia(idx: number, mediaIdx: number, dir: -1 | 1) {
    const target = mediaIdx + dir;
    const list = items[idx]?.media;
    if (!list || target < 0 || target >= list.length) return;
    const next = list.slice();
    const [moved] = next.splice(mediaIdx, 1);
    next.splice(target, 0, moved);
    items[idx].media = next;
  }

  async function uploadFilesForItem(idx: number, files: File[]) {
    if (files.length === 0 || isReadOnly) return;
    uploadingIndex = idx;
    try {
      for (const file of files) {
        if (items[idx].media.length >= 20) {
          toast.error('Maksimal 20 gambar per item.');
          break;
        }
        const fd = new FormData();
        fd.append('file', file, file.name || `image-${Date.now()}.png`);
        const res = await api.postForm<{ media: Media }>('/api/media', fd);
        workspace.rememberMedia(res.media);
        items[idx].media = [...items[idx].media, res.media];
      }
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengunggah gambar.');
    } finally {
      uploadingIndex = null;
    }
  }

  async function handleDropOnItem(idx: number, e: DragEvent) {
    dragOverIdx = null;
    if (isReadOnly) return;
    const files = Array.from(e.dataTransfer?.files ?? []).filter((f) =>
      f.type.startsWith('image/')
    );
    if (files.length === 0) return;
    e.preventDefault();
    await uploadFilesForItem(idx, files);
    toast.success('Gambar berhasil diunggah.');
  }

  function focusItemEditor(idx: number) {
    activeItemIdx = idx;
    const el = document.querySelector<HTMLTextAreaElement>(`textarea[data-item-idx="${idx}"]`);
    el?.focus();
  }

  async function handlePasteOnItem(idx: number, e: ClipboardEvent) {
    if (isReadOnly) return;
    const clipItems = Array.from(e.clipboardData?.items ?? []);
    const imgFiles = clipItems
      .filter((ci) => ci.kind === 'file' && ci.type.startsWith('image/'))
      .map((ci) => ci.getAsFile())
      .filter((f): f is File => f !== null);
    if (imgFiles.length === 0) return;
    e.preventDefault();
    uploadingIndex = idx;
    try {
      for (const file of imgFiles) {
        if (items[idx].media.length >= 20) {
          toast.error('Maksimal 20 gambar per item.');
          break;
        }
        const fd = new FormData();
        fd.append('file', file, file.name || `paste-${Date.now()}.png`);
        const res = await api.postForm<{ media: Media }>('/api/media', fd);
        workspace.rememberMedia(res.media);
        items[idx].media = [...items[idx].media, res.media];
      }
      toast.success('Gambar dari clipboard terpasang.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal mengunggah gambar dari clipboard.');
    } finally {
      uploadingIndex = null;
    }
  }

  function splitLongText(idx: number) {
    const raw = items[idx]?.text?.trim() ?? '';
    if (raw.length <= 500) return;
    const chunks: string[] = [];
    const paragraphs = raw.split(/\n{2,}/);
    let current = '';
    const pushCurrent = () => {
      if (current.trim()) {
        chunks.push(current.trim());
        current = '';
      }
    };
    for (const para of paragraphs) {
      const p = para.trim();
      if (!p) continue;
      if (p.length <= 500) {
        if ((current ? current.length + 2 : 0) + p.length <= 500) {
          current = current ? `${current}\n\n${p}` : p;
        } else {
          pushCurrent();
          current = p;
        }
        continue;
      }
      // Split long paragraph by sentence or word boundary
      const sentences = p.split(/(?<=[.!?])\s+/);
      for (const s of sentences) {
        if (s.length > 500) {
          pushCurrent();
          const words = s.split(/\s+/);
          let line = '';
          for (const w of words) {
            if ((line ? line.length + 1 : 0) + w.length <= 500) {
              line = line ? `${line} ${w}` : w;
            } else {
              if (line) chunks.push(line);
              line = w.slice(0, 500);
            }
          }
          if (line) current = line;
        } else if ((current ? current.length + 1 : 0) + s.length <= 500) {
          current = current ? `${current} ${s}` : s;
        } else {
          pushCurrent();
          current = s;
        }
      }
    }
    pushCurrent();
    if (chunks.length <= 1) return;
    const remainingSlots = 20 - (items.length - 1);
    if (chunks.length > remainingSlots) {
      toast.error(`Terlalu panjang: butuh ${chunks.length} item, sisa slot ${remainingSlots}.`);
      return;
    }
    const existingMedia = items[idx].media;
    const newItems: DraftItemState[] = chunks.map((text, ci) => ({
      localId: ci === 0 ? items[idx].localId : crypto.randomUUID(),
      text,
      media: ci === 0 ? existingMedia : []
    }));
    const next = items.slice();
    next.splice(idx, 1, ...newItems);
    items = next;
    toast.success(`Teks dipecah menjadi ${chunks.length} item.`);
  }

  function appendCtaSnippet() {
    const snippet = appSettings.data?.cta_snippet?.trim();
    if (!snippet) {
      toast.info('Atur CTA penutup dulu di Pengaturan.');
      return;
    }
    const last = items[items.length - 1];
    if (last && !last.text.trim() && last.media.length === 0) {
      items[items.length - 1].text = snippet;
      toast.success('CTA penutup ditempel ke item terakhir.');
      return;
    }
    if (items.length >= 20) {
      toast.error('Maksimal 20 item per utas.');
      return;
    }
    items = [...items, { localId: crypto.randomUUID(), text: snippet, media: [] }];
    toast.success('CTA penutup ditambahkan sebagai item terakhir.');
  }

  function openComposerForItem(idx: number) {
    snapshotDraft();
    workspace.composerReturnTarget = {
      route: postId ? `/posts/${postId}` : '/posts/new',
      itemIndex: idx
    };
    router.navigate('/composer');
  }

  function attachFromRecent(media: Media) {
    if (pickerIndex === null) return;
    const target = items[pickerIndex];
    if (!target) return;
    if (target.media.some((m) => m.id === media.id)) {
      toast.info('Gambar sudah terpasang di item ini.');
      return;
    }
    if (target.media.length >= 20) {
      toast.error('Maksimal 20 gambar per item.');
      return;
    }
    target.media = [...target.media, media];
    pickerIndex = null;
  }

  function buildPayload(): PostInput | null {
    const hasOverLimit = items.some((it) => it.text.length > 500);
    if (hasOverLimit) {
      toast.error('Ada item yang melebihi batas 500 karakter.');
      return null;
    }
    const emptyItem = items.some((it) => !it.text.trim() && it.media.length === 0);
    if (emptyItem) {
      toast.error('Setiap item harus berisi teks atau gambar.');
      return null;
    }
    return {
      title: title.trim(),
      topic_tag: topicTag.trim() ? topicTag.trim() : null,
      reply_control: replyControl,
      items: items.map((it) => ({
        text: it.text,
        media_ids: it.media.map((m) => m.id)
      })),
      campaign_ids: selectedCampaignIds
    };
  }

  async function savePost(silentToast = false): Promise<Post | null> {
    const payload = buildPayload();
    if (!payload) return null;

    saving = true;
    fieldErrors = {};
    try {
      let saved: Post;
      if (post) {
        const res = await api.put<{ post: Post }>(`/api/posts/${post.id}`, payload);
        saved = res.post;
      } else {
        const res = await api.post<{ post: Post }>('/api/posts', payload);
        saved = res.post;
      }
      post = saved;
      workspace.editorDraft = null;
      savedSnapshot = serializeDraft();
      restorableDraft = null;
      try {
        localStorage.removeItem(localDraftKey);
      } catch {
        // ignore
      }
      if (!postId) {
        router.navigate(`/posts/${saved.id}`, { replace: true });
      }
      if (!silentToast) toast.success('Draf disimpan.');
      return saved;
    } catch (err) {
      if (err instanceof ApiError) {
        fieldErrors = err.errors;
        toast.error(err.message);
      } else {
        toast.error('Gagal menyimpan utas.');
      }
      return null;
    } finally {
      saving = false;
    }
  }

  async function handleScheduleSubmit(e: SubmitEvent) {
    e.preventDefault();
    if (!scheduleDate || !scheduleTime) {
      toast.error('Pilih tanggal dan jam terbit.');
      return;
    }
    scheduling = true;
    try {
      const saved = await savePost(true);
      if (!saved) return;
      const utcIso = localDateTimeToUtcIso(scheduleDate, scheduleTime, tz);
      const res = await api.post<{ post: Post }>(`/api/posts/${saved.id}/schedule`, {
        scheduled_at: utcIso
      });
      post = res.post;
      selectedCampaignIds = (res.post.campaigns ?? []).map((c) => c.id);
      scheduleOpen = false;
      toast.success('Utas dijadwalkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menjadwalkan utas.');
    } finally {
      scheduling = false;
    }
  }

  async function handleUnschedule() {
    if (!post) return;
    scheduling = true;
    try {
      const res = await api.post<{ post: Post }>(`/api/posts/${post.id}/unschedule`);
      post = res.post;
      selectedCampaignIds = (res.post.campaigns ?? []).map((c) => c.id);
      toast.success('Jadwal dibatalkan.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal membatalkan jadwal.');
    } finally {
      scheduling = false;
    }
  }

  async function handlePublishNow() {
    publishing = true;
    try {
      const saved = await savePost(true);
      if (!saved) return;
      const res = await api.post<{ post: Post }>(`/api/posts/${saved.id}/publish`);
      post = res.post;
      selectedCampaignIds = (res.post.campaigns ?? []).map((c) => c.id);
      publishConfirmOpen = false;
      toast.success('Utas diterbitkan ke Threads.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menerbitkan utas.');
    } finally {
      publishing = false;
    }
  }

  async function handleDuplicate() {
    if (!post) return;
    duplicating = true;
    try {
      const res = await api.post<{ post: Post }>(`/api/posts/${post.id}/duplicate`);
      workspace.editorDraft = null;
      toast.success('Utas diduplikasi sebagai draf baru.');
      router.navigate(`/posts/${res.post.id}`);
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menduplikasi utas.');
    } finally {
      duplicating = false;
    }
  }

  async function handleDelete() {
    if (!post) return;
    deleting = true;
    try {
      await api.del(`/api/posts/${post.id}`);
      workspace.editorDraft = null;
      deleteConfirmOpen = false;
      toast.success('Utas dihapus.');
      router.navigate('/posts', { replace: true });
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menghapus utas.');
    } finally {
      deleting = false;
    }
  }

  function applyAiDraftResult(res: AiThreadResponse) {
    title = res.title || title;
    if (res.topic_tag) topicTag = res.topic_tag;
    items = res.items.map((it) => ({
      localId: crypto.randomUUID(),
      text: it.text,
      media: [],
      imageHint: it.image_hint
    }));
    aiSheetOpen = false;
    toast.success('Draf AI diterapkan.');
    if (res.visuals) void runAutoVisuals(res.visuals);
  }

  function handleAiDraftGenerated(res: AiThreadResponse) {
    const hasExisting = items.some((it) => it.text.trim().length > 0);
    if (hasExisting) {
      pendingAiDraft = res;
      confirmReplaceOpen = true;
    } else {
      applyAiDraftResult(res);
    }
  }

  function handleApplyHook(hook: string) {
    if (items.length === 0) return;
    items[0].text = hook;
    toast.success('Item 1 diperbarui.');
  }

  async function handleRewriteSubmit(e: SubmitEvent) {
    e.preventDefault();
    if (rewriteIndex === null) return;
    const target = items[rewriteIndex];
    if (!target) return;
    rewriting = true;
    try {
      const res = await api.post<{ text: string }>('/api/ai/rewrite', {
        text: target.text,
        instruction: rewriteInstruction.trim() || 'Buat lebih ringkas dan natural untuk Threads.'
      });
      target.text = res.text;
      rewriteIndex = null;
      rewriteInstruction = '';
      toast.success('Item ditulis ulang.');
    } catch (err) {
      toast.error(err instanceof ApiError ? err.message : 'Gagal menulis ulang item.');
    } finally {
      rewriting = false;
    }
  }
</script>

<svelte:window onkeydown={handleEditorKeydown} onbeforeunload={handleBeforeUnload} />

{#if post && post.status === 'published'}
  <PublishedPost bind:post onduplicate={handleDuplicate} ondelete={() => (deleteConfirmOpen = true)} {duplicating} />
{:else}
<div class="space-y-4">
  <!-- Header Bar -->
  <div class="sticky top-0 z-20 -mx-4 px-4 py-2.5 bg-background/95 backdrop-blur-sm border-b border-border/60 sm:-mx-6 sm:px-6 flex flex-wrap items-center justify-between gap-2">
    <div class="flex items-center gap-2 min-w-0">
      <Button
        variant="ghost"
        size="sm"
        href="/posts"
        onclick={(e: MouseEvent) => {
          e.preventDefault();
          workspace.editorDraft = null;
          router.navigate('/posts');
        }}
        class="gap-1.5 px-2 h-8"
      >
        <ArrowLeft class="size-4" aria-hidden="true" />
        Utas
      </Button>
      {#if post}
        <Badge class={statusBadgeClass(post.status)}>{statusLabel(post.status)}</Badge>
      {/if}
      {#if isDirty}
        <span class="inline-flex items-center gap-1.5 text-xs font-medium text-amber-600 dark:text-amber-400">
          <span class="size-1.5 rounded-full bg-amber-500" aria-hidden="true"></span>
          Belum disimpan
        </span>
      {:else if post && !isReadOnly}
        <span class="text-xs text-muted-foreground">Tersimpan</span>
      {/if}
    </div>

    <div class="flex flex-wrap items-center gap-1.5">
      <Button
        variant={focusMode ? 'secondary' : 'ghost'}
        size="sm"
        onclick={() => (focusMode = !focusMode)}
        class="hidden lg:inline-flex gap-1.5 h-8 px-2.5 text-xs"
        title="Sembunyikan panel kanan & metadata untuk fokus menulis"
      >
        {#if focusMode}
          <Minimize2 class="size-3.5" aria-hidden="true" />
          Keluar fokus
        {:else}
          <Maximize2 class="size-3.5" aria-hidden="true" />
          Mode fokus
        {/if}
      </Button>
      <Button variant="outline" size="sm" class="lg:hidden gap-1.5 h-8 text-xs" onclick={() => (previewSheetOpen = true)}>
        <Eye class="size-3.5" aria-hidden="true" />
        Pratinjau
      </Button>
      <Button
        variant="ghost"
        size="sm"
        disabled={exporting || saving}
        onclick={handleExport}
        class="gap-1.5 h-8 px-2.5 text-xs"
        title="Unduh naskah dan gambar dalam ZIP untuk dikirim ke agency"
      >
        {#if exporting}
          <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
        {:else}
          <Download class="size-3.5" aria-hidden="true" />
        {/if}
        Ekspor
      </Button>
      {#if post}
        <Button
          variant="ghost"
          size="sm"
          disabled={duplicating}
          onclick={handleDuplicate}
          class="gap-1.5 h-8 px-2.5 text-xs"
          title="Duplikat utas ini"
        >
          <Copy class="size-3.5" aria-hidden="true" />
          <span class="hidden sm:inline">Duplikat</span>
        </Button>
        <Button
          variant="ghost"
          size="sm"
          disabled={deleting}
          onclick={() => (deleteConfirmOpen = true)}
          class="text-destructive hover:text-destructive h-8 w-8 p-0"
          aria-label="Hapus utas"
          title="Hapus utas"
        >
          <Trash2 class="size-3.5" aria-hidden="true" />
        </Button>
      {/if}

      {#if !isReadOnly}
        <span class="hidden sm:inline-block h-4 w-px bg-border mx-0.5" aria-hidden="true"></span>
        <Button
          variant="outline"
          size="sm"
          class="lg:hidden gap-1.5 h-8 text-xs"
          onclick={() => (aiSheetOpen = true)}
        >
          <Sparkles class="size-3.5" aria-hidden="true" />
          Asisten AI
        </Button>

        <Button
          variant="outline"
          size="sm"
          disabled={saving || publishing}
          onclick={() => savePost(false)}
          class="gap-1.5 h-8 text-xs"
          title="Simpan draf (Cmd/Ctrl+S)"
        >
          {#if saving}
            <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
          {:else}
            <Save class="size-3.5" aria-hidden="true" />
          {/if}
          Simpan draf
        </Button>

        <Button
          variant="outline"
          size="sm"
          disabled={saving || scheduling || publishing}
          onclick={() => (scheduleOpen = true)}
          class="gap-1.5 h-8 text-xs"
        >
          <CalendarClock class="size-3.5" aria-hidden="true" />
          Jadwalkan
        </Button>

        <Button
          size="sm"
          disabled={saving || publishing}
          onclick={() => (publishConfirmOpen = true)}
          class="gap-1.5 h-8 text-xs font-medium"
        >
          <Send class="size-3.5" aria-hidden="true" />
          Terbitkan sekarang
        </Button>
      {/if}
    </div>
  </div>

  {#if loading}
    <div class="space-y-4">
      <Skeleton class="h-24 w-full rounded-xl" />
      <Skeleton class="h-48 w-full rounded-xl" />
    </div>
  {:else if loadError}
    <Card.Root>
      <Card.Content class="py-8 text-center space-y-3">
        <p class="text-sm text-destructive">{loadError}</p>
        <Button variant="outline" size="sm" onclick={loadPost} class="gap-2">
          <RefreshCw class="size-4" aria-hidden="true" />
          Coba lagi
        </Button>
      </Card.Content>
    </Card.Root>
  {:else}
    {#if post?.status === 'failed' && post.error}
      <div
        role="alert"
        class="flex flex-col sm:flex-row sm:items-center justify-between gap-3 rounded-xl border border-destructive/40 bg-destructive/10 p-4 text-sm text-destructive"
      >
        <div>
          <p class="font-semibold">Gagal terbit ke Threads</p>
          <p class="mt-0.5 text-xs opacity-90">{post.error}</p>
        </div>
        <Button
          size="sm"
          variant="destructive"
          onclick={() => (publishConfirmOpen = true)}
          disabled={publishing}
          class="shrink-0"
        >
          Coba lagi
        </Button>
      </div>
    {/if}

    {#if post?.status === 'scheduled' && post.scheduled_at}
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-brand/50 bg-brand/10 px-4 py-3 text-sm">
        <span>Dijadwalkan terbit pada <strong>{formatDateTime(post.scheduled_at, tz)}</strong></span>
        <Button variant="outline" size="sm" onclick={handleUnschedule} disabled={scheduling}>
          Batalkan jadwal
        </Button>
      </div>
    {/if}

    {#if post?.status === 'published'}
      <div class="flex flex-wrap items-center justify-between gap-3 rounded-xl border border-border bg-card px-4 py-3 text-sm">
        <div>
          <span class="font-medium">Terbit pada {formatDateTime(post.published_at, tz)}</span>
          {#if post.metrics}
            <span class="text-muted-foreground ml-2">
              · {formatNumber(post.metrics.views)} tayangan · {formatNumber(post.metrics.likes)} suka · {formatNumber(post.metrics.replies)} balasan
            </span>
          {/if}
        </div>
        {#if post.permalink}
          <a
            href={post.permalink}
            target="_blank"
            rel="noopener noreferrer"
            class="inline-flex items-center gap-1.5 text-xs font-semibold underline underline-offset-4"
          >
            Buka di Threads
            <ExternalLink class="size-3.5" aria-hidden="true" />
          </a>
        {/if}
      </div>
    {/if}

    {#if restorableDraft}
      <div class="flex flex-wrap items-center justify-between gap-2 rounded-xl border border-amber-500/40 bg-amber-500/10 px-4 py-2.5 text-xs">
        <span>Ada draf lokal yang belum tersimpan dari sesi sebelumnya.</span>
        <div class="flex items-center gap-2">
          <Button size="sm" variant="default" class="h-7 px-2.5 text-xs" onclick={applyRestoredDraft}>Pulihkan</Button>
          <Button size="sm" variant="ghost" class="h-7 px-2 text-xs" onclick={dismissRestoredDraft}>Abaikan</Button>
        </div>
      </div>
    {/if}

    <div class="grid gap-6 {focusMode ? 'max-w-2xl mx-auto' : 'lg:grid-cols-[1fr_340px] xl:grid-cols-[1fr_380px]'} items-start">
      <!-- Left: Thread Chain Editor -->
      <div class="space-y-4">
        {#if !focusMode}
        <Card.Root class="overflow-hidden">
          <button
            type="button"
            onclick={() => (metaExpanded = !metaExpanded)}
            aria-expanded={metaExpanded}
            class="w-full flex items-center justify-between gap-3 px-4 py-2.5 text-left hover:bg-muted/40 transition-colors"
          >
            <span class="inline-flex items-center gap-2 text-xs font-semibold text-foreground">
              <SlidersHorizontal class="size-3.5 text-muted-foreground" aria-hidden="true" />
              Pengaturan utas
              {#if !metaExpanded}
                <span class="font-normal text-muted-foreground truncate max-w-[320px]">
                  {[title.trim(), topicTag.trim() ? `#${topicTag.trim()}` : ''].filter(Boolean).join(' · ') || 'Judul, topik, balasan, campaign'}
                </span>
              {/if}
            </span>
            {#if metaExpanded}
              <ChevronUp class="size-4 text-muted-foreground shrink-0" aria-hidden="true" />
            {:else}
              <ChevronDown class="size-4 text-muted-foreground shrink-0" aria-hidden="true" />
            {/if}
          </button>
          {#if metaExpanded}
          <Card.Content class="px-4 pb-4 pt-1 grid gap-3.5 sm:grid-cols-2 border-t border-border/60">
            <div class="space-y-1.5">
              <Label for="post-title" class="text-xs">Judul internal</Label>
              <Input
                id="post-title"
                placeholder="Misal: Listrik Mac mini remote"
                bind:value={title}
                disabled={isReadOnly}
                class="h-9"
              />
              {#if fieldErrors.title?.[0]}
                <p class="text-xs text-destructive">{fieldErrors.title[0]}</p>
              {/if}
            </div>
            <div class="space-y-1.5">
              <Label for="post-topic" class="text-xs">Tag topik Threads</Label>
              <Input
                id="post-topic"
                placeholder="Misal: Kerja Remote"
                bind:value={topicTag}
                disabled={isReadOnly}
                class="h-9"
              />
              {#if fieldErrors.topic_tag?.[0]}
                <p class="text-xs text-destructive">{fieldErrors.topic_tag[0]}</p>
              {/if}
            </div>
            <div class="space-y-1.5 {availableCampaigns.length === 0 ? 'sm:col-span-2' : ''}">
              <Label for="post-reply-control" class="flex items-center gap-1.5 text-xs">
                <MessageSquareLock class="size-3.5 text-muted-foreground" aria-hidden="true" />
                Siapa yang boleh membalas
              </Label>
              <select
                id="post-reply-control"
                bind:value={replyControl}
                disabled={isReadOnly}
                class="h-9 w-full rounded-md border border-input bg-background px-3 text-sm"
              >
                <option value="">Default akun (Semua orang)</option>
                <option value="everyone">Semua orang</option>
                <option value="accounts_you_follow">Akun yang Anda ikuti</option>
                <option value="mentioned_only">Hanya yang disebut (@mention)</option>
              </select>
            </div>
            {#if availableCampaigns.length > 0}
              <div class="space-y-1.5">
                <Label class="flex items-center gap-1.5 text-xs">
                  <FolderKanban class="size-3.5 text-muted-foreground" aria-hidden="true" />
                  Campaign (opsional)
                </Label>
                <div class="flex flex-wrap gap-1.5 pt-0.5">
                  {#each availableCampaigns as c (c.id)}
                    {@const active = selectedCampaignIds.includes(c.id)}
                    <button
                      type="button"
                      disabled={isReadOnly}
                      onclick={() => toggleCampaignId(c.id)}
                      class="inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-xs transition-colors disabled:opacity-60 {active
                        ? 'border-primary bg-primary text-primary-foreground font-medium'
                        : 'border-border bg-background text-muted-foreground hover:text-foreground hover:bg-muted/50'}"
                    >
                      {c.name}
                    </button>
                  {/each}
                </div>
              </div>
            {/if}
          </Card.Content>
          {/if}
        </Card.Root>
        {/if}

        <!-- Chain items -->
        <div class="space-y-0">
          {#each items as item, idx (item.localId)}
            {@const charCount = item.text.length}
            {@const overLimit = charCount > 500}
            {@const nearLimit = !overLimit && charCount >= 450}
            {@const itemErr = fieldErrors[`items.${idx}.text`]?.[0]}
            {@const publishedItem = post?.items?.[idx]}
            {@const isActive = activeItemIdx === idx}
            {@const isDragOver = dragOverIdx === idx}

            <div class="relative flex gap-3 pb-3.5">
              <!-- Step node + connecting line -->
              <div class="flex flex-col items-center shrink-0 pt-2">
                <button
                  type="button"
                  onclick={() => focusItemEditor(idx)}
                  class="size-8 rounded-full text-xs font-semibold flex items-center justify-center border transition-colors {isActive
                    ? 'bg-primary text-primary-foreground border-primary'
                    : 'bg-muted text-muted-foreground border-border hover:text-foreground'}"
                  aria-label={`Fokus ke post ${idx + 1}`}
                >
                  {idx + 1}
                </button>
                {#if idx < items.length - 1 || !isReadOnly}
                  <div class="w-0.5 flex-1 bg-border/80 mt-1.5"></div>
                {/if}
              </div>

              <!-- Item Card -->
              <Card.Root
                class="flex-1 min-w-0 transition-colors {isDragOver
                  ? 'border-primary ring-2 ring-primary/30'
                  : isActive
                    ? 'border-foreground/30 shadow-xs'
                    : ''}"
                ondragover={(e: DragEvent) => {
                  if (isReadOnly) return;
                  if (e.dataTransfer?.types.includes('Files')) {
                    e.preventDefault();
                    dragOverIdx = idx;
                  }
                }}
                ondragleave={() => {
                  if (dragOverIdx === idx) dragOverIdx = null;
                }}
                ondrop={(e: DragEvent) => handleDropOnItem(idx, e)}
              >
                <Card.Content class="p-3.5 space-y-2.5">
                  <!-- Card Header: label + counter + item controls -->
                  <div class="flex items-center justify-between gap-2">
                    <div class="flex items-center gap-2 min-w-0">
                      <span class="text-xs font-semibold text-foreground">
                        Post {idx + 1}
                      </span>
                      {#if idx === 0}
                        <span class="text-[11px] text-muted-foreground">Hook pembuka</span>
                      {/if}
                      {#if isDragOver}
                        <span class="text-[11px] font-medium text-primary">Lepaskan untuk unggah gambar</span>
                      {/if}
                    </div>

                    <div class="flex items-center gap-1">
                      <span
                        class="text-xs tabular-nums mr-1 {overLimit
                          ? 'text-destructive font-semibold'
                          : nearLimit
                            ? 'text-amber-600 dark:text-amber-400 font-medium'
                            : 'text-muted-foreground'}"
                      >
                        {charCount}/500
                      </span>

                      {#if !isReadOnly}
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          class="size-7"
                          disabled={idx === 0}
                          onclick={() => moveItem(idx, -1)}
                          aria-label="Naikkan item"
                          title="Geser ke atas"
                        >
                          <ArrowUp class="size-3.5" aria-hidden="true" />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          class="size-7"
                          disabled={idx === items.length - 1}
                          onclick={() => moveItem(idx, 1)}
                          aria-label="Turunkan item"
                          title="Geser ke bawah"
                        >
                          <ArrowDown class="size-3.5" aria-hidden="true" />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          class="size-7"
                          disabled={items.length >= 20}
                          onclick={() => addItemAfter(idx)}
                          aria-label="Tambah item di bawah"
                          title="Sisipkan post di bawah"
                        >
                          <Plus class="size-3.5" aria-hidden="true" />
                        </Button>
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon"
                          class="size-7 text-destructive hover:text-destructive"
                          disabled={items.length <= 1}
                          onclick={() => removeItem(idx)}
                          aria-label="Hapus item"
                          title="Hapus post ini"
                        >
                          <Trash2 class="size-3.5" aria-hidden="true" />
                        </Button>
                      {/if}
                    </div>
                  </div>

                  <div class="space-y-1.5">
                    <Textarea
                      data-item-idx={idx}
                      rows={4}
                      placeholder={idx === 0 ? 'Tulis hook pembuka... (bisa paste atau drag & drop gambar)' : 'Lanjutkan utas...'}
                      bind:value={item.text}
                      disabled={isReadOnly}
                      onfocus={() => (activeItemIdx = idx)}
                      onpaste={(e) => handlePasteOnItem(idx, e)}
                      class="resize-y min-h-[104px] bg-background/60"
                      aria-label={`Teks item ${idx + 1}`}
                    />
                    <div class="h-0.5 w-full rounded-full bg-muted overflow-hidden" aria-hidden="true">
                      <div
                        class="h-full transition-all duration-150 {overLimit
                          ? 'bg-destructive'
                          : nearLimit
                            ? 'bg-amber-500'
                            : 'bg-foreground/35'}"
                        style="width: {Math.min(100, (charCount / 500) * 100)}%"
                      ></div>
                    </div>
                  </div>

                  {#if !isReadOnly && overLimit}
                    <div class="flex items-center justify-between gap-2 rounded-lg border border-amber-500/40 bg-amber-500/10 px-3 py-1.5 text-xs">
                      <span class="text-amber-700 dark:text-amber-300">Melebihi 500 karakter ({charCount}). Pecah otomatis jadi beberapa item?</span>
                      <Button type="button" size="sm" variant="secondary" class="h-7 px-2.5 text-xs gap-1 shrink-0" onclick={() => splitLongText(idx)}>
                        <Scissors class="size-3" aria-hidden="true" />
                        Pecah jadi utas
                      </Button>
                    </div>
                  {/if}

                  {#if item.imageHint}
                    <p class="text-xs text-muted-foreground bg-muted/60 rounded-md px-2.5 py-1.5">
                      Saran gambar: {item.imageHint}
                    </p>
                  {/if}

                  {#if autoVisual[item.localId]}
                    <p class="flex items-center gap-2 text-xs text-muted-foreground">
                      <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
                      AI sedang membuat gambar untuk item ini...
                    </p>
                  {/if}

                  {#if itemErr}
                    <p class="text-xs text-destructive">{itemErr}</p>
                  {/if}

                  <!-- Attached Media -->
                  {#if item.media.length > 0}
                    <div class="flex flex-wrap gap-2.5 pt-0.5">
                      {#each item.media as m, mIdx (m.id)}
                        <div class="relative group">
                          <img
                            src={m.url}
                            alt=""
                            width="96"
                            height="96"
                            class="h-24 {item.media.length === 1 ? 'w-auto min-w-20 max-w-44' : 'w-24'} rounded-lg object-cover border border-border bg-muted"
                          />
                          {#if !isReadOnly}
                            <button
                              type="button"
                              onclick={() => removeItemMedia(idx, m.id)}
                              class="absolute -top-1.5 -right-1.5 size-5 rounded-full bg-zinc-900 text-white flex items-center justify-center shadow opacity-85 group-hover:opacity-100 focus-visible:opacity-100 transition-opacity"
                              aria-label="Hapus gambar"
                            >
                              <X class="size-3" aria-hidden="true" />
                            </button>
                            {#if item.media.length > 1}
                              <div class="absolute inset-x-1 bottom-1 flex items-center justify-between opacity-0 group-hover:opacity-100 focus-within:opacity-100 transition-opacity">
                                <button
                                  type="button"
                                  disabled={mIdx === 0}
                                  onclick={() => moveItemMedia(idx, mIdx, -1)}
                                  class="size-5 rounded bg-zinc-950/80 text-white flex items-center justify-center disabled:opacity-30"
                                  aria-label="Geser kiri"
                                >
                                  <ChevronLeft class="size-3" aria-hidden="true" />
                                </button>
                                <button
                                  type="button"
                                  disabled={mIdx === item.media.length - 1}
                                  onclick={() => moveItemMedia(idx, mIdx, 1)}
                                  class="size-5 rounded bg-zinc-950/80 text-white flex items-center justify-center disabled:opacity-30"
                                  aria-label="Geser kanan"
                                >
                                  <ChevronRight class="size-3" aria-hidden="true" />
                                </button>
                              </div>
                            {/if}
                          {/if}
                        </div>
                      {/each}
                    </div>
                  {/if}

                  {#if isReadOnly && publishedItem}
                    <div class="flex flex-wrap items-center justify-between gap-2 pt-1 text-xs text-muted-foreground border-t border-border">
                      {#if publishedItem.metrics}
                        <div class="flex items-center gap-3">
                          <span class="inline-flex items-center gap-1">
                            <Eye class="size-3.5" aria-hidden="true" />
                            {formatNumber(publishedItem.metrics.views)}
                          </span>
                          <span class="inline-flex items-center gap-1">
                            <Heart class="size-3.5" aria-hidden="true" />
                            {formatNumber(publishedItem.metrics.likes)}
                          </span>
                          <span class="inline-flex items-center gap-1">
                            <MessageCircle class="size-3.5" aria-hidden="true" />
                            {formatNumber(publishedItem.metrics.replies)}
                          </span>
                          <span class="inline-flex items-center gap-1">
                            <Repeat2 class="size-3.5" aria-hidden="true" />
                            {formatNumber(publishedItem.metrics.reposts)}
                          </span>
                        </div>
                      {:else}
                        <span>Belum ada metrik.</span>
                      {/if}
                      {#if publishedItem.permalink}
                        <a
                          href={publishedItem.permalink}
                          target="_blank"
                          rel="noopener noreferrer"
                          class="inline-flex items-center gap-1 font-medium text-foreground underline underline-offset-2"
                        >
                          Permalink <ExternalLink class="size-3" aria-hidden="true" />
                        </a>
                      {/if}
                    </div>
                  {/if}

                  <!-- Item content toolbar -->
                  {#if !isReadOnly}
                    <div class="flex flex-wrap items-center gap-1 pt-1 border-t border-border/60">
                      <input
                        bind:this={fileInputs[item.localId]}
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        multiple
                        class="hidden"
                        onchange={(e) => handleUploadForItem(idx, e)}
                      />
                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        disabled={uploadingIndex === idx}
                        onclick={() => fileInputs[item.localId]?.click()}
                        class="h-8 px-2.5 text-xs gap-1.5 text-muted-foreground hover:text-foreground"
                      >
                        {#if uploadingIndex === idx}
                          <Loader2 class="size-3.5 animate-spin" aria-hidden="true" />
                        {:else}
                          <Upload class="size-3.5" aria-hidden="true" />
                        {/if}
                        Unggah
                      </Button>

                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onclick={() => openComposerForItem(idx)}
                        class="h-8 px-2.5 text-xs gap-1.5 text-muted-foreground hover:text-foreground"
                      >
                        <ImagePlus class="size-3.5" aria-hidden="true" />
                        Komposer
                      </Button>

                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onclick={() => openMediaPicker(idx)}
                        class="h-8 px-2.5 text-xs gap-1.5 text-muted-foreground hover:text-foreground"
                      >
                        <Images class="size-3.5" aria-hidden="true" />
                        Pilih
                      </Button>

                      <span class="hidden sm:inline-block h-4 w-px bg-border mx-1" aria-hidden="true"></span>

                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onclick={() => openVisual(idx)}
                        class="h-8 px-2.5 text-xs gap-1.5 text-muted-foreground hover:text-foreground"
                      >
                        <Palette class="size-3.5" aria-hidden="true" />
                        Gambar AI
                      </Button>

                      <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onclick={() => {
                          rewriteIndex = idx;
                          rewriteInstruction = '';
                        }}
                        class="h-8 px-2.5 text-xs gap-1.5 text-muted-foreground hover:text-foreground"
                      >
                        <Wand2 class="size-3.5" aria-hidden="true" />
                        Tulis ulang
                      </Button>
                    </div>
                  {/if}
                </Card.Content>
              </Card.Root>
            </div>
          {/each}

          {#if !isReadOnly}
            <div class="flex items-center gap-3 pt-0.5">
              <div class="size-8 rounded-full border border-dashed border-border flex items-center justify-center text-muted-foreground shrink-0">
                <Plus class="size-3.5" aria-hidden="true" />
              </div>
              <div class="flex-1 flex flex-wrap items-center justify-between gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  disabled={items.length >= 20}
                  onclick={() => {
                    addItemAfter(items.length - 1);
                    setTimeout(() => focusItemEditor(items.length - 1), 0);
                  }}
                  class="flex-1 sm:flex-initial justify-center border-dashed h-9 px-4 text-xs gap-1.5 text-muted-foreground hover:text-foreground"
                >
                  <Plus class="size-3.5" aria-hidden="true" />
                  Tambah post berikutnya ({items.length}/20)
                </Button>
                {#if appSettings.data?.cta_snippet?.trim()}
                  <Button type="button" variant="outline" size="sm" onclick={appendCtaSnippet} class="h-9 gap-1.5 text-xs">
                    <BookmarkCheck class="size-3.5" aria-hidden="true" />
                    Tempel CTA penutup
                  </Button>
                {/if}
              </div>
            </div>
          {/if}
        </div>
      </div>

      <!-- Right: Desktop AI Panel -->
      {#if !focusMode}
      <aside class="hidden lg:block sticky top-16 space-y-3">
        <Tabs.Root bind:value={sideTab}>
          <Tabs.List class="w-full">
            <Tabs.Trigger value="preview" class="flex-1 gap-1.5"><Eye class="size-4" aria-hidden="true" /> Pratinjau</Tabs.Trigger>
            <Tabs.Trigger value="ai" class="flex-1 gap-1.5"><Sparkles class="size-4" aria-hidden="true" /> Asisten AI</Tabs.Trigger>
          </Tabs.List>
        </Tabs.Root>
        {#if sideTab === 'preview'}
          <ThreadsPreview
            {items}
            topicTag={topicTag}
            activeIndex={activeItemIdx}
            username={appSettings.data?.threads.username || 'akun.anda'}
            picture={appSettings.data?.threads.profile_picture_url || ''}
            onselectitem={focusItemEditor}
          />
        {:else}
          <Card.Root class="max-h-[calc(100vh-8.5rem)] overflow-y-auto">
            <Card.Content class="pt-5">
              <AiPanel
                disabled={isReadOnly}
                initialBrief={initialAiBrief}
                onApplyDraft={handleAiDraftGenerated}
                onApplyHook={handleApplyHook}
              />
            </Card.Content>
          </Card.Root>
        {/if}
      </aside>
      {/if}
    </div>
  {/if}
</div>
{/if}

<Sheet.Root bind:open={previewSheetOpen}>
  <Sheet.Content side="bottom" class="rounded-t-xl max-h-[90dvh] overflow-y-auto pb-6">
    <Sheet.Header class="text-left pb-3">
      <Sheet.Title>Pratinjau di Threads</Sheet.Title>
    </Sheet.Header>
    <ThreadsPreview
      {items}
      topicTag={topicTag}
      username={appSettings.data?.threads.username || 'akun.anda'}
      picture={appSettings.data?.threads.profile_picture_url || ''}
    />
  </Sheet.Content>
</Sheet.Root>

<!-- Mobile AI Sheet -->
<Sheet.Root bind:open={aiSheetOpen}>
  <Sheet.Content side="bottom" class="rounded-t-xl max-h-[85dvh] overflow-y-auto pb-6">
    <Sheet.Header class="text-left pb-3">
      <Sheet.Title>Asisten AI</Sheet.Title>
    </Sheet.Header>
    <AiPanel
      disabled={isReadOnly}
      initialBrief={initialAiBrief}
      onApplyDraft={handleAiDraftGenerated}
      onApplyHook={handleApplyHook}
    />
  </Sheet.Content>
</Sheet.Root>

<!-- Confirm replace existing items with AI draft -->
<ConfirmDialog
  bind:open={confirmReplaceOpen}
  title="Ganti isi utas?"
  description="Draf dari AI akan menggantikan teks item yang sudah Anda tulis."
  confirmLabel="Ganti isi"
  variant="default"
  onconfirm={() => {
    if (pendingAiDraft) applyAiDraftResult(pendingAiDraft);
    confirmReplaceOpen = false;
    pendingAiDraft = null;
  }}
/>

<!-- Schedule Dialog -->
<Dialog.Root bind:open={scheduleOpen}>
  <Dialog.Content class="max-w-sm">
    <Dialog.Header>
      <Dialog.Title>Jadwalkan utas</Dialog.Title>
      <Dialog.Description>Zona waktu: {tz}</Dialog.Description>
    </Dialog.Header>
    {#if queue}
      <div class="rounded-xl border bg-brand/10 border-brand/40 p-3 space-y-2">
        <div class="flex items-start justify-between gap-3">
          <div>
            <p class="text-sm font-semibold">Masukkan antrean</p>
            {#if queue.next}
              <p class="text-xs text-muted-foreground mt-0.5">Slot kosong berikutnya: <span class="text-foreground font-medium">{formatDateTime(queue.next, tz)}</span> ({countdown(queue.next)})</p>
            {:else}
              <p class="text-xs text-muted-foreground mt-0.5">{queue.message}</p>
            {/if}
          </div>
          <Button size="sm" onclick={handleQueue} disabled={queueing || !queue.next}>
            {queueing ? 'Menyimpan...' : 'Antrekan'}
          </Button>
        </div>
      </div>
      <div class="flex items-center gap-2 text-xs text-muted-foreground"><span class="h-px flex-1 bg-border"></span>atau pilih sendiri<span class="h-px flex-1 bg-border"></span></div>
    {/if}
    <form onsubmit={handleScheduleSubmit} class="space-y-4">
      <div class="grid grid-cols-2 gap-3">
        <div class="space-y-1.5">
          <Label for="sched-date">Tanggal</Label>
          <Input id="sched-date" type="date" bind:value={scheduleDate} required />
        </div>
        <div class="space-y-1.5">
          <Label for="sched-time">Jam</Label>
          <Input id="sched-time" type="time" bind:value={scheduleTime} required />
        </div>
      </div>
      {#if queue && queue.slots.length > 0}
        <div class="flex flex-wrap gap-1.5">
          {#each queue.slots as slot (slot)}
            <button type="button" onclick={() => (scheduleTime = slot)} class="text-xs px-2.5 py-1 rounded-full border tabular-nums transition-colors {scheduleTime === slot ? 'bg-foreground text-background border-foreground' : 'hover:bg-muted'}">{slot}</button>
          {/each}
        </div>
      {/if}
      <Dialog.Footer class="gap-2">
        <Button type="button" variant="outline" onclick={() => (scheduleOpen = false)}>Batal</Button>
        <Button type="submit" disabled={scheduling}>
          {scheduling ? 'Menyimpan...' : 'Jadwalkan'}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Publish Confirm Dialog -->
<Dialog.Root bind:open={publishConfirmOpen}>
  <Dialog.Content class="max-w-sm">
    <Dialog.Header>
      <Dialog.Title>Terbitkan sekarang?</Dialog.Title>
      <Dialog.Description>
        Utas akan langsung diterbitkan ke akun Threads Anda. Proses ini bisa memakan waktu hingga 2 menit.
      </Dialog.Description>
    </Dialog.Header>
    <Dialog.Footer class="gap-2">
      <Button variant="outline" disabled={publishing} onclick={() => (publishConfirmOpen = false)}>
        Batal
      </Button>
      <Button disabled={publishing} onclick={handlePublishNow} class="gap-2">
        {#if publishing}
          <Loader2 class="size-4 animate-spin" aria-hidden="true" />
          Menerbitkan...
        {:else}
          Terbitkan
        {/if}
      </Button>
    </Dialog.Footer>
  </Dialog.Content>
</Dialog.Root>

<!-- Delete Confirm Dialog -->
<VisualDialog
  bind:open={visualOpen}
  itemNumber={(visualIndex ?? 0) + 1}
  text={visualIndex !== null ? (items[visualIndex]?.text ?? '') : ''}
  hint={visualIndex !== null ? (items[visualIndex]?.imageHint ?? '') : ''}
  itemMedia={visualIndex !== null ? (items[visualIndex]?.media ?? []) : []}
  onattach={attachVisual}
/>

<ConfirmDialog
  bind:open={deleteConfirmOpen}
  title="Hapus utas?"
  description="Catatan utas di aplikasi akan dihapus permanen. Postingan yang sudah terbit di Threads tidak ikut terhapus."
  confirmLabel="Hapus"
  busyLabel="Menghapus..."
  busy={deleting}
  onconfirm={handleDelete}
/>

<ConfirmDialog
  bind:open={() => pendingRemoveItemIdx !== null, (v) => { if (!v) pendingRemoveItemIdx = null; }}
  title={pendingRemoveItemIdx !== null ? `Hapus item #${pendingRemoveItemIdx + 1}?` : 'Hapus item?'}
  description="Teks dan media pada item ini akan dihapus dari draf utas."
  confirmLabel="Hapus item"
  onconfirm={confirmRemoveItem}
/>

<ConfirmDialog
  bind:open={cleanupMediaConfirmOpen}
  title={`Hapus ${workspace.unusedMediaCount} gambar tidak terpakai?`}
  description="Semua gambar yang belum terpasang di utas mana pun akan dihapus permanen dari penyimpanan."
  confirmLabel="Hapus semua"
  busyLabel="Membersihkan..."
  busy={cleaningMedia}
  onconfirm={cleanupUnused}
/>

<!-- Rewrite Item Dialog -->
<Dialog.Root
  open={rewriteIndex !== null}
  onOpenChange={(open) => {
    if (!open) rewriteIndex = null;
  }}
>
  <Dialog.Content class="max-w-sm">
    <Dialog.Header>
      <Dialog.Title>Tulis ulang item {rewriteIndex !== null ? rewriteIndex + 1 : ''}</Dialog.Title>
      <Dialog.Description>Berikan instruksi singkat untuk AI.</Dialog.Description>
    </Dialog.Header>
    <form onsubmit={handleRewriteSubmit} class="space-y-3">
      <Input
        placeholder="Misal: Buat lebih singkat dan santai"
        bind:value={rewriteInstruction}
        disabled={rewriting}
      />
      <div class="flex flex-wrap gap-1.5">
        {#each ['Buat lebih singkat', 'Buat lebih santai', 'Perkuat hook'] as preset}
          <button
            type="button"
            onclick={() => (rewriteInstruction = preset)}
            class="text-xs px-2.5 py-1 rounded-md bg-muted hover:bg-accent transition-colors"
          >
            {preset}
          </button>
        {/each}
      </div>
      <Dialog.Footer class="gap-2">
        <Button type="button" variant="outline" onclick={() => (rewriteIndex = null)}>Batal</Button>
        <Button type="submit" disabled={rewriting} class="gap-1.5">
          {#if rewriting}
            <Loader2 class="size-4 animate-spin" aria-hidden="true" />
            Memproses...
          {:else}
            Tulis ulang
          {/if}
        </Button>
      </Dialog.Footer>
    </form>
  </Dialog.Content>
</Dialog.Root>

<!-- Media Picker Dialog -->
<Dialog.Root
  open={pickerIndex !== null}
  onOpenChange={(open) => {
    if (!open) pickerIndex = null;
  }}
>
  <Dialog.Content class="max-w-md">
    <Dialog.Header>
      <Dialog.Title>Pilih gambar</Dialog.Title>
      <Dialog.Description>Pilih dari gambar komposer atau screenshot yang sudah diunggah.</Dialog.Description>
    </Dialog.Header>
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-1.5">
        <Button
          type="button"
          size="sm"
          variant={pickerKind === 'all' && !pickerUnused ? 'default' : 'outline'}
          class="h-8 text-xs"
          onclick={() => {
            pickerKind = 'all';
            pickerUnused = false;
            loadPickerMedia(1, false);
          }}
        >
          Semua
        </Button>
        <Button
          type="button"
          size="sm"
          variant={pickerKind === 'composed' ? 'default' : 'outline'}
          class="h-8 text-xs"
          onclick={() => {
            pickerKind = 'composed';
            pickerUnused = false;
            loadPickerMedia(1, false);
          }}
        >
          Komposer
        </Button>
        <Button
          type="button"
          size="sm"
          variant={pickerKind === 'upload' ? 'default' : 'outline'}
          class="h-8 text-xs"
          onclick={() => {
            pickerKind = 'upload';
            pickerUnused = false;
            loadPickerMedia(1, false);
          }}
        >
          Unggahan
        </Button>
        <Button
          type="button"
          size="sm"
          variant={pickerUnused ? 'default' : 'outline'}
          class="h-8 text-xs"
          onclick={() => {
            pickerUnused = !pickerUnused;
            loadPickerMedia(1, false);
          }}
        >
          Belum dipakai ({workspace.unusedMediaCount})
        </Button>
      </div>
      {#if workspace.unusedMediaCount > 0}
        <Button
          type="button"
          size="sm"
          variant="ghost"
          class="h-8 text-xs text-destructive hover:text-destructive"
          disabled={cleaningMedia}
          onclick={() => (cleanupMediaConfirmOpen = true)}
        >
          {cleaningMedia ? 'Membersihkan...' : 'Hapus semua yg tidak dipakai'}
        </Button>
      {/if}
    </div>

    {#if workspace.mediaLoading && filteredPickerMedia.length === 0}
      <div class="grid grid-cols-3 gap-2 py-2">
        <Skeleton class="aspect-square rounded-lg" />
        <Skeleton class="aspect-square rounded-lg" />
        <Skeleton class="aspect-square rounded-lg" />
      </div>
    {:else if workspace.mediaError && filteredPickerMedia.length === 0}
      <div class="py-6 text-center space-y-2">
        <p class="text-sm text-destructive">{workspace.mediaError}</p>
        <Button type="button" variant="outline" size="sm" onclick={() => loadPickerMedia(1, false)}>
          Coba lagi
        </Button>
      </div>
    {:else if filteredPickerMedia.length === 0}
      <p class="text-sm text-muted-foreground py-6 text-center">Belum ada gambar tersimpan.</p>
    {:else}
      <div class="space-y-2">
        <div class="grid grid-cols-3 gap-2 max-h-72 overflow-y-auto py-1">
          {#each filteredPickerMedia as m (m.id)}
            <button
              type="button"
              onclick={() => attachFromRecent(m)}
              class="relative aspect-square rounded-lg overflow-hidden border border-border hover:border-foreground transition-colors"
            >
              <img src={m.url} alt="" class="size-full object-cover" />
              {#if m.kind === 'composed'}
                <span class="absolute bottom-1 left-1 rounded bg-zinc-900/80 text-white text-[10px] px-1.5 py-0.5">
                  Komposer
                </span>
              {/if}
              {#if m.in_use === false}
                <span class="absolute top-1 right-1 rounded bg-amber-500/90 text-zinc-950 text-[10px] font-medium px-1.5 py-0.5">
                  Belum dipakai
                </span>
              {/if}
            </button>
          {/each}
        </div>
        {#if workspace.mediaMeta.page < workspace.mediaMeta.last_page}
          <div class="flex justify-center pt-1">
            <Button
              type="button"
              variant="outline"
              size="sm"
              class="h-8 text-xs"
              disabled={workspace.mediaLoading}
              onclick={() => loadPickerMedia(workspace.mediaMeta.page + 1, true)}
            >
              {workspace.mediaLoading ? 'Memuat...' : `Muat lebih banyak (${workspace.recentMedia.length}/${workspace.mediaMeta.total})`}
            </Button>
          </div>
        {/if}
      </div>
    {/if}
  </Dialog.Content>
</Dialog.Root>
