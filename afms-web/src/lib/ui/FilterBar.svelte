<script lang="ts">
	import type { Snippet } from 'svelte';
	import Icon from './Icon.svelte';

	// Baris filter ringkas untuk semua daftar: hanya [Cari] [Filter lanjutan] [Reset]. Semua saringan lain tetap lengkap,
	// tetapi dipindah ke popup (<dialog> di DALAM form, jadi nilainya ikut terkirim walau popup tertutup).
	// GET biasa: kursor halaman otomatis hilang karena tidak ikut dikirim.
	// TODO(design): pola popup "Filter lanjutan" belum ada di DESIGN.md (permintaan pemilik, Des 2026).
	let {
		q = '',
		search = true,
		placeholder = 'Cari…',
		activeCount = 0,
		resetHref,
		hiddenFields = {},
		layout = 'page',
		action,
		children
	}: {
		q?: string;
		/** false = tanpa kotak cari (endpoint tanpa `q`). */
		search?: boolean;
		placeholder?: string;
		/** Jumlah saringan lanjutan aktif (lencana tombol Filter lanjutan). */
		activeCount?: number;
		/** Tautan Reset (path tanpa query, atau dengan parameter yang harus tetap, mis. periode). */
		resetHref: string;
		/** Parameter tetap yang ikut terkirim (mis. tab/periode aktif). */
		hiddenFields?: Record<string, string>;
		/** page = di atas daftar; inset = di dalam Card (padding + garis bawah); tight = jarak bawah kecil. */
		layout?: 'page' | 'inset' | 'tight';
		/** URL tujuan form (bawaan: halaman ini). */
		action?: string;
		/** Saringan lanjutan: <label><span>…</span><select name=…>…</select></label>. */
		children?: Snippet;
	} = $props();

	const uid = $props.id();
	let dlg = $state<HTMLDialogElement>();
	let body = $state<HTMLDivElement>();
	type Ctl = HTMLInputElement | HTMLSelectElement | HTMLTextAreaElement;
	let snapshot: [Ctl, string, boolean][] = [];

	function openDialog() {
		// Simpan nilai saat popup dibuka: Batal / ✕ / Esc mengembalikannya (perubahan belum diterapkan).
		snapshot = [...(body?.querySelectorAll<Ctl>('input, select, textarea') ?? [])].map((el) => [el, el.value, 'checked' in el ? el.checked : false]);
		dlg?.showModal();
	}
	function revert() {
		for (const [el, value, checked] of snapshot) {
			if (el instanceof HTMLInputElement && (el.type === 'checkbox' || el.type === 'radio')) el.checked = checked;
			else el.value = value;
			// Beri tahu bind:value / state halaman.
			el.dispatchEvent(new Event('input', { bubbles: true }));
			el.dispatchEvent(new Event('change', { bubbles: true }));
		}
	}
	function cancel() {
		revert();
		dlg?.close();
	}
</script>

<!-- Tutup popup saat dikirim: navigasi SvelteKit memakai ulang komponen, jadi dialog tidak tertutup sendiri. -->
<form class="fb {layout}" method="GET" role="search" {action} onsubmit={() => dlg?.close()}>
	{#each Object.entries(hiddenFields) as [k, v] (k)}<input type="hidden" name={k} value={v} />{/each}
	{#if search}
		<div class="q">
			<input type="search" name="q" value={q} {placeholder} aria-label="Cari" />
			<!-- Tombol kirim pertama di form = tombol bawaan Enter; ikon kaca pembesar sekaligus tombol Cari. -->
			<button type="submit" class="q-go" aria-label="Cari"><Icon name="search" size={18} /></button>
		</div>
	{/if}
	{#if children}
		<button type="button" class="adv-btn" class:on={activeCount > 0} aria-haspopup="dialog" aria-controls="{uid}-dlg" onclick={openDialog}>
			<Icon name="sliders-horizontal" size={18} />
			<span>Filter lanjutan</span>
			{#if activeCount > 0}<span class="badge" aria-label="{activeCount} saringan aktif">{activeCount}</span>{/if}
		</button>
	{/if}
	<a href={resetHref} class="reset"><Icon name="rotate-ccw" size={16} /><span>Reset</span></a>

	{#if children}
		<dialog id="{uid}-dlg" bind:this={dlg} aria-labelledby="{uid}-t" oncancel={revert}>
			<header>
				<h2 id="{uid}-t">Filter lanjutan</h2>
				<button type="button" class="x" aria-label="Tutup" onclick={cancel}><Icon name="x" size={20} /></button>
			</header>
			<div class="adv" bind:this={body}>{@render children()}</div>
			<footer>
				<a href={resetHref} class="reset">Reset</a>
				<span class="grow"></span>
				<button type="button" class="ghost" onclick={cancel}>Batal</button>
				<button type="submit" class="go">Terapkan</button>
			</footer>
		</dialog>
	{/if}
</form>

<style>
	.fb {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 12px;
	}
	.fb.page {
		margin-bottom: 16px;
	}
	.fb.inset {
		padding: 16px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.fb.tight {
		margin-bottom: 4px;
	}
	.q {
		flex: 1 1 240px;
		display: flex;
		align-items: center;
		min-height: var(--size-control);
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
	}
	.q:focus-within {
		outline: 2px solid var(--color-brand-600);
		border-color: var(--color-brand-600);
	}
	.q input {
		flex: 1;
		min-width: 0;
		height: calc(var(--size-control) - 2px);
		padding: 0 4px 0 12px;
		border: 0;
		background: transparent;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text);
	}
	.q input:focus {
		outline: none;
	}
	.q-go {
		display: grid;
		place-items: center;
		flex: none;
		width: 44px;
		height: calc(var(--size-control) - 2px);
		border: 0;
		background: transparent;
		color: var(--color-text-secondary);
		cursor: pointer;
	}
	.q-go:hover {
		color: var(--color-brand-700);
	}
	.adv-btn {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: var(--size-control);
		padding: 0 14px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text-strong);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.adv-btn:hover,
	.adv-btn.on {
		border-color: var(--color-brand-600);
		color: var(--color-brand-700);
	}
	.badge {
		min-width: 20px;
		padding: 0 6px;
		border-radius: 10px;
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 700 12px/20px var(--font-sans);
		text-align: center;
	}
	.reset {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 44px;
		padding: 0 4px;
		color: var(--color-brand-700);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
	.reset:hover {
		text-decoration: underline;
	}

	/* Popup: jangan menyetel `display` pada dialog tertutup (lihat dialog-css.test.ts). */
	dialog {
		width: min(560px, calc(100vw - 32px));
		max-height: calc(100vh - 32px);
		padding: 0;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
		overflow: auto;
	}
	dialog::backdrop {
		background: rgb(0 0 0 / 0.4);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		padding: 12px 12px 4px 20px;
	}
	h2 {
		margin: 0;
		font: 600 18px/28px var(--font-sans);
	}
	.x {
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		border: 0;
		background: transparent;
		color: var(--color-text-secondary);
		cursor: pointer;
	}
	.adv {
		display: grid;
		gap: 14px;
		grid-template-columns: minmax(0, 1fr);
		padding: 8px 20px 16px;
	}
	@media (min-width: 560px) {
		.adv {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	.adv :global(label) {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.adv :global(label.check) {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: var(--size-control);
		grid-column: 1 / -1;
	}
	.adv :global(select),
	.adv :global(input:not([type='checkbox']):not([type='radio'])) {
		width: 100%;
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
	}
	.adv :global(input[type='checkbox']) {
		width: 20px;
		height: 20px;
	}
	footer {
		position: sticky;
		bottom: 0;
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 8px;
		padding: 12px 20px;
		border-top: var(--border-width) solid var(--color-border);
		background: var(--color-surface);
	}
	.grow {
		flex: 1;
	}
	.ghost,
	.go {
		min-height: var(--size-control);
		padding: 0 16px;
		border-radius: var(--radius-control);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.ghost {
		border: var(--border-width) solid var(--color-input-border);
		background: var(--color-surface);
		color: var(--color-text-strong);
	}
	.go {
		border: 0;
		background: var(--gradient-primary);
		color: var(--color-on-brand);
	}
	.go:hover {
		background: var(--gradient-primary-hover);
	}
</style>
