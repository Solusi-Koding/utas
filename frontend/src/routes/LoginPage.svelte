<script lang="ts">
  import { onMount } from 'svelte';
  import { ArrowLeft, Sun, Moon, Eye, EyeOff, Lock } from '@lucide/svelte';
  import { mode, toggleMode } from 'mode-watcher';
  import { toast } from 'svelte-sonner';
  import { auth } from '$lib/auth.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import { router } from '$lib/router.svelte';
  import { ApiError } from '$lib/api';
  import { reveal } from '$lib/inview';
  import AuthShowcase from '$lib/components/auth/AuthShowcase.svelte';
  import { Button } from '$lib/components/ui/button';
  import { Input } from '$lib/components/ui/input';
  import { Label } from '$lib/components/ui/label';
  import { Skeleton } from '$lib/components/ui/skeleton';

  const googleErrorMessages: Record<string, string> = {
    google_denied: 'Login Google dibatalkan.',
    google_unverified: 'Email Google Anda belum terverifikasi.',
    google_expired: 'Sesi login kedaluwarsa. Silakan coba lagi.',
    google_off: 'Login Google belum diaktifkan.'
  };

  let email = $state('');
  let password = $state('');
  let showPassword = $state(false);
  let remember = $state(true);
  let submitting = $state(false);
  let loadingProviders = $state(!auth.providersLoaded);
  let formError = $state<string | null>(null);
  let fieldErrors = $state<Record<string, string[]>>({});

  onMount(async () => {
    const errCode = router.query.get('error');
    if (errCode) {
      formError = googleErrorMessages[errCode] ?? 'Gagal masuk dengan Google. Silakan coba lagi.';
      router.navigate('/login', { replace: true });
    }

    if (!auth.providersLoaded) {
      loadingProviders = true;
      await auth.loadProviders();
      loadingProviders = false;
    }
  });

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    formError = null;
    fieldErrors = {};
    submitting = true;
    try {
      await auth.login(email.trim(), password, remember);
      await appSettings.load(true);
      toast.success('Berhasil masuk.');
      const redirectTo = router.query.get('redirect');
      router.navigate(redirectTo && redirectTo.startsWith('/') ? redirectTo : '/', { replace: true });
    } catch (err) {
      if (err instanceof ApiError) {
        formError = err.message;
        fieldErrors = err.errors;
      } else {
        formError = 'Gagal masuk. Coba lagi.';
      }
    } finally {
      submitting = false;
    }
  }
</script>

<div class="relative min-h-dvh bg-background text-foreground flex flex-col overflow-x-clip">
  <!-- Subtle ambient glow (open canvas, not trapped in a box) -->
  <div
    class="pointer-events-none absolute -top-32 left-1/4 size-[420px] rounded-full bg-brand/10 dark:bg-brand/8 blur-3xl -z-10"
    aria-hidden="true"
  ></div>

  <!-- Top Bar -->
  <header class="mx-auto w-full max-w-6xl px-4 sm:px-6 h-15 flex items-center justify-between">
    <a
      href="/"
      onclick={(e) => {
        e.preventDefault();
        router.navigate('/');
      }}
      class="flex items-center gap-2.5 font-semibold tracking-tight text-base"
    >
      <span
        class="inline-flex size-7 items-center justify-center rounded-md bg-zinc-900 dark:bg-zinc-950 border border-border/60"
        aria-hidden="true"
      >
        <span class="size-2.5 rounded-full bg-brand"></span>
      </span>
      <span>Utas</span>
    </a>

    <div class="flex items-center gap-2">
      <a
        href="/"
        onclick={(e) => {
          e.preventDefault();
          router.navigate('/');
        }}
        class="inline-flex items-center gap-1.5 h-10 px-3 rounded-md text-xs sm:text-sm font-medium text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
      >
        <ArrowLeft class="size-4" aria-hidden="true" />
        <span>Beranda</span>
      </a>
      <button
        type="button"
        onclick={toggleMode}
        class="inline-flex size-10 items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
        aria-label={mode.current === 'dark' ? 'Beralih ke mode terang' : 'Beralih ke mode gelap'}
      >
        {#if mode.current === 'dark'}
          <Sun class="size-4" aria-hidden="true" />
        {:else}
          <Moon class="size-4" aria-hidden="true" />
        {/if}
      </button>
    </div>
  </header>

  <!-- Open Split Layout (No Boxy Cards) -->
  <main class="flex-1 flex items-center">
    <div class="mx-auto w-full max-w-6xl px-4 sm:px-6 py-8 sm:py-12 grid grid-cols-1 items-center gap-12 lg:grid-cols-12 lg:gap-16">
      <!-- Left: Open Editorial Showcase (desktop) -->
      <div class="hidden min-w-0 lg:flex lg:col-span-6 flex-col gap-8 lg:pr-10 lg:border-r lg:border-border/60" use:reveal>
        <div class="space-y-3">
          <h2 class="text-3xl font-semibold tracking-tight leading-tight">
            Ruang kerja pribadi untuk menulis dan menjadwalkan utas.
          </h2>
          <p class="text-sm sm:text-base text-muted-foreground leading-relaxed max-w-md">
            Token Threads dan kunci OpenAI Anda tersimpan terenkripsi dan terpisah untuk setiap akun.
          </p>
        </div>

        <AuthShowcase />

        <div class="flex items-center gap-2 text-xs text-muted-foreground">
          <Lock class="size-3.5 text-brand shrink-0" aria-hidden="true" />
          <span>Token Threads diperpanjang otomatis saat masa berlaku tersisa kurang dari 10 hari.</span>
        </div>
      </div>

      <!-- Right: Open Unboxed Sign-in Form -->
      <div class="min-w-0 lg:col-span-6 flex items-center justify-center">
        <div class="w-full max-w-sm space-y-6" use:reveal={{ delay: 80 }}>
          <div class="space-y-1.5">
            <h1 class="text-2xl sm:text-3xl font-semibold tracking-tight">Masuk ke Utas</h1>
            <p class="text-sm text-muted-foreground">
              Kelola draf, komposer 1:1, jadwal rantai, dan analitik Threads Anda.
            </p>
          </div>

          <div class="space-y-5">
            {#if formError}
              <div
                role="alert"
                class="rounded-md border border-destructive/40 bg-destructive/10 px-3.5 py-2.5 text-sm text-destructive"
              >
                {formError}
              </div>
            {/if}

            {#if loadingProviders}
              <div class="space-y-3" aria-label="Memuat metode masuk">
                <Skeleton class="h-11 w-full rounded-md" />
                <Skeleton class="h-4 w-3/4 mx-auto" />
              </div>
            {:else}
              {#if auth.providers.google}
                <div class="space-y-2.5">
                  <a
                    href="/auth/google/redirect"
                    class="inline-flex items-center justify-center gap-2.5 w-full h-11 rounded-md bg-primary text-primary-foreground font-medium text-sm hover:opacity-90 transition-opacity px-4"
                  >
                    <svg class="size-4 shrink-0" viewBox="0 0 24 24" aria-hidden="true">
                      <path
                        fill="currentColor"
                        d="M21.35 11.1h-9.17v2.73h6.51c-.33 3.81-3.5 5.44-6.5 5.44C8.36 19.27 5 16.25 5 12c0-4.1 3.2-7.27 7.2-7.27c3.09 0 4.9 1.97 4.9 1.97L19 4.72S16.56 2 12.1 2C6.42 2 2.03 6.8 2.03 12c0 5.05 4.13 10 10.22 10c5.35 0 9.25-3.67 9.25-9.09c0-1.15-.15-1.81-.15-1.81Z"
                      />
                    </svg>
                    <span>Masuk dengan Google</span>
                  </a>
                  <p class="text-xs text-muted-foreground">
                    Masuk pertama kali otomatis membuat workspace pribadi untuk Anda.
                  </p>
                </div>
              {/if}

              {#if auth.providers.google && auth.providers.password}
                <div class="relative flex items-center py-1">
                  <div class="flex-grow border-t border-border"></div>
                  <span class="mx-3 shrink text-xs text-muted-foreground">atau dengan email</span>
                  <div class="flex-grow border-t border-border"></div>
                </div>
              {/if}

              {#if auth.providers.password}
                <form onsubmit={handleSubmit} class="space-y-4">
                  <div class="space-y-1.5">
                    <Label for="login-email">Email</Label>
                    <Input
                      id="login-email"
                      type="email"
                      autocomplete="email"
                      placeholder="email@example.com"
                      bind:value={email}
                      required
                      disabled={submitting}
                      class="h-11 bg-card/60"
                    />
                    {#if fieldErrors.email?.[0]}
                      <p class="text-xs text-destructive">{fieldErrors.email[0]}</p>
                    {/if}
                  </div>

                  <div class="space-y-1.5">
                    <Label for="login-password">Password</Label>
                    <div class="relative">
                      <Input
                        id="login-password"
                        type={showPassword ? 'text' : 'password'}
                        autocomplete="current-password"
                        placeholder="Masukkan password"
                        bind:value={password}
                        required
                        disabled={submitting}
                        class="h-11 pr-11 bg-card/60"
                      />
                      <button
                        type="button"
                        onclick={() => (showPassword = !showPassword)}
                        class="absolute right-0 top-0 h-11 w-11 inline-flex items-center justify-center text-muted-foreground hover:text-foreground transition-colors"
                        aria-label={showPassword ? 'Sembunyikan password' : 'Tampilkan password'}
                      >
                        {#if showPassword}
                          <EyeOff class="size-4" aria-hidden="true" />
                        {:else}
                          <Eye class="size-4" aria-hidden="true" />
                        {/if}
                      </button>
                    </div>
                    {#if fieldErrors.password?.[0]}
                      <p class="text-xs text-destructive">{fieldErrors.password[0]}</p>
                    {/if}
                  </div>

                  <label class="flex items-center gap-2.5 text-sm select-none cursor-pointer min-h-[44px]">
                    <input
                      type="checkbox"
                      bind:checked={remember}
                      disabled={submitting}
                      class="size-4 rounded border-input accent-primary"
                    />
                    <span>Ingat sesi saya</span>
                  </label>

                  <Button type="submit" class="w-full h-11" disabled={submitting}>
                    {submitting ? 'Memproses...' : 'Masuk'}
                  </Button>
                </form>
              {/if}
            {/if}
          </div>
        </div>
      </div>
    </div>
  </main>
</div>
