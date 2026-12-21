export type RouteMatch =
  | { name: 'login'; params: Record<string, never> }
  | { name: 'home'; params: Record<string, never> }
  | { name: 'posts'; params: Record<string, never> }
  | { name: 'post-new'; params: Record<string, never> }
  | { name: 'post-edit'; params: { id: number } }
  | { name: 'composer'; params: Record<string, never> }
  | { name: 'media'; params: Record<string, never> }
  | { name: 'schedule'; params: Record<string, never> }
  | { name: 'analytics'; params: Record<string, never> }
  | { name: 'settings'; params: Record<string, never> }
  | { name: 'ideas'; params: Record<string, never> }
  | { name: 'replies'; params: Record<string, never> }
  | { name: 'campaigns'; params: Record<string, never> }
  | { name: 'campaign-detail'; params: { id: number } }
  | { name: 'share-campaign'; params: { token: string } }
  | { name: 'not-found'; params: Record<string, never> };

function normalizePath(pathname: string): string {
  if (!pathname || pathname === '/') return '/';
  return pathname.endsWith('/') ? pathname.slice(0, -1) : pathname;
}

export function matchRoute(pathname: string): RouteMatch {
  const path = normalizePath(pathname);

  if (path === '/login') return { name: 'login', params: {} };
  if (path === '/') return { name: 'home', params: {} };
  if (path === '/posts') return { name: 'posts', params: {} };
  if (path === '/posts/new') return { name: 'post-new', params: {} };
  if (path === '/composer') return { name: 'composer', params: {} };
  if (path === '/media') return { name: 'media', params: {} };
  if (path === '/schedule') return { name: 'schedule', params: {} };
  if (path === '/analytics') return { name: 'analytics', params: {} };
  if (path === '/settings') return { name: 'settings', params: {} };
  if (path === '/ideas') return { name: 'ideas', params: {} };
  if (path === '/replies') return { name: 'replies', params: {} };
  if (path === '/campaigns') return { name: 'campaigns', params: {} };

  const campaignMatch = /^\/campaigns\/(\d+)$/.exec(path);
  if (campaignMatch) {
    return { name: 'campaign-detail', params: { id: Number(campaignMatch[1]) } };
  }

  const shareMatch = /^\/share\/([a-zA-Z0-9_-]+)$/.exec(path);
  if (shareMatch) {
    return { name: 'share-campaign', params: { token: shareMatch[1] } };
  }

  const postMatch = /^\/posts\/(\d+)$/.exec(path);
  if (postMatch) {
    return { name: 'post-edit', params: { id: Number(postMatch[1]) } };
  }

  return { name: 'not-found', params: {} };
}

class RouterStore {
  pathname = $state(typeof window !== 'undefined' ? window.location.pathname : '/');
  search = $state(typeof window !== 'undefined' ? window.location.search : '');
  navigations = $state(0);

  route = $derived.by(() => matchRoute(this.pathname));
  query = $derived.by(() => new URLSearchParams(this.search));

  constructor() {
    if (typeof window !== 'undefined') {
      window.addEventListener('popstate', this.sync);
    }
  }

  private sync = () => {
    this.pathname = window.location.pathname;
    this.search = window.location.search;
  };

  navigate(to: string, opts?: { replace?: boolean }) {
    if (typeof window === 'undefined') return;
    const url = new URL(to, window.location.origin);
    const full = url.pathname + url.search + url.hash;
    if (opts?.replace) {
      window.history.replaceState({}, '', full);
    } else {
      window.history.pushState({}, '', full);
    }
    this.sync();
    this.navigations++;
  }
}

export const router = new RouterStore();
