import type { PostStatus } from './types';

export function formatNumber(n: number | null | undefined): string {
  if (n === null || n === undefined || Number.isNaN(n)) return '0';
  return new Intl.NumberFormat('id-ID').format(n);
}

export function formatDateTime(iso: string | null | undefined, tz = 'Asia/Jakarta'): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '-';
  return new Intl.DateTimeFormat('id-ID', {
    timeZone: tz,
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  }).format(d);
}

export function formatDateShort(iso: string | null | undefined, tz = 'Asia/Jakarta'): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '-';
  return new Intl.DateTimeFormat('id-ID', {
    timeZone: tz,
    day: 'numeric',
    month: 'short',
    year: 'numeric'
  }).format(d);
}

export function formatTimeOnly(iso: string | null | undefined, tz = 'Asia/Jakarta'): string {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '-';
  return new Intl.DateTimeFormat('id-ID', {
    timeZone: tz,
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  }).format(d);
}

export function getDateKeyInTz(iso: string, tz = 'Asia/Jakarta'): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '';
  const parts = new Intl.DateTimeFormat('en-CA', {
    timeZone: tz,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit'
  }).formatToParts(d);
  const y = parts.find((p) => p.type === 'year')?.value ?? '1970';
  const m = parts.find((p) => p.type === 'month')?.value ?? '01';
  const day = parts.find((p) => p.type === 'day')?.value ?? '01';
  return `${y}-${m}-${day}`;
}

export function getTimeInputInTz(iso: string, tz = 'Asia/Jakarta'): string {
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return '19:00';
  const parts = new Intl.DateTimeFormat('en-GB', {
    timeZone: tz,
    hour: '2-digit',
    minute: '2-digit',
    hour12: false
  }).formatToParts(d);
  const h = parts.find((p) => p.type === 'hour')?.value ?? '19';
  const min = parts.find((p) => p.type === 'minute')?.value ?? '00';
  return `${h === '24' ? '00' : h}:${min}`;
}

/**
 * Convert a local date (YYYY-MM-DD) and time (HH:mm) in the given IANA timezone
 * into a UTC ISO-8601 string (e.g. 2026-12-18T12:00:00Z).
 */
export function localDateTimeToUtcIso(dateStr: string, timeStr: string, tz = 'Asia/Jakarta'): string {
  const [y, m, d] = dateStr.split('-').map(Number);
  const [hh, mm] = timeStr.split(':').map(Number);
  const utcGuess = Date.UTC(y, m - 1, d, hh, mm, 0);

  const fmt = new Intl.DateTimeFormat('en-US', {
    timeZone: tz,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false
  });

  const parts = fmt.formatToParts(new Date(utcGuess));
  const get = (t: string) => Number(parts.find((p) => p.type === t)?.value ?? 0);
  const tzHour = get('hour') === 24 ? 0 : get('hour');
  const tzAsUtc = Date.UTC(get('year'), get('month') - 1, get('day'), tzHour, get('minute'), get('second'));
  const offsetMs = tzAsUtc - utcGuess;

  return new Date(utcGuess - offsetMs).toISOString();
}

export function daysUntil(iso: string | null | undefined): number | null {
  if (!iso) return null;
  const target = new Date(iso).getTime();
  if (Number.isNaN(target)) return null;
  return Math.ceil((target - Date.now()) / (1000 * 60 * 60 * 24));
}

export function statusLabel(status: PostStatus): string {
  switch (status) {
    case 'draft':
      return 'Draf';
    case 'scheduled':
      return 'Terjadwal';
    case 'publishing':
      return 'Menerbitkan';
    case 'published':
      return 'Terbit';
    case 'failed':
      return 'Gagal';
  }
}

export function statusBadgeClass(status: PostStatus): string {
  switch (status) {
    case 'draft':
      return 'bg-secondary text-secondary-foreground border-transparent';
    case 'scheduled':
      return 'bg-brand/20 text-foreground border-brand/50 dark:bg-brand/20 dark:text-brand';
    case 'publishing':
      return 'bg-amber-500/15 text-amber-700 border-amber-500/30 dark:text-amber-300';
    case 'published':
      return 'bg-emerald-500/15 text-emerald-700 border-emerald-500/30 dark:text-emerald-300';
    case 'failed':
      return 'bg-destructive/15 text-destructive border-destructive/30';
  }
}

export function timeAgo(iso: string | null | undefined): string {
  if (!iso) return '';
  const t = new Date(iso).getTime();
  if (Number.isNaN(t)) return '';
  const s = Math.max(0, Math.round((Date.now() - t) / 1000));
  if (s < 60) return 'baru saja';
  const m = Math.round(s / 60);
  if (m < 60) return `${m} mnt lalu`;
  const h = Math.round(m / 60);
  if (h < 24) return `${h} jam lalu`;
  const d = Math.round(h / 24);
  return d < 30 ? `${d} hari lalu` : formatDateShort(iso);
}

export function countdown(iso: string | null | undefined, now = Date.now()): string {
  if (!iso) return '';
  const ms = new Date(iso).getTime() - now;
  if (Number.isNaN(ms)) return '';
  if (ms <= 0) return 'sebentar lagi';
  const m = Math.floor(ms / 60000);
  const d = Math.floor(m / 1440);
  const h = Math.floor((m % 1440) / 60);
  if (d > 0) return `${d} hari ${h} jam lagi`;
  if (h > 0) return `${h} jam ${m % 60} mnt lagi`;
  return `${m} mnt lagi`;
}

export function initials(name: string | null | undefined): string {
  const parts = (name || '?').trim().split(/\s+/).filter(Boolean);
  if (parts.length >= 2) return (parts[0][0] + parts[1][0]).toUpperCase();
  return (parts[0] || '?').slice(0, 2).toUpperCase();
}
