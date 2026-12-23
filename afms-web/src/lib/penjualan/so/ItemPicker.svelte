<script lang="ts">
	import { untrack } from 'svelte';
	import { date, rupiah, weight } from '#lib/format/index';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { gramsToKgInput } from '../weighnote';
	import { newLine, type Line } from './so-form';

	// Kartu pemilih item bertab (DESIGN.md §9.2): Hewan Hidup · Tempel Eartag · Daging Potong · Karkas · Produk Cold Storage ·
	// Jasa Aqiqah & Pupuk · Paket · Lainnya. Daftar dimuat dari API lewat proxy (browser tidak memegang token), dengan pencarian
	// dan "Muat lagi" (paging kursor). Harga bawaan (💰) hanya ada bila server mengirimnya.
	let {
		priceBasis,
		excludeId,
		canMoney,
		inCart,
		onadd
	}: {
		priceBasis: string;
		/** Mode Ubah: ternak/karkas milik draft ini tetap tampil. */
		excludeId?: string;
		canMoney: boolean;
		/** `refId` yang sudah ada di keranjang (tidak boleh ganda). */
		inCart: (type: Line['type'], refId: string) => boolean;
		onadd: (l: Line) => void;
	} = $props();

	type Tab = 'livestock' | 'eartag' | 'meat' | 'carcass' | 'other' | 'service' | 'package' | 'custom';
	const TABS: { key: Tab; label: string }[] = [
		{ key: 'livestock', label: 'Hewan Hidup' },
		{ key: 'eartag', label: 'Tempel Eartag' },
		{ key: 'meat', label: 'Daging Potong' },
		{ key: 'carcass', label: 'Karkas' },
		{ key: 'other', label: 'Produk Cold Storage' },
		{ key: 'service', label: 'Jasa Aqiqah & Pupuk' },
		{ key: 'package', label: 'Paket' },
		{ key: 'custom', label: 'Lainnya' }
	];

	interface Row {
		id: string;
		title: string;
		sub: string;
		meta: string;
		price: number | null;
		unit: string;
		disabled: boolean;
		add: () => void;
	}

	let tab = $state<Tab>('livestock');
	let q = $state('');
	let pen = $state('');
	let pens = $state<{ id: string; label: string }[]>([]);
	let raw = $state<{ forTab: Tab | null; data: Record<string, unknown>[]; unit: Record<string, unknown>[]; next: string | null; total: number | null }>({ forTab: null, data: [], unit: [], next: null, total: null });
	let loading = $state(false);
	let loadError = $state<string | null>(null);
	let tick = 0;

	const SOURCE: Partial<Record<Tab, string>> = { livestock: 'livestock', meat: 'products', other: 'products', carcass: 'carcasses', service: 'services' };

	async function fetchJson(url: string) {
		const res = await fetch(url, { headers: { Accept: 'application/json' } });
		return (await res.json()) as { ok: boolean; message?: string; data?: Record<string, unknown>[]; unit_products?: Record<string, unknown>[]; page?: { next_cursor?: string | null; total?: number } };
	}

	function urlFor(cursor?: string): string | null {
		const src = SOURCE[tab];
		if (!src) return null;
		const p = new URLSearchParams({ limit: '20' });
		if (q.trim()) p.set('q', q.trim());
		if (tab === 'livestock') {
			if (pen) p.set('pen_id', pen);
			p.set('price_basis', priceBasis);
		}
		if (tab === 'meat') p.set('group', 'meat');
		if (tab === 'other') p.set('group', 'other');
		if ((tab === 'livestock' || tab === 'carcass') && excludeId) p.set('exclude_sales_order_id', excludeId);
		if (src === 'services') p.delete('limit');
		if (cursor) p.set('cursor', cursor);
		return `/sales-orders/form-api/lookup/${src}?${p}`;
	}

	async function load(more = false) {
		const url = urlFor(more ? (raw.next ?? undefined) : undefined);
		if (!url) return;
		const my = ++tick;
		const forTab = tab;
		loading = true;
		loadError = null;
		try {
			const j = await fetchJson(url);
			if (my !== tick) return;
			if (!j.ok) {
				loadError = j.message ?? 'Daftar tidak dapat dimuat.';
				return;
			}
			const data = j.data ?? [];
			raw = {
				forTab,
				data: more ? [...raw.data, ...data] : data,
				unit: more ? raw.unit : (j.unit_products ?? []),
				next: j.page?.next_cursor ?? null,
				total: j.page?.total ?? null
			};
		} catch {
			if (my === tick) loadError = 'Server tidak dapat dihubungi. Coba lagi beberapa saat lagi.';
		} finally {
			if (my === tick) loading = false;
		}
	}

	// Ganti tab / kata kunci / kandang → muat ulang (dengan jeda ketik).
	$effect(() => {
		const t = tab;
		void q;
		void pen;
		void priceBasis;
		if (!SOURCE[t]) return;
		const h = setTimeout(() => untrack(() => load(false)), 250);
		return () => clearTimeout(h);
	});

	$effect(() => {
		if (tab !== 'livestock' || pens.length) return;
		untrack(async () => {
			try {
				const res = await fetch('/sales-orders/form-api/lookup/pens?limit=100');
				const j = (await res.json()) as { ok: boolean; data?: { id: string; label: string }[] };
				if (j.ok) pens = j.data ?? [];
			} catch {
				/* filter kandang opsional */
			}
		});
	});

	const num = (v: unknown) => (typeof v === 'number' ? v : null);
	const str = (v: unknown) => (typeof v === 'string' ? v : '');

	const rows = $derived.by<Row[]>(() => {
		const out: Row[] = [];
		if (raw.forTab !== tab) return out; // hasil tab sebelumnya tidak dipakai
		if (tab === 'livestock') {
			for (const r of raw.data) {
				const id = str(r.livestock_id);
				out.push({
					id,
					title: str(r.eartag),
					sub: [r.category_name, r.breed_name, r.pen_name].map(str).filter(Boolean).join(' · '),
					meta: num(r.last_weight_g) ? `Bobot terakhir ${weight(num(r.last_weight_g)!)}` : '',
					price: num(r.default_price),
					unit: str(r.price_unit),
					disabled: inCart('livestock', id),
					add: () =>
						onadd(
							newLine('livestock', {
								refId: id,
								title: str(r.eartag),
								subtitle: [r.category_name, r.breed_name, r.pen_name].map(str).filter(Boolean).join(' · '),
								weightKg: gramsToKgInput(num(r.last_weight_g) ?? 0),
								lastWeightG: num(r.last_weight_g),
								unit: 'ekor',
								defaultPrice: num(r.default_price),
								priceUnit: str(r.price_unit)
							})
						)
				});
			}
		} else if (tab === 'meat' || tab === 'other') {
			for (const r of raw.data) {
				const id = str(r.stock_id);
				out.push({
					id,
					title: str(r.name),
					sub: `Stok ${str(r.stock_number)}${r.expires_on ? ` · kedaluwarsa ${date(str(r.expires_on))}` : ''}`,
					meta: `Tersedia ${weight(num(r.available_weight_g) ?? 0)}`,
					price: num(r.default_price),
					unit: str(r.price_unit),
					disabled: inCart('product_weight', id),
					add: () =>
						onadd(
							newLine('product_weight', {
								refId: id,
								title: str(r.name),
								subtitle: `Stok ${str(r.stock_number)}`,
								weightKg: gramsToKgInput(num(r.available_weight_g) ?? 0),
								availableWeightG: num(r.available_weight_g),
								unit: 'kg',
								defaultPrice: num(r.default_price),
								priceUnit: str(r.price_unit)
							})
						)
				});
			}
			if (tab === 'other') {
				for (const r of raw.unit) {
					const id = str(r.product_id);
					out.push({
						id: `u-${id}`,
						title: str(r.name),
						sub: 'Produk satuan',
						meta: `Tersedia ${str(r.available_qty)} ${str(r.unit)}`,
						price: num(r.default_price),
						unit: str(r.price_unit),
						disabled: inCart('product_unit', id),
						add: () =>
							onadd(
								newLine('product_unit', {
									refId: id,
									title: str(r.name),
									subtitle: 'Produk satuan',
									qty: '1',
									unit: str(r.unit),
									availableQty: str(r.available_qty),
									defaultPrice: num(r.default_price),
									priceUnit: str(r.price_unit)
								})
							)
					});
				}
			}
		} else if (tab === 'carcass') {
			for (const r of raw.data) {
				const id = str(r.carcass_id);
				out.push({
					id,
					title: str(r.number),
					sub: [r.eartag, r.status === 'stored' ? 'Tersimpan' : 'Fresh'].map(str).filter(Boolean).join(' · '),
					meta: `Berat ${weight(num(r.weight_g) ?? 0)}`,
					price: num(r.default_price),
					unit: str(r.price_unit),
					disabled: inCart('carcass', id),
					add: () =>
						onadd(
							newLine('carcass', {
								refId: id,
								title: str(r.number),
								subtitle: str(r.eartag),
								lockedWeightG: num(r.weight_g),
								unit: 'kg',
								defaultPrice: num(r.default_price),
								priceUnit: str(r.price_unit)
							})
						)
				});
			}
		} else if (tab === 'service') {
			for (const r of raw.data) {
				const id = str(r.service_id);
				out.push({
					id,
					title: str(r.name),
					sub: `Satuan ${str(r.unit)}`,
					meta: '',
					price: num(r.default_price),
					unit: str(r.unit),
					disabled: false,
					add: () => onadd(newLine('service', { refId: id, title: str(r.name), subtitle: '', qty: '1', unit: str(r.unit), defaultPrice: num(r.default_price), priceUnit: str(r.unit) }))
				});
			}
		}
		return out;
	});

	// ----- Tempel Eartag -----
	let pasted = $state('');
	let pasteBusy = $state(false);
	let pasteResult = $state<string[]>([]);

	async function addPasted() {
		const tags = [...new Set(pasted.split(/[\s,;]+/).map((t) => t.trim()).filter(Boolean))];
		if (!tags.length) return;
		pasteBusy = true;
		const notes: string[] = [];
		const left: string[] = [];
		for (const t of tags) {
			try {
				const p = new URLSearchParams({ q: t, limit: '5', price_basis: priceBasis });
				if (excludeId) p.set('exclude_sales_order_id', excludeId);
				const j = await fetchJson(`/sales-orders/form-api/lookup/livestock?${p}`);
				const hit = (j.data ?? []).find((r) => str(r.eartag).toLowerCase() === t.toLowerCase());
				if (!hit) {
					notes.push(`${t}: tidak ditemukan atau sudah ada di sales order lain.`);
					left.push(t);
				} else if (inCart('livestock', str(hit.livestock_id))) {
					notes.push(`${t}: sudah ada di keranjang.`);
				} else {
					onadd(
						newLine('livestock', {
							refId: str(hit.livestock_id),
							title: str(hit.eartag),
							subtitle: [hit.category_name, hit.breed_name, hit.pen_name].map(str).filter(Boolean).join(' · '),
							weightKg: gramsToKgInput(num(hit.last_weight_g) ?? 0),
							lastWeightG: num(hit.last_weight_g),
							unit: 'ekor',
							defaultPrice: num(hit.default_price),
							priceUnit: str(hit.price_unit)
						})
					);
				}
			} catch {
				notes.push(`${t}: server tidak dapat dihubungi.`);
				left.push(t);
			}
		}
		pasted = left.join('\n');
		pasteResult = notes;
		pasteBusy = false;
	}

	// ----- Paket / Lainnya -----
	let cDesc = $state('');
	let cQty = $state('1');
	let cUnit = $state('');
	let cPrice = $state('');
	let cErr = $state<string | null>(null);

	$effect(() => {
		// Satuan bawaan per tab: Paket → "paket"; Lainnya → kosong (server memakai "paket").
		const t = tab;
		untrack(() => {
			if (t === 'package') cUnit = 'paket';
			else if (t === 'custom') cUnit = '';
		});
	});

	function addCustom() {
		if (cDesc.trim() === '') {
			cErr = 'Deskripsi wajib diisi.';
			return;
		}
		cErr = null;
		onadd(newLine('custom', { description: cDesc.trim(), title: cDesc.trim(), qty: cQty || '1', unit: cUnit.trim(), unitPrice: canMoney ? cPrice : '' }));
		cDesc = '';
		cQty = '1';
		cPrice = '';
	}

	const hasList = $derived(!!SOURCE[tab]);
	const searchable = $derived(tab === 'livestock' || tab === 'meat' || tab === 'other' || tab === 'carcass');
</script>

<Card>
	<h2 class="sec">Tambah Item</h2>
	<div class="tabs" role="tablist" aria-label="Tambah item dari">
		{#each TABS as t (t.key)}
			<button type="button" role="tab" id="tab-{t.key}" aria-selected={tab === t.key} aria-controls="tabpanel" class:on={tab === t.key} onclick={() => (tab = t.key)}>{t.label}</button>
		{/each}
	</div>

	<div id="tabpanel" role="tabpanel" aria-labelledby="tab-{tab}" class="panel">
		{#if searchable}
			<div class="tools">
				<input type="search" bind:value={q} placeholder={tab === 'livestock' ? 'Cari eartag…' : tab === 'carcass' ? 'Cari nomor karkas atau eartag…' : 'Cari nama produk atau nomor stok…'} aria-label="Cari" />
				{#if tab === 'livestock' && pens.length}
					<select bind:value={pen} aria-label="Kandang">
						<option value="">Semua kandang</option>
						{#each pens as p (p.id)}<option value={p.id}>{p.label}</option>{/each}
					</select>
				{/if}
			</div>
		{/if}

		{#if hasList}
			{#if loadError}
				<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{loadError} <button type="button" class="link" onclick={() => load(false)}>Coba lagi</button></span></p>
			{:else if (loading || raw.forTab !== tab) && rows.length === 0}
				<p class="muted" role="status" aria-live="polite">Memuat…</p>
			{:else if rows.length === 0}
				<!-- TODO(design): teks kosong pemilih item belum ada di DESIGN.md -->
				<p class="muted" role="status">{tab === 'service'
						? 'Belum ada jasa. Nama, satuan, dan harganya diatur di Pengaturan → Master Data → Jasa Aqiqah & Pupuk.'
						: q.trim() || pen
							? 'Tidak ada item yang cocok dengan pencarian.'
							: 'Belum ada item yang dapat ditambahkan.'}</p>
			{:else}
				<ul class="list" class:dim={loading}>
					{#each rows as r, i (r.id + i)}
						<li>
							<div class="main">
								<strong>{r.title}</strong>
								{#if r.sub}<span class="muted">{r.sub}</span>{/if}
								{#if r.meta}<span class="muted">{r.meta}</span>{/if}
							</div>
							{#if canMoney && r.price !== null}<span class="price">{rupiah(r.price)} / {r.unit}</span>{/if}
							<Button variant="secondary" onclick={r.add} disabled={r.disabled}>{r.disabled ? 'Sudah ditambahkan' : 'Tambah'}</Button>
						</li>
					{/each}
				</ul>
				{#if raw.total !== null}<p class="muted foot">{rows.length} dari {raw.total}</p>{/if}
				{#if raw.next}<Button variant="ghost" onclick={() => load(true)} busy={loading}>Muat lagi</Button>{/if}
			{/if}
		{:else if tab === 'eartag'}
			<label for="pasted">Tempel eartag (pisahkan dengan spasi, koma, atau baris baru)</label>
			<textarea id="pasted" rows="3" bind:value={pasted} placeholder="Contoh: DMB-0142 DMB-0143"></textarea>
			<div><Button variant="secondary" onclick={addPasted} busy={pasteBusy}>Tambahkan ke Keranjang</Button></div>
			{#if pasteResult.length}
				<ul class="notes" role="status">
					{#each pasteResult as n (n)}<li>{n}</li>{/each}
				</ul>
			{/if}
		{:else}
			<div class="custom">
				<div class="f wide">
					<label for="c-desc">Deskripsi</label>
					<input id="c-desc" bind:value={cDesc} maxlength="80" autocomplete="off" aria-invalid={cErr ? 'true' : undefined} aria-describedby={cErr ? 'c-desc-e' : undefined} />
					{#if cErr}<p class="err" id="c-desc-e" role="alert"><Icon name="circle-alert" size={16} /> {cErr}</p>{/if}
				</div>
				<div class="f">
					<label for="c-qty">Jumlah</label>
					<input id="c-qty" bind:value={cQty} inputmode="decimal" autocomplete="off" />
				</div>
				<div class="f">
					<label for="c-unit">Satuan</label>
					<input id="c-unit" bind:value={cUnit} maxlength="20" autocomplete="off" placeholder="paket" />
				</div>
				{#if canMoney}
					<div class="f">
						<label for="c-price">Harga (Rp)</label>
						<input id="c-price" bind:value={cPrice} inputmode="numeric" autocomplete="off" />
					</div>
				{/if}
				<div class="f"><Button variant="secondary" onclick={addCustom}>Tambahkan ke Keranjang</Button></div>
			</div>
		{/if}
	</div>
</Card>

<style>
	.sec {
		margin: 0 0 12px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.tabs {
		display: flex;
		gap: 4px;
		overflow-x: auto;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.tabs button {
		flex: none;
		min-height: 44px;
		padding: 0 12px;
		border: 0;
		border-bottom: 2px solid transparent;
		background: transparent;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
		cursor: pointer;
	}
	.tabs button.on {
		color: var(--color-brand-700);
		border-bottom-color: var(--color-brand-700);
	}
	.panel {
		display: grid;
		gap: 12px;
		padding-top: 16px;
	}
	.tools {
		display: grid;
		gap: 8px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.tools {
			grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		}
	}
	input,
	select,
	textarea {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text);
		width: 100%;
		min-width: 0;
	}
	textarea {
		padding: 10px;
		resize: vertical;
	}
	label {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		max-height: 360px;
		overflow-y: auto;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
	}
	.list.dim {
		opacity: 0.6;
	}
	.list li {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 12px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.list li:last-child {
		border-bottom: 0;
	}
	.main {
		flex: 1;
		min-width: 0;
		display: grid;
		gap: 2px;
	}
	.price {
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.muted {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.foot {
		text-align: right;
	}
	.link {
		border: 0;
		background: none;
		padding: 0;
		color: var(--color-brand-700);
		text-decoration: underline;
		cursor: pointer;
		font: inherit;
	}
	.notes {
		margin: 0;
		padding-left: 18px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.custom {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		align-items: end;
	}
	.f {
		display: grid;
		gap: 4px;
		align-content: start;
	}
	.wide {
		grid-column: 1 / -1;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	input[aria-invalid='true'] {
		border: 2px solid var(--color-danger);
	}
	@media (max-width: 560px) {
		.list li {
			flex-wrap: wrap;
		}
	}
</style>
