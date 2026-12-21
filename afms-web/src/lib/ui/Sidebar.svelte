<script lang="ts">
	import { firstHref, isActive, type NavGroup } from '#lib/nav';
	import Icon from './Icon.svelte';

	let {
		groups,
		path,
		onnavigate,
		mini = false
	}: {
		groups: NavGroup[];
		path: string;
		onnavigate?: () => void;
		/** Menu samping dikecilkan: hanya kotak ikon; judul & submenu muncul di panel melayang di sebelah kanan. */
		mini?: boolean;
	} = $props();

	const groupActive = (g: NavGroup) => (g.href ? isActive(g.href, path) : (g.items ?? []).some((i) => isActive(i.href, path)));

	// --- Mode mini: panel melayang (flyout) per grup ---
	let openId = $state<string | null>(null);
	let anchorTop = $state(0);
	let closeTimer: ReturnType<typeof setTimeout> | undefined;

	function show(id: string, li: HTMLElement) {
		clearTimeout(closeTimer);
		anchorTop = li.getBoundingClientRect().top;
		openId = id;
	}
	// Jeda singkat agar kursor bisa menyeberang dari ikon ke panel tanpa panel tertutup.
	function hideSoon() {
		clearTimeout(closeTimer);
		closeTimer = setTimeout(() => (openId = null), 160);
	}
	function hideNow() {
		clearTimeout(closeTimer);
		openId = null;
	}
	function onFocusOut(e: FocusEvent) {
		const li = e.currentTarget as HTMLElement;
		if (!li.contains(e.relatedTarget as Node | null)) hideNow();
	}
	function onKeydown(e: KeyboardEvent) {
		if (e.key !== 'Escape' || !openId) return;
		const li = e.currentTarget as HTMLElement;
		hideNow();
		li.querySelector<HTMLElement>('.trigger')?.focus();
	}
	function toggle(id: string, e: MouseEvent) {
		const li = (e.currentTarget as HTMLElement).closest('li') as HTMLElement;
		if (openId === id) hideNow();
		else show(id, li);
	}
	function go() {
		hideNow();
		onnavigate?.();
	}
	/** Panel sejajar ikonnya, tetapi tidak melewati tepi bawah jendela. */
	function place(node: HTMLElement, top: number) {
		const apply = (t: number) => {
			const max = window.innerHeight - node.offsetHeight - 8;
			node.style.top = `${Math.max(8, Math.min(t, max))}px`;
		};
		apply(top);
		return { update: apply };
	}
</script>

<nav aria-label="Menu utama" class:mini>
	<ul>
		{#each groups as g (g.id)}
			{#if mini}
				<!-- Pendengar di <li> hanya mendelegasikan hover/fokus/Escape dari tombol & tautan di dalamnya (yang interaktif). -->
				<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
				<li
					onmouseenter={(e) => show(g.id, e.currentTarget)}
					onmouseleave={hideSoon}
					onfocusin={(e) => show(g.id, e.currentTarget)}
					onfocusout={onFocusOut}
					onkeydown={onKeydown}
				>
					{#if g.items}
						<button
							type="button"
							class="top trigger"
							class:active={groupActive(g)}
							aria-label={g.title}
							aria-expanded={openId === g.id}
							aria-controls="fly-{g.id}"
							onclick={(e) => toggle(g.id, e)}
						>
							<span class="ico"><Icon name={g.icon} size={18} /></span>
						</button>
						{#if openId === g.id}
							<div class="fly" id="fly-{g.id}" use:place={anchorTop}>
								<p class="fly-title">{g.title}</p>
								<ul>
									{#each g.items as it (it.href)}
										<li>
											<a href={it.href} class:current={isActive(it.href, path)} aria-current={isActive(it.href, path) ? 'page' : undefined} onclick={go}>{it.title}</a>
										</li>
									{/each}
								</ul>
							</div>
						{/if}
					{:else}
						<a class="top trigger" class:active={groupActive(g)} href={firstHref(g)} aria-label={g.title} aria-current={groupActive(g) ? 'page' : undefined} onclick={go}>
							<span class="ico"><Icon name={g.icon} size={18} /></span>
						</a>
						{#if openId === g.id}
							<div class="fly tip" aria-hidden="true" use:place={anchorTop}>{g.title}</div>
						{/if}
					{/if}
				</li>
			{:else}
				<li>
					{#if g.items}
						<details open={groupActive(g)}>
							<summary class:active={groupActive(g)}>
								<span class="ico"><Icon name={g.icon} size={18} /></span>
								<span class="t">{g.title}</span>
								<span class="chev"><Icon name="chevron-down" size={16} /></span>
							</summary>
							<ul class="sub">
								{#each g.items as it (it.href)}
									<li>
										<a href={it.href} class:current={isActive(it.href, path)} aria-current={isActive(it.href, path) ? 'page' : undefined} onclick={onnavigate}>{it.title}</a>
									</li>
								{/each}
							</ul>
						</details>
					{:else}
						<a class="top" class:active={groupActive(g)} href={firstHref(g)} aria-current={groupActive(g) ? 'page' : undefined} onclick={onnavigate}>
							<span class="ico"><Icon name={g.icon} size={18} /></span>
							<span class="t">{g.title}</span>
						</a>
					{/if}
				</li>
			{/if}
		{/each}
	</ul>
</nav>

<style>
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
	}
	nav > ul {
		display: grid;
		gap: 2px;
	}
	summary,
	.top {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 44px;
		padding: 0 10px;
		border-radius: var(--radius-control);
		font: 600 14px/20px var(--font-sans);
		color: var(--color-text);
		text-decoration: none;
		cursor: pointer;
		list-style: none;
		transition: background-color 150ms ease-out;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	/* Kotak ikon: gradasi lembut; menu aktif = gradasi brand penuh + ikon putih. */
	.ico {
		display: inline-grid;
		flex: 0 0 auto;
		place-items: center;
		width: 30px;
		height: 30px;
		border-radius: var(--radius-control);
		background: var(--gradient-icon-soft);
		color: var(--color-brand-700);
	}
	summary.active .ico,
	.top.active .ico {
		background: var(--gradient-primary);
		color: var(--color-on-brand);
	}
	summary:hover,
	.top:hover,
	.sub a:hover,
	.fly a:hover {
		background: var(--gradient-hover-soft);
	}
	summary.active,
	.top.active {
		color: var(--color-brand-700);
	}
	.t {
		flex: 1;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.chev {
		display: inline-flex;
		color: var(--color-text-secondary);
		transition: transform 0.15s;
	}
	details[open] .chev {
		transform: rotate(180deg);
	}
	.sub {
		display: grid;
		gap: 1px;
		padding: 2px 0 6px 40px;
	}
	.sub a,
	.fly a {
		display: block;
		padding: 8px 12px;
		border-radius: var(--radius-control);
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.sub a.current,
	.fly a.current,
	.top.active {
		background: var(--gradient-accent-soft);
		color: var(--color-brand-700);
		font-weight: 600;
	}
	summary:focus-visible,
	.top:focus-visible,
	.sub a:focus-visible,
	.fly a:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
	}

	/* --- Mode mini: hanya ikon, rata tengah --- */
	.mini .top {
		justify-content: center;
		width: 100%;
		padding: 0;
		border: 0;
		background: transparent;
	}
	.mini .top.active {
		background: var(--gradient-accent-soft);
	}
	.mini .top:hover {
		background: var(--gradient-hover-soft);
	}
	/* Panel melayang: fixed agar tidak terpotong area gulir menu; sisi kiri menempel ke tepi menu mini. */
	.fly {
		position: fixed;
		left: calc(var(--size-sidebar-mini) - 4px);
		z-index: 40;
		min-width: 200px;
		max-width: 280px;
		max-height: calc(100vh - 16px);
		overflow-y: auto;
		padding: 6px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
		animation: fly-in 140ms cubic-bezier(0.16, 1, 0.3, 1);
	}
	.fly-title {
		margin: 0 0 4px;
		padding: 6px 12px 8px;
		font: 700 13px/18px var(--font-sans);
		color: var(--color-brand-700);
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.fly.tip {
		min-width: 0;
		padding: 8px 12px;
		font: 600 13px/18px var(--font-sans);
		color: var(--color-text);
		white-space: nowrap;
		pointer-events: none;
	}
	@keyframes fly-in {
		from {
			opacity: 0;
			transform: translateX(-4px);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		summary,
		.top,
		.chev {
			transition: none;
		}
		.fly {
			animation: none;
		}
	}
</style>
