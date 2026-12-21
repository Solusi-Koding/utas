import { domToBlob } from 'modern-screenshot';
import { api } from '$lib/api';
import { workspace } from '$lib/workspace.svelte';
import type { Media, VisualMode, VisualSize } from '$lib/types';

export const sizeOptions: { value: VisualSize; label: string }[] = [
  { value: 'square', label: 'Persegi 1:1' },
  { value: 'portrait', label: 'Potret 4:5' },
  { value: 'landscape', label: 'Lanskap' }
];

export const modeOptions: { value: VisualMode; label: string; hint: string }[] = [
  { value: 'generate', label: 'Generate AI', hint: 'Foto dibuat penuh oleh AI dari isi item.' },
  { value: 'edit', label: 'Olah foto saya', hint: 'AI merapikan foto/screenshot Anda: crop, zoom, sorot. Angkanya tidak diubah.' },
  { value: 'html', label: 'Desain HTML', hint: 'AI menyusun layout kartu, browser mengubahnya jadi gambar. Bisa diedit.' }
];

export type VisualRequest = {
  text: string;
  hint?: string;
  instruction?: string;
  size: VisualSize;
  sources: Media[];
};

export type Design = { html: string; width: number; height: number };

export async function requestPicture(mode: 'generate' | 'edit', req: VisualRequest): Promise<Media> {
  const res = await api.post<{ media: Media }>('/api/ai/picture', {
    mode,
    text: req.text,
    hint: req.hint ?? '',
    instruction: req.instruction ?? '',
    size: req.size,
    media_ids: mode === 'edit' ? req.sources.map((m) => m.id) : []
  });
  workspace.rememberMedia(res.media);
  return res.media;
}

export function requestDesign(req: VisualRequest, previous = ''): Promise<Design> {
  return api.post<Design>('/api/ai/design', {
    text: req.text,
    hint: req.hint ?? '',
    instruction: req.instruction ?? '',
    previous,
    size: req.size,
    media_ids: req.sources.map((m) => m.id)
  });
}

export function designDocument(html: string): string {
  return `<!DOCTYPE html><html><head><meta charset="utf-8"><style>html,body{margin:0;padding:0;background:transparent;overflow:hidden}</style></head><body>${html}</body></html>`;
}

// Renders in a hidden same-origin frame without scripts, so the AI's markup cannot touch the app.
export async function renderDesign(d: Design): Promise<Blob> {
  const frame = document.createElement('iframe');
  frame.setAttribute('sandbox', 'allow-same-origin');
  frame.style.cssText = `position:fixed;left:-10000px;top:0;width:${d.width}px;height:${d.height}px;border:0;`;
  frame.srcdoc = designDocument(d.html);
  document.body.appendChild(frame);
  try {
    await new Promise<void>((resolve) => frame.addEventListener('load', () => resolve(), { once: true }));
    const doc = frame.contentDocument;
    const root = doc?.body.firstElementChild as HTMLElement | null;
    if (!doc || !root) throw new Error('Desain kosong.');
    await Promise.all(
      Array.from(doc.images).map((img) =>
        img.complete
          ? Promise.resolve()
          : new Promise((r) => {
              img.addEventListener('load', r, { once: true });
              img.addEventListener('error', r, { once: true });
            })
      )
    );
    await doc.fonts?.ready;
    const blob = await domToBlob(root, { width: d.width, height: d.height, scale: 1, type: 'image/png' });
    if (!blob) throw new Error('Gagal mengubah desain jadi gambar.');
    return blob;
  } finally {
    frame.remove();
  }
}

export async function uploadDesign(d: Design): Promise<Media> {
  const blob = await renderDesign(d);
  const fd = new FormData();
  fd.append('file', new File([blob], 'desain.png', { type: 'image/png' }));
  const res = await api.postForm<{ media: Media }>('/api/media', fd);
  workspace.rememberMedia(res.media);
  return res.media;
}
