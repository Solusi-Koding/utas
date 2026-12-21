import { api } from './api';
import type { SettingsResponse } from './types';

class SettingsStore {
  data = $state<SettingsResponse | null>(null);
  loaded = $state(false);

  timezone = $derived(this.data?.timezone || 'Asia/Jakarta');
  defaultTopicTag = $derived(this.data?.default_topic_tag || '');
  enhancerAvailable = $derived(this.data?.enhancer?.available ?? false);
  openaiConfigured = $derived(this.data?.openai?.has_key ?? false);

  async load(force = false): Promise<SettingsResponse | null> {
    if (this.loaded && !force) return this.data;
    try {
      const res = await api.get<SettingsResponse>('/api/settings');
      this.data = res;
      this.loaded = true;
      return res;
    } catch {
      return this.data;
    }
  }

  set(next: SettingsResponse) {
    this.data = next;
    this.loaded = true;
  }

  reset() {
    this.data = null;
    this.loaded = false;
  }
}

export const appSettings = new SettingsStore();
