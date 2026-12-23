<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick, untrack } from 'svelte';
	import { rupiah, weight } from '#lib/format/index';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import { createFeeFocus } from '../feeFocus';
	import FeeWarning from '../FeeWarning.svelte';
	import { EXTRA_COST_KIND, FEE_KINDS, isLowFee, LOW_FEE_CODE, lowFeeMessage } from '../fees';
	import { PRICE_BASIS, qtyText } from '../labels';
	import type { SalesOrderDetail } from '../types';
	import ItemPicker from './ItemPicker.svelte';
	import {
		buildBody,
		emptyExtraCosts,
		emptyHeader,
		lineFromDetail,
		lineMessages,
		mapFieldErrors,
		parseMoney,
		type ExtraCostsValues,
		type FieldError,
		type HeaderValues,
		type Line,
		type MappedErrors
	} from './so-form';

	// Formulir Buat/Ubah Sales Order (AFMS-505, DESIGN.md §9.2): Informasi Utama · pemilih item bertab · keranjang · biaya ·
	// tombol Submit Sales Order / Simpan & Ajukan / Simpan sebagai Draft / Batal. Angka (total, bobot, peringatan) SELALU dari
	// POST /v1/sales-orders/preview; klien tidak menghitung. Validasi saat simpan: semua galat dari server tampil sekaligus.
	let {
		mode,
		today = '',
		order,
		canMoney,
		initialCustomer = null,
		idem,
		result
	}: {
		mode: 'create' | 'edit';
		today?: string;
		order?: SalesOrderDetail;
		canMoney: boolean;
		initialCustomer?: { id: string; label: string } | null;
		idem: string;
		result?: { message?: string; code?: string; fields?: FieldError[]; version?: number } | null;
	} = $props();

	/* svelte-ignore state_referenced_locally */
	const o = order;
	function initHeader(): HeaderValues {
		if (!o) {
			const h = emptyHeader(today);
			if (initialCustomer) {
				h.customer_id = initialCustomer.id;
				h.customer_label = initialCustomer.label;
			}
			return h;
		}
		return {
			customer_id: o.customer.id ?? '',
			customer_label: o.customer.name ?? '',
			order_date: o.order_date,
			customer_po: o.customer_po ?? '',
			price_basis: o.price_basis || 'per_kg',
			base_price: canMoney && typeof o.base_price === 'number' ? String(o.base_price) : '',
			note: o.note ?? ''
		};
	}
	function initExtra(): ExtraCostsValues {
		const x = emptyExtraCosts();
		for (const c of o?.extra_costs ?? []) {
			const amt = c.amount === undefined ? '' : String(c.amount);
			if (c.kind === 'shipping') {
				x.shipping_amount = amt;
				x.shipping_note = c.note ?? '';
			} else if (c.kind === 'chiller') x.chiller_amount = amt;
			else if (c.kind === 'driver') x.driver_amount = amt;
			else if (c.kind === 'driver_overtime') x.driver_overtime_amount = amt;
			else if (c.kind === 'other') {
				x.other_amount = amt;
				x.other_note = c.note ?? '';
			}
		}
		return x;
	}

	let header = $state<HeaderValues>(initHeader());
	let lines = $state<Line[]>((o?.items ?? []).map((i) => lineFromDetail(i, canMoney)).filter((l): l is Line => l !== null));
	let extra = $state<ExtraCostsValues>(initExtra());
	let version = $state(o?.version);

	const body = $derived(buildBody({ header, lines, extra, canMoney }));
	const payload = $derived(JSON.stringify(body));

	// ---------- galat dari server ----------
	let errs = $state<MappedErrors>({ top: {}, lines: {} });
	let banner = $state<string | null>(null);
	$effect(() => {
		if (!result) return;
		const r = result;
		untrack(() => {
			errs = mapFieldErrors(r.fields ?? []);
			banner = r.message ?? null;
			if (typeof r.version === 'number') version = r.version;
		});
	});
	const KNOWN_TOP = ['customer_id', 'order_date', 'customer_po', 'price_basis', 'base_price', 'note', 'items', 'extra_costs.shipping_amount', 'extra_costs.chiller_amount', 'extra_costs.driver_amount', 'extra_costs.driver_overtime_amount', 'extra_costs.other_amount', 'extra_costs.shipping_note', 'extra_costs.other_note'];
	const loose = $derived(Object.entries(errs.top).filter(([k]) => !KNOWN_TOP.includes(k)).map(([, m]) => m));
	const topErr = (k: string) => errs.top[k];

	// Biaya pengiriman & chiller opsional: dilipat, terbuka sendiri bila sudah berisi atau ada galat
	// (field galat harus terlihat agar fokus ke galat pertama berhasil).
	let extraOpen = $state(Object.values(extra).some((v) => String(v ?? '').trim() !== ''));
	const feeFocus = createFeeFocus();
	const extraErr = $derived(Object.keys(errs.top).some((k) => k.startsWith('extra_costs.')));
	$effect(() => {
		if (extraErr) extraOpen = true;
	});

	// ---------- pratinjau (server) ----------
	interface Preview {
		total_qty: string;
		qty_unit: string | null;
		total_weight_g: number;
		item_count: number;
		items: { index: number; unit?: string; unit_price?: number; subtotal_amount?: number; price_source?: string }[];
		subtotal_amount?: number;
		extra_cost_total_amount?: number;
		total_amount?: number;
	}
	let preview = $state<Preview | null>(null);
	/** Satuan & harga bawaan jasa di Master Data saat ini per `service_id` (dari pratinjau); draft lama bisa masih memakai yang sebelumnya. */
	let serviceNow = $state<Record<string, { unit: string; price?: number }>>({});
	const unitOf = (l: Line) => (l.type === 'service' ? serviceNow[l.refId]?.unit : undefined) ?? l.unit;
	const priceUnitOf = (l: Line) => (l.type === 'service' ? unitOf(l) : l.priceUnit);
	// TODO(design): teks pemberitahuan jasa yang berubah belum ada di DESIGN.md
	function serviceNotice(l: Line): string | null {
		if (l.type !== 'service') return null;
		if (unitOf(l) !== l.unit) return `Satuan jasa ini sudah diganti dari ${l.unit} menjadi ${unitOf(l)}. Periksa lagi jumlah dan harganya sebelum menyimpan.`;
		const price = serviceNow[l.refId]?.price;
		if (l.savedPrice === null || price === undefined || price === l.savedPrice || l.unitPrice.trim() !== '') return null;
		return `Harga bawaan jasa ini sudah berubah dari ${rupiah(l.savedPrice)} menjadi ${rupiah(price)}. Bila disimpan, order memakai harga baru.`;
	}
	let warnings = $state<{ code?: string; message?: string }[]>([]);
	let previewNote = $state<string | null>(null);
	let previewBusy = $state(false);
	let ptick = 0;

	$effect(() => {
		const p = payload;
		const n = lines.length;
		if (n === 0) {
			preview = null;
			warnings = [];
			previewNote = null;
			return;
		}
		const h = setTimeout(() => untrack(() => runPreview(p)), 400);
		return () => clearTimeout(h);
	});

	async function runPreview(p: string): Promise<boolean> {
		const my = ++ptick;
		previewBusy = true;
		try {
			const res = await fetch(`/sales-orders/form-api/preview${o?.id ? `?exclude_sales_order_id=${o.id}` : ''}`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: p });
			const j = (await res.json()) as { ok: boolean; data?: Preview; warnings?: { code?: string; message?: string }[]; message?: string; fields?: FieldError[] };
			if (my !== ptick) return false;
			if (j.ok && j.data) {
				preview = j.data;
				const sent = (JSON.parse(p) as { items?: { service_id?: string }[] }).items ?? [];
				for (const it of j.data.items) {
					const sid = sent[it.index]?.service_id;
					if (sid && it.unit) serviceNow[sid] = { unit: it.unit, price: it.price_source === 'default' ? it.unit_price : serviceNow[sid]?.price };
				}
				warnings = j.warnings ?? [];
				previewNote = null;
				return true;
			}
			// Alasan dari server (pesan field bila ada); total baru tampil setelah isian benar.
			const why = [...new Set((j.fields ?? []).map((f) => f.message))];
			preview = null;
			warnings = []; // peringatan lama milik isian sebelumnya
			previewNote = why.length ? why.join(' ') : (j.message ?? 'Pratinjau belum dapat dihitung.');
		} catch {
			if (my === ptick) {
				warnings = [];
				previewNote = 'Server tidak dapat dihubungi. Coba lagi beberapa saat lagi.';
			}
		} finally {
			if (my === ptick) previewBusy = false;
		}
		return false;
	}

	// ---------- pelanggan ----------
	// svelte-ignore state_referenced_locally -- hanya nilai awal: pemilih customer terbuka bila belum ada customer terpilih
	let custOpen = $state(!(initialCustomer || o));
	let custQ = $state('');
	let custRows = $state<{ id: string; label: string; sublabel?: string; disabled?: boolean }[]>([]);
	let custLoading = $state(false);
	let custErr = $state<string | null>(null);
	let ctick = 0;

	$effect(() => {
		if (!custOpen) return;
		const q = custQ;
		const h = setTimeout(
			() =>
				untrack(async () => {
					const my = ++ctick;
					custLoading = true;
					custErr = null;
					try {
						const p = new URLSearchParams({ limit: '20' });
						if (q.trim()) p.set('q', q.trim());
						const res = await fetch(`/sales-orders/form-api/lookup/customers?${p}`);
						const j = (await res.json()) as { ok: boolean; data?: typeof custRows; message?: string };
						if (my !== ctick) return;
						if (j.ok) custRows = j.data ?? [];
						else custErr = j.message ?? 'Daftar customer tidak dapat dimuat.';
					} catch {
						if (my === ctick) custErr = 'Server tidak dapat dihubungi. Coba lagi beberapa saat lagi.';
					} finally {
						if (my === ctick) custLoading = false;
					}
				}),
			250
		);
		return () => clearTimeout(h);
	});

	function pickCustomer(c: { id: string; label: string }) {
		header.customer_id = c.id;
		header.customer_label = c.label;
		custOpen = false;
		delete errs.top.customer_id;
	}

	// ---------- keranjang ----------
	const inCart = (type: Line['type'], refId: string) => lines.some((l) => l.type === type && l.refId === refId);
	function addLine(l: Line) {
		lines.push(l);
		errs.lines = {};
		delete errs.top.items;
	}
	function removeLine(i: number) {
		lines.splice(i, 1);
		errs.lines = {};
	}

	const lineErr = (i: number, ...keys: string[]) => keys.map((k) => errs.lines[i]?.[k]).find(Boolean);

	// ---------- kirim ----------
	let busy = $state(false);
	/* svelte-ignore state_referenced_locally */
	let key = $state(idem);
	let lastSig: string | null = null;
	let dlg = $state<HTMLDialogElement>();
	let formEl = $state<HTMLFormElement>();

	const onSubmit: SubmitFunction = ({ formData, submitter }) => {
		busy = true;
		banner = null;
		// Satu kunci idempotensi per percobaan: kirim ulang dengan isian & intent yang sama memakai kunci sama.
		const sig = `${(submitter as HTMLButtonElement | null)?.value ?? ''}|${payload}`;
		if (lastSig !== null && lastSig !== sig) key = crypto.randomUUID();
		lastSig = sig;
		formData.set('idem', key);
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			dlg?.close();
			await tick();
			(formEl?.querySelector('[aria-invalid="true"]') as HTMLElement | null)?.focus();
		};
	};

	async function openSubmit() {
		await runPreview(payload); // dialog memakai hasil terbaru endpoint pratinjau
		dlg?.showModal();
	}

	const priceBasisLabel = $derived(PRICE_BASIS[header.price_basis] ?? header.price_basis);
</script>

<form bind:this={formEl} method="POST" action="?/save" use:enhance={onSubmit} novalidate>
	<input type="hidden" name="payload" value={payload} />
	<input type="hidden" name="idem" value={key} />
	{#if version !== undefined}<input type="hidden" name="version" value={version} />{/if}

	{#if banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{banner}
				{#each loose as m (m)}<br />{m}{/each}
			</span>
		</p>
	{/if}

	<!-- 1. Informasi Utama -->
	<Card>
		<h2 class="sec">Informasi Utama</h2>
		<div class="grid">
			<div class="f wide">
				<span class="lbl" id="cust-l">Customer</span>
				{#if header.customer_id && !custOpen}
					<div class="chip" aria-labelledby="cust-l">
						<strong>{header.customer_label}</strong>
						<Button variant="ghost" onclick={() => (custOpen = true)}>Ganti</Button>
					</div>
				{:else}
					<input
						type="search"
						bind:value={custQ}
						placeholder="Cari nama, perusahaan, atau telepon…"
						aria-labelledby="cust-l"
						aria-invalid={topErr('customer_id') ? 'true' : undefined}
						aria-describedby={topErr('customer_id') ? 'cust-e' : undefined}
						autocomplete="off"
					/>
					{#if custErr}
						<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {custErr}</p>
					{:else if custLoading && custRows.length === 0}
						<p class="muted" role="status">Memuat…</p>
					{:else if custRows.length === 0}
						<p class="muted" role="status">Tidak ada customer yang cocok.</p>
					{:else}
						<ul class="pick" class:dim={custLoading}>
							{#each custRows as c (c.id)}
								<li>
									<button type="button" disabled={c.disabled} onclick={() => pickCustomer(c)}>
										<strong>{c.label}</strong>
										{#if c.sublabel}<span class="muted">{c.sublabel}</span>{/if}
										{#if c.disabled}<span class="muted">Nonaktif</span>{/if}
									</button>
								</li>
							{/each}
						</ul>
					{/if}
				{/if}
				{#if topErr('customer_id')}<p class="err" id="cust-e" role="alert"><Icon name="circle-alert" size={16} /> {topErr('customer_id')}</p>{/if}
			</div>

			<div class="f">
				<label for="so-date">Tanggal Order</label>
				<input id="so-date" type="date" bind:value={header.order_date} aria-invalid={topErr('order_date') ? 'true' : undefined} aria-describedby={topErr('order_date') ? 'so-date-e' : undefined} />
				{#if topErr('order_date')}<p class="err" id="so-date-e" role="alert"><Icon name="circle-alert" size={16} /> {topErr('order_date')}</p>{/if}
			</div>
			<div class="f">
				<label for="so-po">PO Customer <span class="opt">(opsional)</span></label>
				<input id="so-po" bind:value={header.customer_po} autocomplete="off" aria-invalid={topErr('customer_po') ? 'true' : undefined} aria-describedby={topErr('customer_po') ? 'so-po-e' : undefined} />
				{#if topErr('customer_po')}<p class="err" id="so-po-e" role="alert"><Icon name="circle-alert" size={16} /> {topErr('customer_po')}</p>{/if}
			</div>
			<div class="f">
				<label for="so-basis">Dasar Harga</label>
				<select id="so-basis" bind:value={header.price_basis} aria-invalid={topErr('price_basis') ? 'true' : undefined} aria-describedby={topErr('price_basis') ? 'so-basis-e' : undefined}>
					{#each Object.entries(PRICE_BASIS) as [k, l] (k)}<option value={k}>{l}</option>{/each}
				</select>
				{#if topErr('price_basis')}<p class="err" id="so-basis-e" role="alert"><Icon name="circle-alert" size={16} /> {topErr('price_basis')}</p>{/if}
			</div>
			{#if canMoney}
				<div class="f">
					<label for="so-base">Harga Induk (Rp) <span class="opt">(opsional, {priceBasisLabel})</span></label>
					<input id="so-base" bind:value={header.base_price} inputmode="numeric" autocomplete="off" placeholder="Harga bawaan" aria-invalid={topErr('base_price') ? 'true' : undefined} aria-describedby={topErr('base_price') ? 'so-base-e' : undefined} />
					{#if topErr('base_price')}<p class="err" id="so-base-e" role="alert"><Icon name="circle-alert" size={16} /> {topErr('base_price')}</p>{/if}
				</div>
			{/if}
			<div class="f wide">
				<label for="so-note">Catatan <span class="opt">(opsional)</span></label>
				<textarea id="so-note" rows="2" bind:value={header.note} aria-invalid={topErr('note') ? 'true' : undefined} aria-describedby={topErr('note') ? 'so-note-e' : undefined}></textarea>
				{#if topErr('note')}<p class="err" id="so-note-e" role="alert"><Icon name="circle-alert" size={16} /> {topErr('note')}</p>{/if}
			</div>
		</div>
	</Card>

	<!-- 2. Pemilih item bertab -->
	<ItemPicker priceBasis={header.price_basis} excludeId={o?.id} {canMoney} {inCart} onadd={addLine} />

	<!-- 3. Keranjang -->
	<Card>
		<h2 class="sec">Keranjang</h2>
		<div class="stats">
			<StatCard label="Item" value={String(preview?.item_count ?? lines.length)} />
			<StatCard label="Jumlah Ekor/Qty" value={preview ? qtyText(preview.total_qty, preview.qty_unit) : '—'} />
			<StatCard label="Total Bobot" value={preview && preview.total_weight_g > 0 ? weight(preview.total_weight_g) : '—'} />
			{#if canMoney}
				<StatCard label="Subtotal" value={preview?.subtotal_amount !== undefined ? rupiah(preview.subtotal_amount) : '—'} />
				<StatCard label="Total Order" value={preview?.total_amount !== undefined ? rupiah(preview.total_amount) : '—'} />
			{/if}
		</div>
		{#if previewBusy}<p class="muted" role="status" aria-live="polite">Menghitung…</p>{/if}
		{#if previewNote}<p class="muted" role="status">{previewNote}</p>{/if}
		<!-- Peringatan biaya kecil tampil di bawah isiannya sendiri, tidak diulang di sini. Kunci = urutan: pesan bobot dua ternak bisa sama persis. -->
		{#each warnings.filter((w) => w.code !== LOW_FEE_CODE) as w, i (i)}
			<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{w.message}</span></p>
		{/each}

		{#if topErr('items')}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {topErr('items')}</p>{/if}

		{#if lines.length === 0}
			<!-- TODO(design): teks keranjang kosong belum ada di DESIGN.md -->
			<p class="muted empty" role="status">Keranjang masih kosong. Tambahkan item dari kartu di atas.</p>
		{:else}
			<ul class="cart">
				{#each lines as l, i (l.key)}
					{@const msgs = lineMessages(errs.lines[i])}
					{@const notice = serviceNotice(l)}
					<li>
						<div class="row">
							<div class="who">
								{#if l.type === 'custom'}
									<label for="l-{l.key}-d">Deskripsi</label>
									<input id="l-{l.key}-d" bind:value={l.description} maxlength="80" autocomplete="off" aria-invalid={lineErr(i, 'description') ? 'true' : undefined} />
								{:else}
									<strong>{l.title}</strong>
									{#if l.subtitle}<span class="muted">{l.subtitle}</span>{/if}
								{/if}
							</div>

							{#if l.type === 'livestock' || l.type === 'product_weight'}
								<div class="f">
									<label for="l-{l.key}-w">{l.type === 'livestock' ? 'Bobot (kg)' : 'Berat (kg)'}</label>
									<input id="l-{l.key}-w" bind:value={l.weightKg} inputmode="decimal" autocomplete="off" aria-invalid={lineErr(i, 'transaction_weight_g', 'weight_g') ? 'true' : undefined} />
									{#if l.type === 'livestock' && l.lastWeightG}<span class="muted">Terakhir {weight(l.lastWeightG)}</span>{/if}
									{#if l.type === 'product_weight' && l.availableWeightG}<span class="muted">Tersedia {weight(l.availableWeightG)}</span>{/if}
								</div>
							{:else if l.type === 'carcass'}
								<div class="f">
									<span class="lbl">Berat</span>
									<span>{l.lockedWeightG ? weight(l.lockedWeightG) : '—'}</span>
									<span class="muted">terkunci</span>
								</div>
							{:else}
								<div class="f">
									<label for="l-{l.key}-q">Jumlah</label>
									<input id="l-{l.key}-q" bind:value={l.qty} inputmode="decimal" autocomplete="off" aria-invalid={lineErr(i, 'qty') ? 'true' : undefined} />
									{#if l.type === 'product_unit' && l.availableQty}<span class="muted">Tersedia {l.availableQty} {l.unit}</span>{/if}
								</div>
							{/if}

							{#if l.type === 'custom'}
								<div class="f">
									<label for="l-{l.key}-u">Satuan</label>
									<input id="l-{l.key}-u" bind:value={l.unit} maxlength="20" autocomplete="off" placeholder="paket" aria-invalid={lineErr(i, 'unit') ? 'true' : undefined} />
								</div>
							{:else if l.type === 'service' || l.type === 'product_unit'}
								<div class="f"><span class="lbl">Satuan</span><span>{unitOf(l)}</span></div>
							{/if}

							{#if canMoney}
								<div class="f">
									<label for="l-{l.key}-p">Harga (Rp{priceUnitOf(l) ? ` / ${priceUnitOf(l)}` : ''})</label>
									<input
										id="l-{l.key}-p"
										bind:value={l.unitPrice}
										inputmode="numeric"
										autocomplete="off"
										placeholder={l.defaultPrice !== null ? `Bawaan ${rupiah(l.defaultPrice)}` : 'Isi harga'}
										aria-invalid={lineErr(i, 'unit_price') ? 'true' : undefined}
									/>
									{#if preview?.items?.[i]?.subtotal_amount !== undefined}<span class="muted">Subtotal {rupiah(preview.items[i].subtotal_amount!)}</span>{/if}
								</div>
							{/if}

							<button type="button" class="rm" onclick={() => removeLine(i)} aria-label="Hapus {l.title || l.description || 'item'} dari keranjang" disabled={busy}><Icon name="x" size={20} /></button>
						</div>
						{#if notice}<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{notice}</span></p>{/if}
						{#each msgs as m (m)}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {m}</p>{/each}
					</li>
				{/each}
			</ul>
		{/if}
	</Card>

	<!-- 4. Biaya Pengiriman & Chiller (💰) -->
	{#if canMoney}
		<Card>
			<details class="fold" bind:open={extraOpen}>
			<summary><h2 class="sec">Biaya Pengiriman & Chiller <span class="opt">(opsional)</span></h2><Icon name="chevron-down" size={18} /></summary>
			<div class="grid">
				{#each FEE_KINDS as kind (kind)}
					{@const k = `${kind}_amount` as const}
					{@const ek = topErr(`extra_costs.${k}`)}
					<!-- Peringatan baru muncul setelah isian ditinggalkan: mengetik 150000 melewati 1, 15, 150. -->
					{@const low = !ek && !feeFocus.holds(k) && isLowFee(parseMoney(extra[k]))}
					<div class="f">
						<label for="x-{k}">{EXTRA_COST_KIND[kind]} (Rp)</label>
						<input
							id="x-{k}"
							bind:value={extra[k]}
							inputmode="numeric"
							autocomplete="off"
							aria-invalid={ek ? 'true' : undefined}
							aria-describedby={ek ? `x-${k}-e` : low ? `x-${k}-w` : undefined}
							onfocus={() => feeFocus.enter(k)}
							onblur={() => feeFocus.leave(k)}
						/>
						{#if ek}<p class="err" id="x-{k}-e" role="alert"><Icon name="circle-alert" size={16} /> {ek}</p>{/if}
						{#if low}<FeeWarning id="x-{k}-w" message={lowFeeMessage(kind)} />{/if}
					</div>
				{/each}
				{#each [['shipping_note', 'Keterangan ongkir'], ['other_note', 'Keterangan biaya lainnya']] as [k, l] (k)}
					{@const ek = topErr(`extra_costs.${k}`)}
					<div class="f">
						<label for="x-{k}">{l}</label>
						<input id="x-{k}" bind:value={extra[k as keyof ExtraCostsValues]} autocomplete="off" aria-invalid={ek ? 'true' : undefined} aria-describedby={ek ? `x-${k}-e` : undefined} />
						{#if ek}<p class="err" id="x-{k}-e" role="alert"><Icon name="circle-alert" size={16} /> {ek}</p>{/if}
					</div>
				{/each}
			</div>
			</details>
		</Card>
	{/if}

	<!-- 5. Tombol -->
	<div class="actions">
		<Button type="button" onclick={openSubmit} disabled={busy}>Submit Sales Order</Button>
		<button class="btn-sec" type="submit" name="intent" value="propose" disabled={busy}>Simpan &amp; Ajukan</button>
		<button class="btn-sec" type="submit" name="intent" value="save_draft" disabled={busy}>Simpan sebagai Draft</button>
		<Button variant="ghost" href={o ? `/sales-orders/${o.id}` : '/sales-orders'}>Batal</Button>
	</div>

	<dialog bind:this={dlg} aria-labelledby="dlg-submit" oncancel={(e) => busy && e.preventDefault()}>
		<h2 id="dlg-submit">Submit sales order?</h2>
		<!-- TODO(design): teks dialog Submit sama dengan halaman Detail; disesuaikan dengan aturan kwitansi per pembayaran (05 §3). -->
		<p>Nota Timbang dan Invoice akan dibuat otomatis; Kwitansi terbit saat pembayaran dicatat. Setelah di-submit, sales order tidak dapat diubah.</p>
		{#if preview}
			<dl class="sum">
				<div><dt>Jumlah Ekor/Qty</dt><dd>{qtyText(preview.total_qty, preview.qty_unit)}</dd></div>
				{#if preview.total_weight_g > 0}<div><dt>Total Bobot</dt><dd>{weight(preview.total_weight_g)}</dd></div>{/if}
				{#if canMoney && preview.total_amount !== undefined}<div><dt>Total Order</dt><dd>{rupiah(preview.total_amount)}</dd></div>{/if}
			</dl>
		{/if}
		{#if previewNote}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {previewNote}</p>{/if}
		{#each warnings as w, i (i)}
			{#if w.code === LOW_FEE_CODE}<FeeWarning message={w.message ?? ''} />{:else}<p class="muted">{w.message}</p>{/if}
		{/each}
		<div class="actions">
			<Button variant="ghost" onclick={() => !busy && dlg?.close()} disabled={busy}>Batal</Button>
			<button class="btn-pri" type="submit" name="intent" value="submit" disabled={busy} aria-busy={busy}>Submit Sales Order</button>
		</div>
	</dialog>
</form>

<style>
	form {
		display: grid;
		/* minmax(0, 1fr): kolom tidak ikut melebar mengikuti isi terlebar (deret tab item) di layar HP. */
		grid-template-columns: minmax(0, 1fr);
		gap: 12px;
		max-width: 1040px;
	}
	.banner {
		margin: 0;
	}
	.sec {
		margin: 0 0 16px;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.fold summary {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		min-height: 44px;
		margin: -8px 0;
		cursor: pointer;
		list-style: none;
		color: var(--color-text-secondary);
	}
	.fold summary::-webkit-details-marker {
		display: none;
	}
	.fold summary .sec {
		margin: 0;
	}
	.fold summary :global(svg) {
		flex: none;
		transition: transform 160ms cubic-bezier(0.22, 1, 0.36, 1);
	}
	.fold[open] summary :global(svg) {
		transform: rotate(180deg);
	}
	.fold[open] summary {
		margin-bottom: 8px;
	}
	.fold summary:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
		border-radius: var(--radius-control);
	}
	@media (prefers-reduced-motion: reduce) {
		.fold summary :global(svg) {
			transition: none;
		}
	}
	.opt {
		font-weight: 400;
		letter-spacing: 0;
		text-transform: none;
		color: var(--color-text-secondary);
	}
	.grid {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
		.wide {
			grid-column: 1 / -1;
		}
	}
	.f {
		display: grid;
		gap: 4px;
		align-content: start;
		min-width: 0;
	}
	label,
	.lbl {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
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
	[aria-invalid='true'] {
		border: 2px solid var(--color-danger);
	}
	.muted {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.empty {
		padding: 16px 0;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.chip {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		padding: 4px 4px 4px 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
	}
	.pick {
		list-style: none;
		margin: 0;
		padding: 0;
		max-height: 240px;
		overflow-y: auto;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
	}
	.pick.dim {
		opacity: 0.6;
	}
	.pick button {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		width: 100%;
		min-height: 44px;
		padding: 8px 12px;
		border: 0;
		border-bottom: var(--border-width) solid var(--color-border);
		background: var(--color-surface);
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.pick button:disabled {
		cursor: not-allowed;
		opacity: 0.6;
	}
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin-bottom: 12px;
	}
	@media (min-width: 1000px) {
		.stats {
			grid-template-columns: repeat(5, minmax(0, 1fr));
		}
	}
	.cart {
		list-style: none;
		margin: 12px 0 0;
		padding: 0;
		display: grid;
		gap: 12px;
	}
	.cart li {
		display: grid;
		gap: 6px;
		padding-bottom: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.row {
		display: grid;
		gap: 12px;
		align-items: start;
		grid-template-columns: minmax(0, 1fr) 44px;
	}
	.who {
		grid-column: 1 / -1;
		display: grid;
		gap: 4px;
		min-width: 0;
	}
	.rm {
		grid-column: 2;
		grid-row: 1;
		min-width: 44px;
		min-height: 44px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		border: 0;
		background: transparent;
		color: var(--color-text-secondary);
		cursor: pointer;
	}
	.who {
		grid-column: 1;
		grid-row: 1;
	}
	@media (min-width: 900px) {
		.row {
			grid-template-columns: minmax(160px, 1.4fr) repeat(3, minmax(0, 1fr)) 44px;
		}
		.who,
		.rm {
			grid-row: auto;
			grid-column: auto;
		}
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
		align-items: center;
	}
	.btn-sec,
	.btn-pri {
		min-height: var(--size-control);
		padding: 0 16px;
		border-radius: var(--radius-control);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.btn-sec {
		border: var(--border-width) solid var(--color-input-border);
		background: var(--color-surface);
		color: var(--color-text);
	}
	.btn-pri {
		border: 0;
		background: var(--color-brand-600);
		color: var(--color-on-brand);
	}
	button:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	dialog {
		width: min(480px, calc(100vw - 32px));
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		padding: 20px;
	}
	/* Hanya saat terbuka: `display` pada dialog tertutup menimpa aturan UA dan membuatnya tampil + bisa disubmit. */
	dialog[open] {
		display: grid;
		gap: 12px;
	}
	dialog::backdrop {
		background: rgb(0 0 0 / 0.4);
	}
	dialog h2 {
		margin: 0;
		font: 600 18px/24px var(--font-sans);
	}
	dialog p {
		margin: 0;
	}
	.sum {
		display: grid;
		gap: 6px;
		margin: 0;
	}
	.sum div {
		display: flex;
		justify-content: space-between;
		gap: 16px;
	}
	.sum dt {
		color: var(--color-text-secondary);
	}
	.sum dd {
		margin: 0;
		font-variant-numeric: tabular-nums;
	}
</style>
