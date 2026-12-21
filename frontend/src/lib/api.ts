export class ApiError extends Error {
  status: number;
  errors: Record<string, string[]>;
  data: Record<string, unknown>;

  constructor(
    status: number,
    message: string,
    errors: Record<string, string[]> = {},
    data: Record<string, unknown> = {}
  ) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.errors = errors;
    this.data = data;
  }

  fieldError(field: string): string | null {
    return this.errors[field]?.[0] ?? null;
  }
}

function getCookie(name: string): string | null {
  if (typeof document === 'undefined') return null;
  const parts = document.cookie.split('; ');
  for (const part of parts) {
    const idx = part.indexOf('=');
    if (idx === -1) continue;
    if (part.slice(0, idx) === name) {
      return decodeURIComponent(part.slice(idx + 1));
    }
  }
  return null;
}

function needsCsrf(path: string, method: string): boolean {
  if (method === 'GET' || method === 'HEAD') return false;
  return path.startsWith('/api/');
}

interface RequestOptions {
  method?: string;
  body?: unknown;
  formData?: FormData;
  signal?: AbortSignal;
  accept?: string;
  headers?: Record<string, string>;
}

let onUnauthenticated: () => void = () => {};

export function setUnauthenticatedHandler(fn: () => void) {
  onUnauthenticated = fn;
}

async function rawFetch(path: string, opts: RequestOptions): Promise<Response> {
  const method = (opts.method ?? 'GET').toUpperCase();
  const headers: Record<string, string> = {
    Accept: opts.accept ?? 'application/json',
    ...(opts.headers ?? {})
  };

  if (needsCsrf(path, method)) {
    const xsrf = getCookie('XSRF-TOKEN');
    if (xsrf) {
      headers['X-XSRF-TOKEN'] = xsrf;
    }
  }

  let body: BodyInit | undefined;
  if (opts.formData) {
    body = opts.formData;
  } else if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(opts.body);
  }

  return fetch(path, {
    method,
    headers,
    body,
    credentials: 'same-origin',
    signal: opts.signal
  });
}

async function parseError(res: Response, path: string): Promise<never> {
  let payload: unknown = null;
  const ct = res.headers.get('content-type') ?? '';
  if (ct.includes('application/json')) {
    payload = await res.json().catch(() => null);
  }

  if (
    res.status === 401 &&
    path.startsWith('/api/') &&
    path !== '/api/auth/me' &&
    path !== '/api/auth/login'
  ) {
    onUnauthenticated();
  }

  const rawObj = (payload && typeof payload === 'object' ? payload : {}) as Record<string, unknown>;
  const obj = rawObj as {
    message?: string;
    errors?: Record<string, string[]>;
  };
  const fallbackMsg =
    res.status === 401
      ? 'Sesi berakhir. Masuk lagi untuk melanjutkan.'
      : res.status === 403
        ? 'Akses ditolak.'
        : res.status === 404
          ? 'Data tidak ditemukan.'
          : res.status === 422
            ? 'Periksa kembali isian form.'
            : res.status === 503
              ? 'Layanan belum dikonfigurasi.'
              : 'Terjadi gangguan di server.';
  throw new ApiError(res.status, obj.message ?? fallbackMsg, obj.errors ?? {}, rawObj);
}

async function request<T>(path: string, opts: RequestOptions = {}, retried = false): Promise<T> {
  const method = (opts.method ?? 'GET').toUpperCase();
  let res: Response;
  try {
    res = await rawFetch(path, opts);
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw err;
    }
    throw new ApiError(0, 'Tidak bisa terhubung ke server. Periksa koneksi Anda.');
  }

  if (
    !retried &&
    res.status === 403 &&
    res.headers.get('X-CSRF-Error') === 'token-mismatch' &&
    needsCsrf(path, method)
  ) {
    await fetch('/api/auth/me', {
      method: 'GET',
      headers: { Accept: 'application/json' },
      credentials: 'same-origin'
    }).catch(() => {});
    return request<T>(path, opts, true);
  }

  if (res.status === 204) {
    return undefined as T;
  }

  if (!res.ok) {
    return parseError(res, path);
  }

  const ct = res.headers.get('content-type') ?? '';
  if (ct.includes('application/json')) {
    return (await res.json().catch(() => null)) as T;
  }
  return undefined as T;
}

async function requestBlob(path: string, opts: RequestOptions = {}, retried = false): Promise<Blob> {
  const method = (opts.method ?? 'POST').toUpperCase();
  let res: Response;
  try {
    res = await rawFetch(path, { ...opts, accept: 'image/jpeg, application/json' });
  } catch (err) {
    if (err instanceof DOMException && err.name === 'AbortError') {
      throw err;
    }
    throw new ApiError(0, 'Tidak bisa terhubung ke server. Periksa koneksi Anda.');
  }

  if (
    !retried &&
    res.status === 403 &&
    res.headers.get('X-CSRF-Error') === 'token-mismatch' &&
    needsCsrf(path, method)
  ) {
    await fetch('/api/auth/me', {
      method: 'GET',
      headers: { Accept: 'application/json' },
      credentials: 'same-origin'
    }).catch(() => {});
    return requestBlob(path, opts, true);
  }

  if (!res.ok) {
    return parseError(res, path);
  }

  return res.blob();
}

export const api = {
  get<T>(path: string, signal?: AbortSignal) {
    return request<T>(path, { method: 'GET', signal });
  },
  getWithHeaders<T>(path: string, headers: Record<string, string>, signal?: AbortSignal) {
    return request<T>(path, { method: 'GET', headers, signal });
  },
  post<T>(path: string, body?: unknown, signal?: AbortSignal) {
    return request<T>(path, { method: 'POST', body, signal });
  },
  put<T>(path: string, body?: unknown, signal?: AbortSignal) {
    return request<T>(path, { method: 'PUT', body, signal });
  },
  patch<T>(path: string, body?: unknown, signal?: AbortSignal) {
    return request<T>(path, { method: 'PATCH', body, signal });
  },
  del<T = void>(path: string, body?: unknown) {
    return request<T>(path, { method: 'DELETE', body });
  },
  postForm<T>(path: string, formData: FormData, signal?: AbortSignal) {
    return request<T>(path, { method: 'POST', formData, signal });
  },
  postBlob(path: string, body?: unknown, signal?: AbortSignal) {
    return requestBlob(path, { method: 'POST', body, signal });
  }
};
