import { api, ApiError } from './api';
import type { Media, MediaListResponse, PaginationMeta } from './types';

export type DraftItemState = {
  localId: string;
  text: string;
  media: Media[];
  imageHint?: string;
};

export type EditorDraftSnapshot = {
  key: string; // 'new' or String(postId)
  title: string;
  topicTag: string;
  items: DraftItemState[];
};

class WorkspaceStore {
  /** Cached media list from GET /api/media (plus optimistic additions). */
  recentMedia = $state<Media[]>([]);
  mediaMeta = $state<PaginationMeta>({ page: 1, per_page: 24, total: 0, last_page: 1 });
  unusedMediaCount = $state(0);
  mediaLoading = $state(false);
  mediaError = $state<string | null>(null);

  /** Preserved unsaved editor state when hopping to /composer and back. */
  editorDraft = $state<EditorDraftSnapshot | null>(null);

  /** Target editor route & item index when /composer is opened from an item in the editor. */
  composerReturnTarget = $state<{ route: string; itemIndex: number } | null>(null);

  /** Optional prefill date (YYYY-MM-DD or YYYY-MM-DD HH:MM) when clicking "+" on a day in /schedule. */
  prefillScheduleDate = $state<string | null>(null);

  async fetchMedia(
    kind?: 'upload' | 'composed',
    opts?: { page?: number; unused?: boolean; append?: boolean }
  ): Promise<Media[]> {
    this.mediaLoading = true;
    this.mediaError = null;
    try {
      const params = new URLSearchParams();
      if (kind) params.set('kind', kind);
      if (opts?.unused) params.set('unused', 'true');
      params.set('page', String(opts?.page ?? 1));
      params.set('per_page', '24');
      const res = await api.get<MediaListResponse>(`/api/media?${params.toString()}`);
      this.mediaMeta = res.meta;
      this.unusedMediaCount = res.unused_count ?? 0;
      if (opts?.append) {
        const seen = new Set(this.recentMedia.map((m) => m.id));
        this.recentMedia = [...this.recentMedia, ...res.data.filter((m) => !seen.has(m.id))];
      } else if (!kind && !opts?.unused) {
        this.recentMedia = res.data;
      } else {
        this.recentMedia = res.data;
      }
      return res.data;
    } catch (err) {
      this.mediaError = err instanceof ApiError ? err.message : 'Gagal memuat daftar media.';
      return [];
    } finally {
      this.mediaLoading = false;
    }
  }

  async cleanupUnusedMedia(): Promise<number> {
    const res = await api.post<{ deleted: number }>('/api/media/cleanup', {});
    await this.fetchMedia();
    return res.deleted;
  }

  rememberMedia(media: Media) {
    const filtered = this.recentMedia.filter((m) => m.id !== media.id);
    this.recentMedia = [media, ...filtered].slice(0, 60);
  }

  forgetMedia(id: number) {
    this.recentMedia = this.recentMedia.filter((m) => m.id !== id);
  }

  attachComposedToEditor(media: Media) {
    this.rememberMedia(media);
    if (!this.composerReturnTarget || !this.editorDraft) return false;
    const idx = this.composerReturnTarget.itemIndex;
    const targetItem = this.editorDraft.items[idx];
    if (!targetItem) return false;
    if (!targetItem.media.some((m) => m.id === media.id)) {
      targetItem.media = [...targetItem.media, media];
    }
    return true;
  }

  clearComposerReturn() {
    this.composerReturnTarget = null;
  }
}

export const workspace = new WorkspaceStore();
