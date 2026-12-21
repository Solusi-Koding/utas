import { api } from '$lib/api';

// Open reply count for the nav badge, refreshed in the background while the app is open.
class InboxStore {
  open = $state(0);
  scheduled = $state(0);
  private timer: ReturnType<typeof setInterval> | null = null;

  async load() {
    try {
      const [repliesRes, postsRes] = await Promise.all([
        api.get<{ open: number }>('/api/replies?status=open'),
        api.get<{ counts?: { scheduled?: number } }>('/api/posts?status=scheduled&per_page=10')
      ]);
      this.open = repliesRes?.open ?? 0;
      this.scheduled = postsRes?.counts?.scheduled ?? 0;
    } catch {
      /* the badge is optional */
    }
  }

  start() {
    if (this.timer) return;
    void this.load();
    this.timer = setInterval(() => void this.load(), 120_000);
  }

  stop() {
    if (this.timer) clearInterval(this.timer);
    this.timer = null;
    this.open = 0;
    this.scheduled = 0;
  }
}

export const inbox = new InboxStore();
