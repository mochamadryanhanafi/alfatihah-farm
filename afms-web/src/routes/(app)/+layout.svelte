<script lang="ts">
	import { page } from '$app/state';
	import { can } from '#lib/auth/can';
	import { isFieldManager } from '#lib/beranda/helpers';
	import { THEME_COOKIE, THEME_MAX_AGE, otherTheme, themeToggleLabel, type Theme } from '#lib/theme';
	import { isActive, NAV_MINI_COOKIE, NAV_MINI_VALUE, NAV_WIDE_VALUE, sectionFor, visibleNav } from '#lib/nav';
	import Icon from '#lib/ui/Icon.svelte';
	import Sidebar from '#lib/ui/Sidebar.svelte';

	let { data, children } = $props();

	let drawer = $state(false);
	const path = $derived(page.url.pathname);
	const groups = $derived(visibleNav(data.permissions));
	const title = $derived(sectionFor(path)?.title ?? 'AFMS');
	const canScan = $derived(can(data.permissions, 'scan.use'));
	const unreadLabel = $derived(data.unread > 0 ? `Notifikasi, ${data.unread} belum dibaca` : 'Notifikasi');

	// Tab bawah di HP (DESIGN.md §2): Beranda · Ternak · Timbang · Kesehatan · Menu.
	const tabs = $derived(
		[
			isFieldManager(data.permissions)
				? { label: 'Beranda', href: '/beranda', icon: 'house', permission: 'farm.view' }
				: { label: 'Beranda', href: '/dashboard', icon: 'house', permission: 'dashboard.view' },
			{ label: 'Ternak', href: '/animals', icon: 'rabbit', permission: 'livestock.view' },
			{ label: 'Timbang', href: '/weighings', icon: 'scale', permission: 'weighing.view' },
			{ label: 'Kesehatan', href: '/health', icon: 'stethoscope', permission: 'health.view' }
		].filter((t) => can(data.permissions, t.permission))
	);

	// Menu samping desktop: bawaan kecil (ikon saja), bisa dilebarkan; pilihan diingat di cookie (dibaca server → tanpa kedip).
	let miniPref = $state<boolean | null>(null);
	const mini = $derived(miniPref ?? data.navMini);
	// TODO(design): label tombol "Kecilkan menu" / "Lebarkan menu" belum ada di DESIGN.md (fitur atas permintaan pemilik, 21 Des 2026).
	const miniLabel = $derived(mini ? 'Lebarkan menu' : 'Kecilkan menu');
	function toggleMini() {
		miniPref = !mini;
		const value = miniPref ? NAV_MINI_VALUE : NAV_WIDE_VALUE;
		document.cookie = `${NAV_MINI_COOKIE}=${value}; path=/; max-age=${60 * 60 * 24 * 365}; samesite=lax`;
	}

	// Tema terang/gelap: pilihan disimpan di cookie (dibaca server → <html data-theme> tanpa kedip), langsung diterapkan di halaman.
	let themePref = $state<Theme | null>(null);
	const theme = $derived(themePref ?? data.theme);
	const themeLabel = $derived(themeToggleLabel(theme));
	function toggleTheme() {
		themePref = otherTheme(theme);
		document.documentElement.dataset.theme = themePref;
		document.cookie = `${THEME_COOKIE}=${themePref}; path=/; max-age=${THEME_MAX_AGE}; samesite=lax`;
	}

	function closeOnEscape(e: KeyboardEvent) {
		if (e.key === 'Escape') drawer = false;
	}
</script>

<svelte:window onkeydown={closeOnEscape} />
<svelte:head><title>{title} · AFMS</title></svelte:head>

<a class="skip" href="#isi">Lewati ke isi halaman</a>

<div class="shell" class:mini>
	<aside class="sidebar" aria-label="Navigasi">
		<a class="brand" href={isFieldManager(data.permissions) ? '/beranda' : '/dashboard'}><img src="/brand/logo.png" alt="Alfatihah Farm" width="110" height="40" /></a>
		<div class="scroll"><Sidebar {groups} {path} {mini} /></div>
		<p class="ver">AFMS</p>
	</aside>

	{#if drawer}
		<div class="scrim" role="presentation" onclick={() => (drawer = false)}></div>
		<aside class="drawer" aria-label="Menu">
			<div class="drawer-head">
				<span class="brand"><img src="/brand/logo.png" alt="Alfatihah Farm" width="110" height="40" /></span>
				<button class="icon-btn" aria-label="Tutup menu" onclick={() => (drawer = false)}><Icon name="x" /></button>
			</div>
			<div class="scroll"><Sidebar {groups} {path} onnavigate={() => (drawer = false)} /></div>
			<form method="POST" action="/logout" class="drawer-foot">
				<button class="logout" type="submit"><Icon name="log-out" /> Keluar</button>
			</form>
		</aside>
	{/if}

	<div class="main">
		<header class="topbar">
			<!-- Desktop: tombol kecilkan/lebarkan menu tepat di sebelah logo (posisi sama di kedua mode). -->
			<button type="button" class="icon-btn collapse-btn" aria-label={miniLabel} title={miniLabel} aria-expanded={!mini} onclick={toggleMini}>
				<Icon name={mini ? 'panel-left-open' : 'panel-left-close'} />
			</button>
			<button class="icon-btn menu-btn" aria-label="Buka menu" aria-expanded={drawer} onclick={() => (drawer = true)}><Icon name="menu" /></button>
			<h1 class="title">{title}</h1>

			<form class="search" method="GET" action="/search" role="search">
				<Icon name="search" size={18} />
				<input type="search" name="q" placeholder="Cari eartag, invoice, customer, LOT…" aria-label="Pencarian global" />
			</form>

			{#if data.farms.length > 1}
				<form method="POST" action="/farm" class="farm">
					<input type="hidden" name="next" value={path} />
					<label class="sr-only" for="farm-select">Farm aktif</label>
					<Icon name="map-pin" size={16} />
					<select id="farm-select" name="farm_id" onchange={(e) => e.currentTarget.form?.requestSubmit()}>
						{#each data.farms as f (f.id)}
							<option value={f.id} selected={f.id === data.farm.id}>{f.short_name}</option>
						{/each}
					</select>
					<noscript><button type="submit">Ganti</button></noscript>
				</form>
			{:else}
				<span class="farm chip"><Icon name="map-pin" size={16} /> {data.farm.short_name}</span>
			{/if}

			<!-- TODO(W-8): sakelar bahasa ID | EN (DESIGN.md §2) menunggu keputusan i18n. -->
			<button type="button" class="icon-btn" aria-label={themeLabel} title={themeLabel} onclick={toggleTheme}>
				<Icon name={theme === 'dark' ? 'sun' : 'moon'} />
			</button>
			{#if canScan}
				<a class="icon-btn" href="/scan" aria-label="Scan QR"><Icon name="scan-line" /></a>
			{/if}
			<a class="icon-btn bell" href="/notifications" aria-label={unreadLabel}>
				<Icon name="bell" />
				{#if data.unread > 0}<span class="dot" aria-hidden="true">{data.unread > 99 ? '99+' : data.unread}</span>{/if}
			</a>

			<details class="profile">
				<summary class="icon-btn" aria-label="Akun: {data.me.name}"><Icon name="circle-user" size={24} /></summary>
				<div class="menu">
					<div class="who">
						<strong>{data.me.name}</strong>
						<span>{data.farm.role_label} · {data.farm.name}</span>
						<span>{data.me.email}</span>
					</div>
					<a href="/profile">Profil & Password</a>
					<form method="POST" action="/logout"><button type="submit">Keluar</button></form>
				</div>
			</details>
		</header>

		<main id="isi" class="content">{@render children()}</main>

		<nav class="tabbar" aria-label="Navigasi bawah">
			{#each tabs as t (t.href)}
				<a href={t.href} class:on={isActive(t.href, path)} aria-current={isActive(t.href, path) ? 'page' : undefined}>
					<Icon name={t.icon} /><span>{t.label}</span>
				</a>
			{/each}
			<button type="button" onclick={() => (drawer = true)}><Icon name="menu" /><span>Menu</span></button>
		</nav>
	</div>
</div>

<style>
	/* Cetak (laporan/dokumen): sembunyikan kerangka aplikasi, isi memenuhi halaman. */
	@media print {
		.sidebar,
		.topbar,
		.tabbar,
		.drawer,
		.scrim,
		.skip {
			display: none !important;
		}
		.main {
			margin-left: 0 !important;
		}
		.content {
			max-width: none;
			padding: 0;
		}
	}

	.skip {
		position: absolute;
		left: -999px;
	}
	.skip:focus {
		left: 8px;
		top: 8px;
		z-index: 100;
		padding: 8px 12px;
		background: var(--color-surface);
	}
	.shell {
		min-height: 100vh;
	}
	.sidebar {
		position: fixed;
		inset: 0 auto 0 0;
		width: var(--size-sidebar);
		display: none;
		flex-direction: column;
		background: var(--gradient-sidebar);
		border-right: var(--border-width) solid var(--color-border);
		z-index: 20;
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 10px;
		height: var(--size-topbar);
		padding: 0 16px;
		font: 700 16px/20px var(--font-sans);
		color: var(--color-text);
		text-decoration: none;
		border-bottom: var(--border-width) solid var(--color-border);
		/* Logo berlatar putih: area logo tetap putih, gradasi menu dimulai di bawahnya. */
		background: var(--color-surface);
	}
	.brand img {
		display: block;
		height: 32px;
		width: auto;
		max-width: 100%;
		object-fit: contain;
	}
	.scroll {
		flex: 1;
		overflow-y: auto;
		padding: 12px;
	}
	.ver {
		margin: 0;
		padding: 12px 16px;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}

	.main {
		display: flex;
		flex-direction: column;
		min-height: 100vh;
	}
	.topbar {
		position: sticky;
		top: 0;
		z-index: 10;
		display: flex;
		align-items: center;
		gap: 8px;
		height: var(--size-appbar-mobile);
		padding: 0 12px;
		background: var(--color-surface);
		border-bottom: var(--border-width) solid var(--color-brand-line);
	}
	/* Pita brand di tepi atas topbar (DESIGN.md §1 "Penegasan"). */
	.topbar::before {
		content: '';
		position: absolute;
		inset: 0 0 auto 0;
		height: 3px;
		background: var(--gradient-primary);
	}
	.drawer-head .brand {
		border-bottom: 0;
	}
	.title {
		flex: 1;
		font: 800 17px/24px var(--font-sans);
		letter-spacing: -0.01em;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.search {
		display: none;
	}
	/* Tombol kecilkan menu hanya untuk desktop (HP memakai laci Menu). */
	.topbar .collapse-btn {
		display: none;
	}
	.icon-btn {
		position: relative;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border: 0;
		border-radius: var(--radius-control);
		background: transparent;
		color: var(--color-text);
		cursor: pointer;
		list-style: none;
	}
	.icon-btn:hover {
		background: var(--color-surface-muted);
	}
	.icon-btn::-webkit-details-marker {
		display: none;
	}
	.dot {
		position: absolute;
		top: 4px;
		right: 2px;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		border-radius: 9px;
		background: var(--color-danger-solid);
		color: var(--color-on-brand);
		font: 700 11px/18px var(--font-sans);
		text-align: center;
	}
	.farm {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--color-text-secondary);
	}
	.farm select {
		min-height: 36px;
		padding: 0 8px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
	}
	.chip {
		display: none;
		padding: 6px 10px;
		border: var(--border-width) solid var(--color-border);
		border-radius: 999px;
		font: 500 13px/18px var(--font-sans);
	}
	.profile {
		position: relative;
	}
	.profile .menu {
		position: absolute;
		right: 0;
		top: 48px;
		width: 280px;
		display: grid;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
		overflow: hidden;
	}
	.who {
		display: grid;
		gap: 2px;
		padding: 14px 16px;
		border-bottom: var(--border-width) solid var(--color-border);
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.who strong {
		color: var(--color-text);
		font-size: 15px;
	}
	.menu a,
	.menu button {
		display: block;
		width: 100%;
		padding: 12px 16px;
		border: 0;
		background: transparent;
		text-align: left;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text);
		text-decoration: none;
		cursor: pointer;
	}
	.menu a:hover,
	.menu button:hover {
		background: var(--color-surface-muted);
	}

	.content {
		flex: 1;
		width: 100%;
		max-width: var(--size-content-max);
		margin: 0 auto;
		padding: 16px 16px 88px;
	}

	.tabbar {
		position: fixed;
		inset: auto 0 0 0;
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: 1fr;
		height: 60px;
		background: var(--color-surface);
		border-top: var(--border-width) solid var(--color-border);
		z-index: 15;
	}
	.tabbar a,
	.tabbar button {
		display: grid;
		justify-items: center;
		align-content: center;
		gap: 2px;
		border: 0;
		background: transparent;
		color: var(--color-text-secondary);
		font: 500 11px/14px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
	}
	.tabbar .on {
		color: var(--color-brand-700);
		font-weight: 700;
		background: var(--color-brand-tint);
		box-shadow: inset 0 3px 0 var(--color-brand-600);
	}

	.scrim {
		position: fixed;
		inset: 0;
		background: rgb(17 24 39 / 0.5);
		z-index: 30;
	}
	.drawer {
		position: fixed;
		inset: 0 auto 0 0;
		width: min(86vw, 320px);
		display: flex;
		flex-direction: column;
		background: var(--gradient-sidebar);
		z-index: 31;
	}
	.drawer-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding-right: 8px;
		background: var(--color-surface);
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.drawer-foot {
		padding: 8px 12px 16px;
		border-top: var(--border-width) solid var(--color-border);
	}
	.logout {
		display: flex;
		align-items: center;
		gap: 10px;
		width: 100%;
		min-height: 44px;
		padding: 0 12px;
		border: 0;
		background: transparent;
		font: 600 14px/20px var(--font-sans);
		color: var(--color-danger);
		cursor: pointer;
	}

	@media (min-width: 1024px) {
		.sidebar {
			display: flex;
		}
		.main {
			margin-left: var(--size-sidebar);
		}
		.topbar {
			height: var(--size-topbar);
			padding: 0 24px;
			gap: 12px;
		}
		.menu-btn,
		.tabbar,
		.drawer,
		.scrim {
			display: none;
		}
		.search {
			display: flex;
			align-items: center;
			gap: 8px;
			flex: 0 1 380px;
			min-height: 40px;
			padding: 0 12px;
			border: var(--border-width) solid var(--color-border);
			border-radius: var(--radius-control);
			background: var(--color-bg);
			color: var(--color-text-secondary);
		}
		.search input {
			flex: 1;
			min-width: 0;
			border: 0;
			background: transparent;
			color: var(--color-text);
		}
		.search input:focus {
			outline: none;
		}
		.chip {
			display: inline-flex;
		}
		/* Search tetap di kiri (dekat judul); farm/scan/notifikasi/profil dirapatkan ke kanan. */
		.farm {
			margin-left: auto;
		}
		.title {
			flex: 0 0 auto;
			margin-right: 8px;
			font-size: 18px;
		}
		.content {
			padding: 24px 24px 32px;
		}

		/* Menu samping dikecilkan: hanya ikon. Logo dipotong ke lambangnya saja (aset tidak diubah). */
		.sidebar,
		.main {
			transition:
				width 200ms cubic-bezier(0.16, 1, 0.3, 1),
				margin-left 200ms cubic-bezier(0.16, 1, 0.3, 1);
		}
		.sidebar {
			overflow-x: hidden;
		}
		.mini .sidebar {
			width: var(--size-sidebar-mini);
		}
		.mini .main {
			margin-left: var(--size-sidebar-mini);
		}
		.mini .brand {
			justify-content: center;
			padding: 0;
		}
		.mini .brand img {
			width: 36px;
			height: 36px;
			object-fit: cover;
			object-position: left center;
		}
		.mini .ver {
			padding: 12px 0;
			text-align: center;
		}
		.topbar .collapse-btn {
			display: grid;
			flex: 0 0 auto;
			margin-left: -12px;
			color: var(--color-text-secondary);
		}
		.topbar .collapse-btn:hover {
			color: var(--color-brand-700);
		}
	}
	@media (min-width: 1024px) and (prefers-reduced-motion: reduce) {
		.sidebar,
		.main {
			transition: none;
		}
	}
</style>
