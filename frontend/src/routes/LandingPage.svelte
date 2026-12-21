<script lang="ts">
  import { Sun, Moon, ArrowRight, Menu, X } from '@lucide/svelte';
  import { mode, toggleMode } from 'mode-watcher';
  import { auth } from '$lib/auth.svelte';
  import { router } from '$lib/router.svelte';
  import { reveal } from '$lib/inview';
  import HeroThreadMockup from '$lib/components/landing/HeroThreadMockup.svelte';
  import ComposerDemo from '$lib/components/landing/ComposerDemo.svelte';
  import ScheduleDemo from '$lib/components/landing/ScheduleDemo.svelte';
  import AnalyticsDemo from '$lib/components/landing/AnalyticsDemo.svelte';

  const ctaHref = $derived(auth.providers.google ? '/auth/google/redirect' : '/login');
  const ctaLabel = $derived(auth.providers.google ? 'Masuk dengan Google' : 'Masuk ke Utas');

  let mobileMenuOpen = $state(false);

  const navLinks = [
    { href: '#alur', label: 'Alur Kerja' },
    { href: '#komposer', label: 'Komposer' },
    { href: '#jadwal', label: 'Jadwal' },
    { href: '#analitik', label: 'Analitik' }
  ];

  const workflowSteps = [
    {
      num: '01',
      title: 'Draf AI kasual',
      desc: 'Susun utas berbahasa Indonesia yang natural memakai OpenAI dengan aturan gaya agar tidak terdengar seperti robot.'
    },
    {
      num: '02',
      title: 'Kartu 1:1 tajam',
      desc: 'Tandai bagian penting di screenshot HP, perjelas area zoom dengan Real-ESRGAN, lalu pasang ke item utas.'
    },
    {
      num: '03',
      title: 'Terbit berantai',
      desc: 'Penjadwal memeriksa antrean setiap menit dan menerbitkan balasan beruntun. Jika gagal di tengah, lanjut dari item itu.'
    },
    {
      num: '04',
      title: 'Pantau & lapor agency',
      desc: 'Metrik tayangan, interaksi, dan pengikut disinkronkan otomatis secara cerdas; kelompokkan utas endorse ke Campaign dan bagikan laporan PDF/link ke agency.'
    }
  ];

  function handleCtaClick(e: MouseEvent) {
    if (!auth.providers.google) {
      e.preventDefault();
      router.navigate('/login');
    }
  }

  function closeMobileMenu() {
    mobileMenuOpen = false;
  }
</script>

<div class="min-h-dvh bg-background text-foreground flex flex-col">
  <!-- Header -->
  <header class="sticky top-0 z-30 border-b border-border bg-background/95 backdrop-blur-sm">
    <div class="mx-auto max-w-6xl px-4 sm:px-6 h-15 flex items-center justify-between gap-4">
      <a href="/" class="flex items-center gap-2.5 font-semibold tracking-tight text-base shrink-0">
        <span
          class="inline-flex size-7 items-center justify-center rounded-md bg-zinc-900 dark:bg-zinc-950 border border-border/60"
          aria-hidden="true"
        >
          <span class="size-2.5 rounded-full bg-brand"></span>
        </span>
        <span>Utas</span>
      </a>

      <!-- Desktop Anchor Nav -->
      <nav aria-label="Navigasi halaman" class="hidden md:flex items-center gap-1">
        {#each navLinks as link}
          <a
            href={link.href}
            class="px-3 py-2 rounded-md text-sm font-medium text-muted-foreground hover:text-foreground hover:bg-muted/60 transition-colors"
          >
            {link.label}
          </a>
        {/each}
      </nav>

      <div class="flex items-center gap-2">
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

        <a
          href={ctaHref}
          onclick={handleCtaClick}
          class="hidden sm:inline-flex items-center gap-2 h-10 px-4 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity"
        >
          {#if auth.providers.google}
            <svg class="size-3.5 shrink-0" viewBox="0 0 24 24" aria-hidden="true">
              <path
                fill="currentColor"
                d="M21.35 11.1h-9.17v2.73h6.51c-.33 3.81-3.5 5.44-6.5 5.44C8.36 19.27 5 16.25 5 12c0-4.1 3.2-7.27 7.2-7.27c3.09 0 4.9 1.97 4.9 1.97L19 4.72S16.56 2 12.1 2C6.42 2 2.03 6.8 2.03 12c0 5.05 4.13 10 10.22 10c5.35 0 9.25-3.67 9.25-9.09c0-1.15-.15-1.81-.15-1.81Z"
              />
            </svg>
          {/if}
          <span>{ctaLabel}</span>
        </a>

        <button
          type="button"
          onclick={() => (mobileMenuOpen = !mobileMenuOpen)}
          class="md:hidden inline-flex size-10 items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-muted transition-colors"
          aria-label={mobileMenuOpen ? 'Tutup menu' : 'Buka menu'}
          aria-expanded={mobileMenuOpen}
        >
          {#if mobileMenuOpen}
            <X class="size-5" aria-hidden="true" />
          {:else}
            <Menu class="size-5" aria-hidden="true" />
          {/if}
        </button>
      </div>
    </div>

    <!-- Mobile Nav Drawer -->
    {#if mobileMenuOpen}
      <div class="md:hidden border-t border-border bg-background px-4 py-3 space-y-2">
        <nav aria-label="Navigasi seluler" class="grid gap-1">
          {#each navLinks as link}
            <a
              href={link.href}
              onclick={closeMobileMenu}
              class="flex items-center h-11 px-3 rounded-md text-sm font-medium text-foreground hover:bg-muted transition-colors"
            >
              {link.label}
            </a>
          {/each}
        </nav>
        <a
          href={ctaHref}
          onclick={handleCtaClick}
          class="flex items-center justify-center gap-2 w-full h-11 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity"
        >
          <span>{ctaLabel}</span>
          <ArrowRight class="size-4" aria-hidden="true" />
        </a>
      </div>
    {/if}
  </header>

  <main class="flex-1 overflow-x-clip">
    <!-- 1. Hero (Asymmetric Split) -->
    <section class="relative mx-auto max-w-6xl px-4 sm:px-6 pt-10 pb-16 sm:pt-16 sm:pb-24">
      <div
        class="pointer-events-none absolute -top-24 right-0 size-80 sm:size-[440px] rounded-full bg-brand/12 dark:bg-brand/10 blur-3xl -z-10"
        aria-hidden="true"
      ></div>

      <div class="grid grid-cols-1 items-center gap-12 lg:grid-cols-12 lg:gap-10">
        <div class="min-w-0 lg:col-span-6 space-y-6 text-center lg:text-left">
          <h1 class="text-3xl sm:text-5xl font-semibold tracking-tight leading-[1.08] text-balance">
            Tulis, desain, dan jadwalkan utas Threads dalam satu ruang kerja.
          </h1>
          <p class="text-base sm:text-lg text-muted-foreground max-w-xl mx-auto lg:mx-0 leading-relaxed">
            Susun draf dengan OpenAI berbahasa Indonesia yang natural, ubah screenshot HP menjadi kartu 1:1 yang tajam, lalu terbitkan otomatis sebagai rantai balasan.
          </p>

          <div class="flex flex-wrap items-center justify-center lg:justify-start gap-3 pt-1">
            <a
              href={ctaHref}
              onclick={handleCtaClick}
              class="inline-flex items-center justify-center gap-2.5 h-12 px-6 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity"
            >
              {#if auth.providers.google}
                <svg class="size-4 shrink-0" viewBox="0 0 24 24" aria-hidden="true">
                  <path
                    fill="currentColor"
                    d="M21.35 11.1h-9.17v2.73h6.51c-.33 3.81-3.5 5.44-6.5 5.44C8.36 19.27 5 16.25 5 12c0-4.1 3.2-7.27 7.2-7.27c3.09 0 4.9 1.97 4.9 1.97L19 4.72S16.56 2 12.1 2C6.42 2 2.03 6.8 2.03 12c0 5.05 4.13 10 10.22 10c5.35 0 9.25-3.67 9.25-9.09c0-1.15-.15-1.81-.15-1.81Z"
                  />
                </svg>
              {/if}
              <span>{ctaLabel}</span>
              <ArrowRight class="size-4" aria-hidden="true" />
            </a>

            <a
              href="#alur"
              class="inline-flex items-center justify-center h-12 px-5 rounded-md border border-border bg-background text-sm font-medium text-foreground hover:bg-muted transition-colors"
            >
              Lihat alur kerja
            </a>
          </div>

          <div class="pt-2 flex flex-wrap items-center justify-center lg:justify-start gap-x-6 gap-y-2 text-xs text-muted-foreground">
            <span>Workspace terpisah per akun</span>
            <span>Token Threads & OpenAI terenkripsi</span>
            <span>Tanpa biaya langganan</span>
          </div>
        </div>

        <div class="min-w-0 lg:col-span-6">
          <HeroThreadMockup />
        </div>
      </div>
    </section>

    <!-- 2. Editorial Workflow Index (#alur) -->
    <section id="alur" class="border-t border-border bg-muted/25 py-16 sm:py-20 scroll-mt-16">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 space-y-10">
        <div class="max-w-2xl space-y-2.5">
          <h2 class="text-2xl sm:text-3xl font-semibold tracking-tight">
            Dari ide mentah sampai jadwal terbit berantai
          </h2>
          <p class="text-sm sm:text-base text-muted-foreground">
            Setiap bagian di Utas dirancang untuk alur kerja penulis Threads yang rutin memublikasikan catatan, tangkapan layar, dan utas berseri.
          </p>
        </div>

        <div class="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          {#each workflowSteps as step, i}
            <div use:reveal={{ delay: i * 80 }} class="border-t-2 border-border pt-4 space-y-2">
              <span class="font-mono text-xs font-semibold text-foreground/70">{step.num}</span>
              <h3 class="text-base font-semibold tracking-tight">{step.title}</h3>
              <p class="text-sm text-muted-foreground leading-relaxed">{step.desc}</p>
            </div>
          {/each}
        </div>
      </div>
    </section>

    <!-- 3. Dark Stage: Komposer 1:1 (#komposer) -->
    <section id="komposer" class="border-t border-zinc-800 bg-zinc-950 text-zinc-100 py-16 sm:py-24 scroll-mt-16">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 grid grid-cols-1 items-center gap-10 lg:grid-cols-12 lg:gap-12">
        <div class="min-w-0 order-2 lg:order-1 lg:col-span-6">
          <ComposerDemo />
        </div>

        <div class="min-w-0 order-1 lg:order-2 lg:col-span-6 space-y-5 text-center lg:text-left" use:reveal={{ delay: 60 }}>
          <h2 class="text-2xl sm:text-4xl font-semibold tracking-tight leading-tight text-white">
            Ubah screenshot HP jadi kartu 1:1 yang terbaca jelas
          </h2>
          <p class="text-sm sm:text-base text-zinc-300 max-w-lg mx-auto lg:mx-0 leading-relaxed">
            Alih-alih memotong gambar secara manual di aplikasi lain, cukup tandai bagian penting di tangkapan layar Anda. Utas membuat kotak sorotan, memperbesar area zoom dengan Real-ESRGAN, dan menaruh judul besar agar langsung terbaca di linimasa Threads.
          </p>
          <ul class="space-y-2 text-sm text-zinc-300 max-w-md mx-auto lg:mx-0 text-left">
            <li class="flex items-start gap-2.5">
              <span class="mt-1.5 size-1.5 rounded-full bg-brand shrink-0" aria-hidden="true"></span>
              <span>Kotak penanda dan panah penunjuk otomatis ke kartu zoom.</span>
            </li>
            <li class="flex items-start gap-2.5">
              <span class="mt-1.5 size-1.5 rounded-full bg-brand shrink-0" aria-hidden="true"></span>
              <span>Upscale 4x dengan Real-ESRGAN agar angka kecil tetap tajam.</span>
            </li>
            <li class="flex items-start gap-2.5">
              <span class="mt-1.5 size-1.5 rounded-full bg-brand shrink-0" aria-hidden="true"></span>
              <span>Langsung terpasang ke item utas dengan rasio 1080 × 1080.</span>
            </li>
          </ul>
        </div>
      </div>
    </section>

    <!-- 4. Penjadwal Rantai (#jadwal) -->
    <section id="jadwal" class="border-t border-border py-16 sm:py-24 scroll-mt-16">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 grid grid-cols-1 items-center gap-10 lg:grid-cols-12 lg:gap-12">
        <div class="min-w-0 lg:col-span-5 space-y-5 text-center lg:text-left" use:reveal={{ delay: 60 }}>
          <h2 class="text-2xl sm:text-3xl font-semibold tracking-tight leading-tight">
            Terbit otomatis sebagai rantai balasan, lengkap dengan pemulihan
          </h2>
          <p class="text-sm sm:text-base text-muted-foreground leading-relaxed">
            Jadwalkan utas panjang sesuai zona waktu Anda. Penjadwal berjalan tiap menit untuk menerbitkan item pertama lalu menyambung balasan berikutnya secara berurutan.
          </p>
          <p class="text-sm text-muted-foreground leading-relaxed">
            Jika koneksi API terputus di tengah jalan, Utas mencatat posisi terakhir dan melanjutkan dari item yang gagal tanpa menduplikasi bagian yang sudah terbit.
          </p>
        </div>

        <div class="min-w-0 lg:col-span-7">
          <ScheduleDemo />
        </div>
      </div>
    </section>

    <!-- 5. Centered Wide Showcase: Analitik (#analitik) -->
    <section id="analitik" class="border-t border-border bg-muted/25 py-16 sm:py-24 scroll-mt-16">
      <div class="mx-auto max-w-5xl px-4 sm:px-6 space-y-10">
        <div class="max-w-2xl mx-auto text-center space-y-3">
          <h2 class="text-2xl sm:text-3xl font-semibold tracking-tight">
            Ketahui jam paling ramai pembaca Anda
          </h2>
          <p class="text-sm sm:text-base text-muted-foreground">
            Setiap 3 jam, Utas menyinkronkan tayangan, suka, balasan, pertumbuhan pengikut, serta peta panas 7 × 24 langsung dari Threads API.
          </p>
        </div>

        <AnalyticsDemo />
      </div>
    </section>

    <!-- 6. Workspace Isolation & Key Ownership -->
    <section class="border-t border-border py-16 sm:py-20">
      <div class="mx-auto max-w-6xl px-4 sm:px-6 grid grid-cols-1 gap-8 lg:grid-cols-12 items-start">
        <div class="min-w-0 lg:col-span-5 space-y-2.5">
          <h2 class="text-2xl font-semibold tracking-tight">
            Workspace pribadi, kendali penuh di tangan Anda
          </h2>
          <p class="text-sm text-muted-foreground leading-relaxed">
            Setiap akun Google mendapatkan ruang kerja terisolasi untuk draf, gambar, jadwal, dan analitik.
          </p>
        </div>

        <div class="min-w-0 lg:col-span-7 grid gap-4 sm:grid-cols-2">
          <div use:reveal={{ delay: 40 }} class="rounded-xl border border-border bg-card p-5 space-y-1.5">
            <h3 class="text-sm font-semibold">Kunci API milik sendiri</h3>
            <p class="text-sm text-muted-foreground leading-relaxed">
              Masukkan token Threads dan kunci OpenAI Anda di halaman Pengaturan. Keduanya disimpan terenkripsi.
            </p>
          </div>
          <div use:reveal={{ delay: 120 }} class="rounded-xl border border-border bg-card p-5 space-y-1.5">
            <h3 class="text-sm font-semibold">Perpanjangan token otomatis</h3>
            <p class="text-sm text-muted-foreground leading-relaxed">
              Utas memantau masa berlaku token Threads Anda dan memperbaruinya otomatis saat tersisa kurang dari 10 hari.
            </p>
          </div>
        </div>
      </div>
    </section>

    <!-- 7. Closing CTA -->
    <section class="border-t border-border bg-muted/25 py-16 sm:py-20">
      <div class="mx-auto max-w-2xl px-4 sm:px-6 text-center space-y-5">
        <h2 class="text-2xl sm:text-3xl font-semibold tracking-tight">
          Siap merapikan jadwal utas Anda?
        </h2>
        <p class="text-sm sm:text-base text-muted-foreground">
          Masuk untuk langsung membuka ruang kerja pribadi Anda dan sambungkan akun Threads dalam beberapa menit.
        </p>
        <div class="pt-1">
          <a
            href={ctaHref}
            onclick={handleCtaClick}
            class="inline-flex items-center justify-center gap-2 h-12 px-6 rounded-md bg-primary text-primary-foreground text-sm font-medium hover:opacity-90 transition-opacity"
          >
            <span>{ctaLabel}</span>
            <ArrowRight class="size-4" aria-hidden="true" />
          </a>
        </div>
      </div>
    </section>
  </main>

  <footer class="border-t border-border py-8">
    <div class="mx-auto max-w-6xl px-4 sm:px-6 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4 text-xs text-muted-foreground">
      <div class="flex items-center gap-2">
        <span class="font-semibold text-foreground">Utas</span>
        <span>· Penulis, Komposer & Penjadwal Threads</span>
      </div>
      <div class="flex flex-wrap items-center gap-4">
        {#each navLinks as link}
          <a href={link.href} class="hover:text-foreground transition-colors">{link.label}</a>
        {/each}
        <a
          href="/login"
          onclick={(e) => {
            e.preventDefault();
            router.navigate('/login');
          }}
          class="hover:text-foreground transition-colors"
        >
          Masuk
        </a>
      </div>
    </div>
  </footer>
</div>
