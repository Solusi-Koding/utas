import { api, setUnauthenticatedHandler } from './api';
import type { AuthProviders, User } from './types';

class AuthStore {
  user = $state<User | null>(null);
  loading = $state(false);
  initialized = $state(false);
  providers = $state<AuthProviders>({ google: false, password: true });
  providersLoaded = $state(false);

  isAuthenticated = $derived(this.user !== null);

  async init(force = false): Promise<User | null> {
    if (this.initialized && !force) return this.user;
    this.loading = true;
    try {
      const res = await api.get<{ user: User | null }>('/api/auth/me');
      this.user = res.user;
      return this.user;
    } catch {
      this.user = null;
      return null;
    } finally {
      this.initialized = true;
      this.loading = false;
    }
  }

  async loadProviders(force = false): Promise<AuthProviders> {
    if (this.providersLoaded && !force) return this.providers;
    try {
      const res = await api.get<AuthProviders>('/api/auth/providers');
      this.providers = res;
      this.providersLoaded = true;
      return res;
    } catch {
      this.providersLoaded = true;
      return this.providers;
    }
  }

  async login(email: string, password: string, remember: boolean): Promise<User> {
    if (!this.initialized) {
      await this.init();
    }
    const res = await api.post<{ user: User }>('/api/auth/login', { email, password, remember });
    this.user = res.user;
    this.initialized = true;
    return res.user;
  }

  async logout(): Promise<void> {
    try {
      await api.post('/api/auth/logout');
    } finally {
      this.user = null;
    }
  }
}

export const auth = new AuthStore();

setUnauthenticatedHandler(() => {
  if (!auth.user) return;
  auth.user = null;
});
