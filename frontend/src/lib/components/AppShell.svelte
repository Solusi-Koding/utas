<script lang="ts">
  import { onMount, type Snippet } from 'svelte';
  import {
    House,
    FileText,
    CalendarDays,
    BarChart3,
    ImagePlus,
    Settings,
    Ellipsis,
    Sun,
    Moon,
    LogOut,
    PenLine,
    Lightbulb,
    MessagesSquare,
    PanelLeftClose,
    PanelLeftOpen,
    Search,
    CornerDownLeft,
    FolderKanban,
    Images,
    Plus
  } from '@lucide/svelte';
  import { api } from '$lib/api';
  import { inbox } from '$lib/inbox.svelte';
  import { mode, toggleMode } from 'mode-watcher';
  import { router } from '$lib/router.svelte';
  import { auth } from '$lib/auth.svelte';
  import { appSettings } from '$lib/settings.svelte';
  import * as DropdownMenu from '$lib/components/ui/dropdown-menu';
  import * as Sheet from '$lib/components/ui/sheet';
  import * as Dialog from '$lib/components/ui/dialog';
  import { Button } from '$lib/components/ui/button';

  let { children }: { children: Snippet } = $props();

  let moreOpen = $state(false);
  let collapsed = $state(false);
  let paletteOpen = $state(false);
  let paletteQuery = $state('');
  let paletteIndex = $state(0);
  let paletteInputEl = $state<HTMLInputElement | null>(null);

  const currentRoute = $derived(router.route.name);

  function isActive(target: string): boolean {
    if (target === '/') return currentRoute === 'home';
    if (target === '/posts') {
      return currentRoute === 'posts' || currentRoute === 'post-new' || currentRoute === 'post-edit';
    }
    if (target === '/campaigns') {
      return currentRoute === 'campaigns' || currentRoute === 'campaign-detail';
    }
    if (target === '/schedule') return currentRoute === 'schedule';
    if (target === '/analytics') return currentRoute === 'analytics';
    if (target === '/composer') return currentRoute === 'composer';
    if (target === '/media') return currentRoute === 'media';
    if (target === '/settings') return currentRoute === 'settings';
    if (target === '/ideas') return currentRoute === 'ideas';
    if (target === '/replies') return currentRoute === 'replies';
    return false;
  }

  function go(e: MouseEvent | null, path: string) {
    if (e) e.preventDefault();
    moreOpen = false;
    paletteOpen = false;
    router.navigate(path);
  }

  function toggleSidebar() {
    collapsed = !collapsed;
    try {
      localStorage.setItem('utas_sidebar_collapsed', collapsed ? '1' : '0');
    } catch {
      // ignore storage errors
    }
  }

  async function handleLogout() {
    moreOpen = false;
    await auth.logout();
    appSettings.reset();
    router.navigate('/login', { replace: true });
  }

  type NavItem = { href: string; label: string; icon: typeof House; group: 'studio' | 'distribusi' | 'sistem'; hint?: string };

  const navGroups: { key: 'studio' | 'distribusi' | 'sistem'; label: string; items: NavItem[] }[] = [
    {
      key: 'studio',
      label: 'Studio',
      items: [
        { href: '/', label: 'Beranda', icon: House, group: 'studio', hint: 'Ringkasan harian' },
        { href: '/posts', label: 'Utas', icon: FileText, group: 'studio', hint: 'Draf, jadwal, terbit' },
        { href: '/campaigns', label: 'Campaign', icon: FolderKanban, group: 'studio', hint: 'Kelompok endorse & share' },
        { href: '/ideas', label: 'Bank ide', icon: Lightbulb, group: 'studio', hint: 'Hook & brainstorming' },
        { href: '/composer', label: 'Komposer', icon: ImagePlus, group: 'studio', hint: 'Kartu zoom 1:1' },
        { href: '/media', label: 'Pustaka media', icon: Images, group: 'studio', hint: 'Galeri gambar & aset' }
      ]
    },
    {
      key: 'distribusi',
      label: 'Distribusi',
      items: [
        { href: '/schedule', label: 'Jadwal', icon: CalendarDays, group: 'distribusi', hint: 'Kalender terbit' },
        { href: '/replies', label: 'Balasan', icon: MessagesSquare, group: 'distribusi', hint: 'Kotak masuk komentar' },
        { href: '/analytics', label: 'Analitik', icon: BarChart3, group: 'distribusi', hint: 'Tayangan & pengikut' }
      ]
    },
    {
      key: 'sistem',
      label: 'Sistem',
      items: [{ href: '/settings', label: 'Pengaturan', icon: Settings, group: 'sistem', hint: 'Akun, token, antrean' }]
    }
  ];

  const allNavItems = navGroups.flatMap((g) => g.items);

  type PaletteAction = {
    id: string;
    label: string;
    hint: string;
    icon: typeof House;
    run: () => void;
  };

  type SearchResult = {
    posts: { id: number; title: string; status: string; snippet: string }[];
    campaigns: { id: number; name: string; client_name: string }[];
    ideas: { id: number; text: string; angle: string }[];
  };
  let remoteResults = $state<SearchResult>({ posts: [], campaigns: [], ideas: [] });
  let searchTimer: ReturnType<typeof setTimeout> | null = null;

  $effect(() => {
    const q = paletteQuery.trim();
    if (!paletteOpen || q.length < 2) {
      remoteResults = { posts: [], campaigns: [], ideas: [] };
      return;
    }
    if (searchTimer) clearTimeout(searchTimer);
    searchTimer = setTimeout(async () => {
      try {
        remoteResults = await api.get<SearchResult>(`/api/search?q=${encodeURIComponent(q)}`);
      } catch {
        // non-fatal
      }
    }, 180);
  });

  const paletteActions = $derived.by<PaletteAction[]>(() => {
    const base: PaletteAction[] = [
      {
        id: 'new-post',
        label: 'Tulis utas baru',
        hint: 'Buka editor utas kosong',
        icon: PenLine,
        run: () => go(null, '/posts/new')
      },
      ...allNavItems.map((item) => ({
        id: `nav-${item.href}`,
        label: item.label,
        hint: item.hint ?? item.href,
        icon: item.icon,
        run: () => go(null, item.href)
      })),
      {
        id: 'toggle-theme',
        label: mode.current === 'dark' ? 'Beralih ke mode terang' : 'Beralih ke mode gelap',
        hint: 'Ubah tampilan panel',
        icon: mode.current === 'dark' ? Sun : Moon,
        run: () => {
          toggleMode();
          paletteOpen = false;
        }
      }
    ];

    const q = paletteQuery.trim().toLowerCase();
    const filteredBase = !q
      ? base
      : base.filter((a) => a.label.toLowerCase().includes(q) || a.hint.toLowerCase().includes(q));

    const dynamic: PaletteAction[] = [
      ...remoteResults.posts.map((p) => ({
        id: `post-${p.id}`,
        label: p.title || p.snippet.slice(0, 60) || `Utas #${p.id}`,
        hint: `Utas (${p.status})`,
        icon: FileText,
        run: () => go(null, `/posts/${p.id}`)
      })),
      ...remoteResults.campaigns.map((c) => ({
        id: `camp-${c.id}`,
        label: c.name,
        hint: c.client_name ? `Campaign · ${c.client_name}` : 'Campaign',
        icon: FolderKanban,
        run: () => go(null, `/campaigns/${c.id}`)
      })),
      ...remoteResults.ideas.map((idItem) => ({
        id: `idea-${idItem.id}`,
        label: idItem.text.slice(0, 64),
        hint: idItem.angle ? `Ide · ${idItem.angle}` : 'Ide',
        icon: Lightbulb,
        run: () => go(null, `/posts/new?hook=${encodeURIComponent(idItem.text)}`)
      }))
    ];

    return [...filteredBase, ...dynamic];
  });

  $effect(() => {
    if (paletteOpen) {
      paletteQuery = '';
      paletteIndex = 0;
      setTimeout(() => paletteInputEl?.focus(), 20);
    }
  });

  $effect(() => {
    if (paletteIndex >= paletteActions.length) {
      paletteIndex = Math.max(0, paletteActions.length - 1);
    }
  });

  function onGlobalKeydown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      paletteOpen = !paletteOpen;
    }
  }

  function onPaletteKeydown(e: KeyboardEvent) {
    if (paletteActions.length === 0) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      paletteIndex = (paletteIndex + 1) % paletteActions.length;
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      paletteIndex = (paletteIndex - 1 + paletteActions.length) % paletteActions.length;
    } else if (e.key === 'Enter') {
      e.preventDefault();
      paletteActions[paletteIndex]?.run();
    }
  }

  const mobileTabs = [
    { href: '/', label: 'Beranda', icon: House },
    { href: '/posts', label: 'Utas', icon: FileText },
    { href: '/schedule', label: 'Jadwal', icon: CalendarDays },
    { href: '/replies', label: 'Balasan', icon: MessagesSquare }
  ];

  const moreItems = [
    { href: '/campaigns', label: 'Campaign', icon: FolderKanban },
    { href: '/analytics', label: 'Analitik', icon: BarChart3 },
    { href: '/ideas', label: 'Bank ide', icon: Lightbulb },
    { href: '/composer', label: 'Komposer gambar', icon: ImagePlus },
    { href: '/media', label: 'Pustaka media', icon: Images },
    { href: '/settings', label: 'Pengaturan', icon: Settings }
  ];

  const isMoreActive = $derived(moreItems.some((m) => isActive(m.href)));

  const userInitials = $derived.by(() => {
    const src = (auth.user?.name || auth.user?.email || 'U').trim();
    const parts = src.split(/\s+/).filter(Boolean);
    if (parts.length >= 2) {
      return (parts[0][0] + parts[1][0]).toUpperCase();
    }
    return src.slice(0, 2).toUpperCase();
  });

  const threadsConnected = $derived(appSettings.data?.threads.connected ?? false);
  const threadsUsername = $derived(appSettings.data?.threads.username ?? '');

  onMount(() => {
    try {
      collapsed = localStorage.getItem('utas_sidebar_collapsed') === '1';
    } catch {
      collapsed = false;
    }
    appSettings.load();
  });
</script>

<svelte:window onkeydown={onGlobalKeydown} />

<div class="min-h-dvh bg-background text-foreground flex flex-col md:flex-row">
  <!-- Desktop Sidebar -->
  <aside
    class="hidden md:flex md:shrink-0 md:flex-col md:border-r md:border-sidebar-border md:bg-sidebar md:sticky md:top-0 md:h-dvh transition-[width] duration-200 {collapsed ? 'md:w-[68px]' : 'md:w-60'}"
    aria-label="Navigasi utama"
  >
    <div class="flex items-center {collapsed ? 'justify-center px-2' : 'justify-between px-4'} h-14 border-b border-sidebar-border">
      {#if !collapsed}
        <a
          href="/"
          onclick={(e) => go(e, '/')}
          class="flex items-center gap-2.5 font-semibold tracking-tight text-base text-sidebar-foreground"
        >
          <span
            class="inline-flex size-7 items-center justify-center rounded-md bg-zinc-900 dark:bg-zinc-950 border border-border/60 shrink-0"
            aria-hidden="true"
          >
            <span class="size-2.5 rounded-full bg-brand"></span>
          </span>
          <span>Utas</span>
        </a>
      {/if}

      <div class="flex items-center gap-1">
        {#if !collapsed}
          <button
            type="button"
            onclick={toggleMode}
            class="inline-flex size-8 items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-sidebar-accent transition-colors"
            aria-label={mode.current === 'dark' ? 'Beralih ke mode terang' : 'Beralih ke mode gelap'}
            title={mode.current === 'dark' ? 'Mode terang' : 'Mode gelap'}
          >
            {#if mode.current === 'dark'}
              <Sun class="size-4" aria-hidden="true" />
            {:else}
              <Moon class="size-4" aria-hidden="true" />
            {/if}
          </button>
        {/if}
        <button
          type="button"
          onclick={toggleSidebar}
          aria-expanded={!collapsed}
          aria-label={collapsed ? 'Perluas sidebar' : 'Ciutkan sidebar'}
          title={collapsed ? 'Perluas sidebar' : 'Ciutkan sidebar'}
          class="inline-flex size-8 items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-sidebar-accent transition-colors"
        >
          {#if collapsed}
            <PanelLeftOpen class="size-4" aria-hidden="true" />
          {:else}
            <PanelLeftClose class="size-4" aria-hidden="true" />
          {/if}
        </button>
      </div>
    </div>

    <div class="{collapsed ? 'px-2' : 'px-3'} pt-3 space-y-2">
      <Button
        href="/posts/new"
        onclick={(e: MouseEvent) => go(e, '/posts/new')}
        aria-label="Tulis utas"
        title={collapsed ? 'Tulis utas' : undefined}
        class="w-full {collapsed ? 'justify-center px-0' : 'justify-start gap-2'} h-10 font-medium bg-brand text-brand-foreground hover:bg-brand/90"
      >
        <PenLine class="size-4 shrink-0" aria-hidden="true" />
        {#if !collapsed}
          <span>Tulis utas</span>
        {/if}
      </Button>

      <button
        type="button"
        onclick={() => (paletteOpen = true)}
        aria-label="Buka pencarian cepat"
        title={collapsed ? 'Lompat cepat (⌘K)' : undefined}
        class="w-full flex items-center {collapsed ? 'justify-center px-0' : 'justify-between px-2.5'} h-9 rounded-md border border-sidebar-border bg-background/60 text-xs text-muted-foreground hover:text-foreground hover:border-foreground/25 transition-colors"
      >
        <span class="flex items-center gap-2">
          <Search class="size-3.5 shrink-0" aria-hidden="true" />
          {#if !collapsed}
            <span>Lompat cepat...</span>
          {/if}
        </span>
        {#if !collapsed}
          <span class="kbd-hint">⌘K</span>
        {/if}
      </button>
    </div>

    <nav class="flex-1 {collapsed ? 'px-2' : 'px-3'} py-3 space-y-4 overflow-y-auto" aria-label="Menu utama">
      {#each navGroups as group, gi (group.key)}
        <div class="space-y-1">
          {#if !collapsed}
            <p class="px-3 pb-0.5 text-[11px] font-semibold text-muted-foreground/80 tracking-wide">
              {group.label}
            </p>
          {:else if gi > 0}
            <div class="mx-2 my-1.5 border-t border-sidebar-border" aria-hidden="true"></div>
          {/if}

          {#each group.items as item (item.href)}
            {@const active = isActive(item.href)}
            {@const Icon = item.icon}
            <a
              href={item.href}
              onclick={(e) => go(e, item.href)}
              aria-current={active ? 'page' : undefined}
              aria-label={item.label}
              title={collapsed ? item.label : undefined}
              class="relative flex items-center {collapsed ? 'justify-center px-0 py-2.5' : 'gap-2.5 px-3 py-2'} rounded-md text-sm font-medium transition-colors {active
                ? 'bg-sidebar-accent text-sidebar-accent-foreground font-semibold'
                : 'text-muted-foreground hover:text-sidebar-foreground hover:bg-sidebar-accent/60'}"
            >
              {#if active}
                <span
                  class="absolute left-0 top-1/2 -translate-y-1/2 h-5 w-1 rounded-r-full bg-brand"
                  aria-hidden="true"
                ></span>
              {/if}
              <span class="relative flex items-center justify-center shrink-0">
                <Icon class="size-4" aria-hidden="true" />
                {#if collapsed && item.href === '/replies' && inbox.open > 0}
                  <span class="absolute -top-1.5 -right-2 min-w-4 h-4 px-1 rounded-full bg-brand text-zinc-950 text-[10px] font-semibold inline-flex items-center justify-center tabular-nums">
                    {inbox.open > 9 ? '9+' : inbox.open}
                  </span>
                {/if}
              </span>
              {#if !collapsed}
                <span class="flex-1 truncate">{item.label}</span>
                {#if item.href === '/replies' && inbox.open > 0}
                  <span class="min-w-5 h-5 px-1.5 rounded-full bg-brand text-zinc-950 text-[11px] font-semibold inline-flex items-center justify-center tabular-nums">
                    {inbox.open > 99 ? '99+' : inbox.open}
                  </span>
                {:else if item.href === '/schedule' && inbox.scheduled > 0}
                  <span class="min-w-5 h-5 px-1.5 rounded-full bg-muted text-foreground text-[11px] font-medium inline-flex items-center justify-center tabular-nums">
                    {inbox.scheduled > 99 ? '99+' : inbox.scheduled}
                  </span>
                {/if}
              {/if}
            </a>
          {/each}
        </div>
      {/each}
    </nav>

    <div class="{collapsed ? 'p-2' : 'p-3'} border-t border-sidebar-border space-y-2">
      {#if !collapsed && appSettings.loaded}
        <a
          href="/settings"
          onclick={(e) => go(e, '/settings')}
          class="flex items-center gap-2 px-2.5 py-1.5 rounded-md text-xs border border-sidebar-border bg-background/50 hover:bg-sidebar-accent/60 transition-colors"
        >
          <span
            class="size-2 rounded-full shrink-0 {threadsConnected ? 'bg-emerald-500' : 'bg-amber-500'}"
            aria-hidden="true"
          ></span>
          <span class="truncate text-muted-foreground">
            {threadsConnected ? `@${threadsUsername}` : 'Threads belum terhubung'}
          </span>
        </a>
      {/if}

      <DropdownMenu.Root>
        <DropdownMenu.Trigger
          aria-label="Menu akun"
          class="w-full flex items-center {collapsed ? 'justify-center px-1' : 'justify-between gap-2.5 px-2.5'} py-2 rounded-md text-left hover:bg-sidebar-accent transition-colors"
        >
          <div class="flex items-center gap-2.5 min-w-0">
            {#if auth.user?.avatar_url}
              <img
                src={auth.user.avatar_url}
                alt={auth.user.name || 'Avatar pengguna'}
                width="32"
                height="32"
                class="size-8 rounded-full object-cover border border-border shrink-0"
              />
            {:else}
              <span
                class="size-8 rounded-full bg-muted text-foreground text-xs font-semibold flex items-center justify-center border border-border shrink-0"
                aria-hidden="true"
              >
                {userInitials}
              </span>
            {/if}
            {#if !collapsed}
              <div class="min-w-0">
                <p class="text-sm font-medium truncate">{auth.user?.name ?? 'Akun'}</p>
                <p class="text-xs text-muted-foreground truncate">{auth.user?.email ?? ''}</p>
              </div>
            {/if}
          </div>
          {#if !collapsed}
            <Ellipsis class="size-4 text-muted-foreground shrink-0" aria-hidden="true" />
          {/if}
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="end" class="w-52">
          <div class="px-2.5 py-2 border-b border-border">
            <p class="text-sm font-medium truncate">{auth.user?.name ?? 'Akun'}</p>
            <p class="text-xs text-muted-foreground truncate">{auth.user?.email ?? ''}</p>
          </div>
          <DropdownMenu.Item onclick={toggleMode} class="mt-1">
            {#if mode.current === 'dark'}
              <Sun class="size-4 mr-2" aria-hidden="true" />
              Mode terang
            {:else}
              <Moon class="size-4 mr-2" aria-hidden="true" />
              Mode gelap
            {/if}
          </DropdownMenu.Item>
          <DropdownMenu.Separator />
          <DropdownMenu.Item onclick={handleLogout} class="text-destructive focus:text-destructive">
            <LogOut class="size-4 mr-2" aria-hidden="true" />
            Keluar
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    </div>
  </aside>

  <!-- Mobile Top Header -->
  <header
    class="md:hidden sticky top-0 z-30 flex items-center justify-between h-13 px-4 bg-background/95 backdrop-blur-sm border-b border-border"
  >
    <a
      href="/"
      onclick={(e) => go(e, '/')}
      class="flex items-center gap-2 font-semibold tracking-tight text-base"
    >
      <span
        class="inline-flex size-6 items-center justify-center rounded-md bg-zinc-900 dark:bg-zinc-950 border border-border/60"
        aria-hidden="true"
      >
        <span class="size-2 rounded-full bg-brand"></span>
      </span>
      <span>Utas</span>
    </a>

    <div class="flex items-center gap-1.5">
      <a
        href="/posts/new"
        onclick={(e) => go(e, '/posts/new')}
        class="inline-flex items-center gap-1.5 h-9 px-3 rounded-md bg-brand text-brand-foreground text-xs font-semibold"
      >
        <PenLine class="size-3.5" aria-hidden="true" />
        Tulis
      </a>
      <button
        type="button"
        onclick={() => (paletteOpen = true)}
        class="inline-flex size-9 items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-muted"
        aria-label="Lompat cepat"
      >
        <Search class="size-4" aria-hidden="true" />
      </button>
      <button
        type="button"
        onclick={toggleMode}
        class="inline-flex size-9 items-center justify-center rounded-md text-muted-foreground hover:text-foreground hover:bg-muted"
        aria-label={mode.current === 'dark' ? 'Mode terang' : 'Mode gelap'}
      >
        {#if mode.current === 'dark'}
          <Sun class="size-4" aria-hidden="true" />
        {:else}
          <Moon class="size-4" aria-hidden="true" />
        {/if}
      </button>

      <DropdownMenu.Root>
        <DropdownMenu.Trigger
          class="inline-flex size-9 items-center justify-center rounded-full border border-border overflow-hidden bg-muted"
          aria-label="Menu akun"
        >
          {#if auth.user?.avatar_url}
            <img
              src={auth.user.avatar_url}
              alt={auth.user.name || 'Avatar pengguna'}
              width="36"
              height="36"
              class="size-9 object-cover"
            />
          {:else}
            <span class="text-xs font-semibold text-foreground">{userInitials}</span>
          {/if}
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="end" class="w-56">
          <div class="px-2.5 py-2 border-b border-border">
            <p class="text-sm font-medium truncate">{auth.user?.name ?? 'Akun'}</p>
            <p class="text-xs text-muted-foreground truncate">{auth.user?.email ?? ''}</p>
          </div>
          <DropdownMenu.Item onclick={handleLogout} class="text-destructive focus:text-destructive mt-1">
            <LogOut class="size-4 mr-2" aria-hidden="true" />
            Keluar
          </DropdownMenu.Item>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    </div>
  </header>

  <!-- Main Content -->
  <main class="flex-1 min-w-0 pb-20 md:pb-8">
    <div class="max-w-6xl mx-auto px-4 py-4 md:px-6 md:py-6">
      {@render children()}
    </div>
  </main>

  <!-- Mobile Floating Quick Write Button -->
  {#if currentRoute !== 'post-new' && currentRoute !== 'post-edit'}
    <a
      href="/posts/new"
      onclick={(e) => go(e, '/posts/new')}
      aria-label="Tulis utas baru"
      class="md:hidden fixed right-4 bottom-20 z-30 size-12 rounded-full bg-brand text-brand-foreground shadow-lg flex items-center justify-center border border-border/30 active:scale-95 transition-transform"
    >
      <Plus class="size-5" aria-hidden="true" />
    </a>
  {/if}

  <!-- Mobile Bottom Tab Bar -->
  <nav
    class="md:hidden fixed bottom-0 inset-x-0 z-30 bg-background/95 backdrop-blur-sm border-t border-border pb-[env(safe-area-inset-bottom)]"
    aria-label="Navigasi bawah"
  >
    <div class="grid grid-cols-5 h-15">
      {#each mobileTabs as tab}
        {@const active = isActive(tab.href)}
        {@const Icon = tab.icon}
        <a
          href={tab.href}
          onclick={(e) => go(e, tab.href)}
          aria-current={active ? 'page' : undefined}
          class="flex flex-col items-center justify-center gap-0.5 text-[11px] font-medium min-h-[44px] {active
            ? 'text-foreground font-semibold'
            : 'text-muted-foreground'}"
        >
          <span class="relative flex items-center justify-center px-3 py-0.5 rounded-full {active ? 'bg-brand/20' : ''}">
            <Icon class="size-4.5" aria-hidden="true" />
            {#if tab.href === '/replies' && inbox.open > 0}
              <span class="absolute -top-1 -right-1.5 min-w-4 h-4 px-1 rounded-full bg-brand text-zinc-950 text-[10px] font-semibold inline-flex items-center justify-center tabular-nums">
                {inbox.open > 9 ? '9+' : inbox.open}
              </span>
            {/if}
          </span>
          <span>{tab.label}</span>
        </a>
      {/each}

      <button
        type="button"
        onclick={() => (moreOpen = true)}
        aria-expanded={moreOpen}
        class="flex flex-col items-center justify-center gap-0.5 text-[11px] font-medium min-h-[44px] {isMoreActive
          ? 'text-foreground font-semibold'
          : 'text-muted-foreground'}"
      >
        <span class="relative flex items-center justify-center px-3 py-0.5 rounded-full {isMoreActive ? 'bg-brand/20' : ''}">
          <Ellipsis class="size-4.5" aria-hidden="true" />
        </span>
        <span>Lainnya</span>
      </button>
    </div>
  </nav>

  <!-- Mobile More Sheet -->
  <Sheet.Root bind:open={moreOpen}>
    <Sheet.Content side="bottom" class="rounded-t-xl pb-6">
      <Sheet.Header class="text-left pb-2">
        <Sheet.Title>Menu lainnya</Sheet.Title>
      </Sheet.Header>
      <div class="space-y-1.5 mt-2">
        {#each moreItems as item}
          {@const Icon = item.icon}
          <a
            href={item.href}
            onclick={(e) => go(e, item.href)}
            class="flex items-center gap-3 px-3 py-3 rounded-lg text-sm font-medium min-h-[44px] {isActive(item.href)
              ? 'bg-accent text-accent-foreground font-semibold'
              : 'hover:bg-muted'}"
          >
            <Icon class="size-5" aria-hidden="true" />
            <span>{item.label}</span>
          </a>
        {/each}
        <button
          type="button"
          onclick={toggleMode}
          class="w-full flex items-center gap-3 px-3 py-3 rounded-lg text-sm font-medium min-h-[44px] hover:bg-muted text-left"
        >
          {#if mode.current === 'dark'}
            <Sun class="size-5" aria-hidden="true" />
            <span>Beralih ke mode terang</span>
          {:else}
            <Moon class="size-5" aria-hidden="true" />
            <span>Beralih ke mode gelap</span>
          {/if}
        </button>
        <button
          type="button"
          onclick={handleLogout}
          class="w-full flex items-center gap-3 px-3 py-3 rounded-lg text-sm font-medium min-h-[44px] text-destructive hover:bg-destructive/10 text-left"
        >
          <LogOut class="size-5" aria-hidden="true" />
          <span>Keluar ({auth.user?.email ?? ''})</span>
        </button>
      </div>
    </Sheet.Content>
  </Sheet.Root>

  <!-- Quick Jump Command Palette (Cmd+K / Ctrl+K) -->
  <Dialog.Root bind:open={paletteOpen}>
    <Dialog.Content class="p-0 overflow-hidden max-w-md gap-0">
      <div class="flex items-center gap-2.5 px-3.5 border-b border-border">
        <Search class="size-4 text-muted-foreground shrink-0" aria-hidden="true" />
        <input
          bind:this={paletteInputEl}
          bind:value={paletteQuery}
          onkeydown={onPaletteKeydown}
          type="text"
          placeholder="Lompat ke halaman atau aksi..."
          aria-label="Lompat ke halaman atau aksi"
          class="w-full h-12 bg-transparent text-sm outline-none placeholder:text-muted-foreground"
        />
        <span class="kbd-hint shrink-0">Esc</span>
      </div>
      <div class="max-h-72 overflow-y-auto p-1.5" role="listbox" aria-label="Daftar tujuan">
        {#if paletteActions.length === 0}
          <p class="py-8 text-center text-xs text-muted-foreground">Tidak ada hasil yang cocok.</p>
        {:else}
          {#each paletteActions as action, idx (action.id)}
            {@const Icon = action.icon}
            {@const selected = idx === paletteIndex}
            <button
              type="button"
              role="option"
              aria-selected={selected}
              onmouseenter={() => (paletteIndex = idx)}
              onclick={action.run}
              class="w-full flex items-center justify-between gap-3 px-3 py-2.5 rounded-lg text-left text-sm transition-colors {selected
                ? 'bg-accent text-accent-foreground'
                : 'hover:bg-muted/60'}"
            >
              <span class="flex items-center gap-2.5 min-w-0">
                <Icon class="size-4 text-muted-foreground shrink-0" aria-hidden="true" />
                <span class="min-w-0">
                  <span class="block font-medium truncate">{action.label}</span>
                  <span class="block text-xs text-muted-foreground truncate">{action.hint}</span>
                </span>
              </span>
              {#if selected}
                <CornerDownLeft class="size-3.5 text-muted-foreground shrink-0" aria-hidden="true" />
              {/if}
            </button>
          {/each}
        {/if}
      </div>
    </Dialog.Content>
  </Dialog.Root>
</div>
