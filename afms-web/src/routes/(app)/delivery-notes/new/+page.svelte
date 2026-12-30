<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import type { DeliveryRow, RowErrors } from '#lib/dokumen/delivery';
	import { MAX_ITEMS } from '#lib/dokumen/delivery';
	import Field from '#lib/penjualan/Field.svelte';
	import { DELIVERY_NOTE_TYPE } from '#lib/penjualan/labels';
	import { INVOICE_STATUS_LABEL, label } from '#lib/sales-docs/labels';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const v = $derived<Record<string, string>>(form?.values ?? {});
	const errors = $derived<Record<string, string>>(form?.errors ?? {});
	const rowErrors = $derived<Record<number, RowErrors>>(form?.rowErrors ?? {});
	const fromInvoice = $derived(Boolean(data.prefill));

	// Nilai awal: hasil gagal (form) lebih dulu, lalu prefill invoice.
	// svelte-ignore state_referenced_locally
	let rows = $state<DeliveryRow[]>((form?.rows as DeliveryRow[] | undefined) ?? data.rows);
	// svelte-ignore state_referenced_locally
	let nextK = rows.reduce((m, r) => Math.max(m, r.k), -1) + 1;
	// svelte-ignore state_referenced_locally
	let key = $state(data.idem);
	let busy = $state(false);
	// svelte-ignore state_referenced_locally
	let invoicePick = $state(data.invoiceParam);

	// Memilih invoice hanya mengganti query, komponennya tetap: isi ulang item & kunci dari data yang baru dimuat.
	// svelte-ignore state_referenced_locally
	let loaded = data.idem;
	$effect.pre(() => {
		if (data.idem === loaded) return;
		loaded = data.idem;
		rows = data.rows;
		nextK = data.rows.length;
		key = data.idem;
		invoicePick = data.invoiceParam;
	});

	const rotateKey = () => (key = crypto.randomUUID());
	function addManual() {
		if (rows.length >= MAX_ITEMS) return;
		rows.push({ k: nextK++, invoice_item_id: '', title: '', subtitle: '', unit: '', qty: '1', weight_kg: '', note: '' });
		rotateKey();
	}
	function removeRow(i: number) {
		rows.splice(i, 1);
		rotateKey();
	}

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form.main [aria-invalid="true"]')?.focus();
		};
	};

	const pre = $derived(data.prefill);
	const val = (name: string, fallback = '') => v[name] ?? fallback;
</script>

<PageHeader title="Buat Surat Jalan" subtitle="Dokumen pengantar barang ke customer. Nomor surat jalan dan pengiriman dibuat otomatis.">
	{#snippet actions()}<Button variant="ghost" href="/delivery-notes">Batal</Button>{/snippet}
</PageHeader>

{#if data.prefillError}
	<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{data.prefillError}</span></p>
{/if}

<Card>
	<h2 class="sec">Sumber Surat Jalan</h2>
	<!-- TODO(design): bentuk pemilih sumber (mandiri / dari invoice) belum ada di DESIGN.md §9.7; dua mode mengikuti kontrak 05 §5.6. -->
	<form class="src" method="GET" action="/delivery-notes/new">
		{#if data.invoices.length > 0 || fromInvoice}
			<Field label="Invoice" id="f-invoice_pick" hint={fromInvoice ? 'Item dan data customer diambil dari invoice ini.' : 'Pilih invoice: ternak dan barangnya langsung terisi.'}>
				<!-- Langsung dimuat saat dipilih: pilihan yang belum diterapkan dulu tersimpan diam-diam sebagai surat jalan mandiri. -->
				<select id="f-invoice_pick" name="invoice_id" bind:value={invoicePick} onchange={(e) => e.currentTarget.form?.requestSubmit()}>
					<option value="">Pilih invoice</option>
					{#if fromInvoice && pre && !data.invoices.some((i) => i.id === data.invoiceParam)}<option value={data.invoiceParam}>{pre.invoice.number}</option>{/if}
					{#each data.invoices as i (i.id)}<option value={i.id}>{i.label} · {i.customer_name} · {label(INVOICE_STATUS_LABEL, i.status)}</option>{/each}
				</select>
			</Field>
			<noscript><Button type="submit" variant="secondary">Gunakan Invoice</Button></noscript>
		{:else}
			<p class="hint">Tidak ada invoice yang menunggu surat jalan.</p>
		{/if}
	</form>
	{#if !fromInvoice && !data.standalone}
		<div class="alt"><Button variant="ghost" href="/delivery-notes/new?mode=mandiri">Buat tanpa invoice (mandiri)</Button></div>
	{/if}
	{#if data.standalone}
		<!-- TODO(design): peringatan surat jalan mandiri belum ada di DESIGN.md. -->
		<p class="banner info standalone"><Icon name="circle-alert" size={20} /><span><strong>Surat jalan mandiri tidak terhubung ke Sales Order.</strong> Ternak dan stok tidak keluar, dan Sales Order tidak bisa diselesaikan. Kalau barang ini dari penjualan, pilih invoicenya di atas.</span></p>
	{/if}
</Card>

{#if fromInvoice || data.standalone}
{#key data.idem}
<form class="main" method="POST" novalidate use:enhance={onSubmit} oninput={rotateKey}>
	<input type="hidden" name="idem" value={key} />
	<input type="hidden" name="invoice_id" value={data.invoiceParam} />

	{#if form?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{form.banner}
				{#each form.extra ?? [] as m (m)}<br />{m}{/each}
			</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Header Surat Jalan</h2>
		<div class="grid">
			<Field label="Tanggal" id="f-date" error={errors.date} hint="Kosongkan untuk hari ini.">
				<input id="f-date" name="date" type="date" value={val('date')} aria-invalid={errors.date ? 'true' : undefined} />
			</Field>
			<Field label="Jenis" id="f-type" error={errors.type}>
				<select id="f-type" name="type" aria-invalid={errors.type ? 'true' : undefined}>
					<option value="">Pilih jenis</option>
					{#each Object.entries(DELIVERY_NOTE_TYPE) as [k, l] (k)}<option value={k} selected={(v.type ?? pre?.type) === k}>{l}</option>{/each}
				</select>
			</Field>
			{#if pre}
				<div class="pf-static">
					<span class="lbl">Customer</span>
					<strong>{pre.customer.name}</strong>
					<input type="hidden" name="customer_id" value={pre.customer.id} />
				</div>
			{:else}
				<Field label="Customer" id="f-customer_id" error={errors.customer_id} hint={data.customers.length === 0 ? 'Daftar customer tidak tersedia. Pastikan akun Anda boleh melihat customer.' : undefined}>
					<select id="f-customer_id" name="customer_id" aria-invalid={errors.customer_id ? 'true' : undefined}>
						<option value="">Pilih customer</option>
						{#each data.customers as c (c.id)}<option value={c.id} selected={v.customer_id === c.id}>{c.label}</option>{/each}
					</select>
				</Field>
			{/if}
			<Field label="Keperluan" id="f-purpose" error={errors.purpose}>
				<input id="f-purpose" name="purpose" maxlength="120" value={val('purpose', pre?.purpose ?? '')} aria-invalid={errors.purpose ? 'true' : undefined} />
			</Field>
			<div class="wide">
				<Field label="Tujuan / Alamat Kirim" id="f-destination" error={errors.destination}>
					<textarea id="f-destination" name="destination" rows="2" maxlength="300" aria-invalid={errors.destination ? 'true' : undefined}>{val('destination', pre?.destination ?? '')}</textarea>
				</Field>
			</div>
			<Field label="Unit Asal" id="f-origin_unit" error={errors.origin_unit}>
				<input id="f-origin_unit" name="origin_unit" maxlength="80" value={val('origin_unit', pre?.origin_unit ?? '')} aria-invalid={errors.origin_unit ? 'true' : undefined} />
			</Field>
			<Field label="Unit Tujuan" id="f-destination_unit" error={errors.destination_unit}>
				<input id="f-destination_unit" name="destination_unit" maxlength="80" value={val('destination_unit', pre?.destination_unit ?? '')} aria-invalid={errors.destination_unit ? 'true' : undefined} />
			</Field>
			<Field label="Driver" id="f-driver_name" error={errors.driver_name}>
				<input id="f-driver_name" name="driver_name" maxlength="80" value={val('driver_name')} aria-invalid={errors.driver_name ? 'true' : undefined} />
			</Field>
			<Field label="Akomodasi" id="f-vehicle" error={errors.vehicle}>
				<input id="f-vehicle" name="vehicle" maxlength="60" value={val('vehicle')} aria-invalid={errors.vehicle ? 'true' : undefined} />
			</Field>
			<Field label="Nomor Polisi" id="f-plate_number" error={errors.plate_number}>
				<input id="f-plate_number" name="plate_number" maxlength="15" value={val('plate_number')} aria-invalid={errors.plate_number ? 'true' : undefined} />
			</Field>
			<div class="wide">
				<Field label="Catatan" id="f-note" error={errors.note}>
					<textarea id="f-note" name="note" rows="2" maxlength="500" aria-invalid={errors.note ? 'true' : undefined}>{val('note')}</textarea>
				</Field>
			</div>
		</div>
	</Card>

	<Card>
		<div class="head">
			<h2 class="sec">Item Barang</h2>
			<Button variant="secondary" onclick={addManual} disabled={rows.length >= MAX_ITEMS}>Tambah Baris Manual</Button>
		</div>
		{#if fromInvoice}<p class="hint">Hapus baris yang tidak ikut dikirim. Item yang tidak dikirim tidak dilacak di aplikasi (satu surat jalan aktif per invoice).</p>{/if}
		{#if form?.itemsError}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {form.itemsError}</p>{/if}

		{#if rows.length === 0}
			<p class="empty">Belum ada item. {fromInvoice ? 'Semua baris sudah dihapus.' : 'Tambahkan baris manual atau buat dari invoice.'}</p>
		{/if}
		<ul class="rows">
			{#each rows as r, i (r.k)}
				{@const e = rowErrors[i] ?? {}}
				<li class="row">
					<input type="hidden" name="item_invoice_item_id" value={r.invoice_item_id} />
					<input type="hidden" name="item_title" value={r.title} />
					<input type="hidden" name="item_subtitle" value={r.subtitle} />
					<input type="hidden" name="item_unit" value={r.unit} />
					<div class="what">
						<span class="no">{i + 1}.</span>
						{#if r.invoice_item_id}
							<div><strong>{r.title}</strong>{#if r.subtitle}<div class="muted">{r.subtitle}</div>{/if}</div>
						{:else}
							<div class="muted">Baris manual</div>
						{/if}
					</div>
					<Field label="Jumlah{r.unit ? ` (${r.unit})` : ''}" id="f-qty-{r.k}" error={e.qty}>
						<input id="f-qty-{r.k}" name="item_qty" inputmode="decimal" bind:value={r.qty} aria-invalid={e.qty ? 'true' : undefined} />
					</Field>
					<Field label="Bobot (kg)" id="f-kg-{r.k}" error={e.weight_g}>
						<input id="f-kg-{r.k}" name="item_weight_kg" inputmode="decimal" bind:value={r.weight_kg} aria-invalid={e.weight_g ? 'true' : undefined} />
					</Field>
					<Field label={r.invoice_item_id ? 'Keterangan' : 'Deskripsi barang'} id="f-note-{r.k}" error={e.note ?? e.invoice_item_id}>
						<input id="f-note-{r.k}" name="item_note" maxlength="160" bind:value={r.note} aria-invalid={e.note || e.invoice_item_id ? 'true' : undefined} />
					</Field>
					<div class="rm"><Button variant="ghost" onclick={() => removeRow(i)}>Hapus Baris {i + 1}</Button></div>
				</li>
			{/each}
		</ul>
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>Simpan Surat Jalan</Button>
		<Button variant="secondary" href="/delivery-notes">Batal</Button>
	</div>
	{#if pre}<p class="hint">Dibuat dari invoice {pre.invoice.number}.</p>{/if}
</form>
{/key}
{/if}

<style>
	.main {
		display: grid;
		gap: 16px;
		max-width: 1000px;
		margin-top: 16px;
	}
	.banner {
		margin: 0 0 12px;
	}
	.sec {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	.src {
		display: flex;
		flex-wrap: wrap;
		gap: 12px;
		align-items: end;
	}
	.src :global(.pf) {
		flex: 1 1 320px;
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
	.pf-static {
		display: grid;
		gap: 6px;
		align-content: start;
	}
	.lbl {
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
	}
	.head {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.rows {
		list-style: none;
		margin: 12px 0 0;
		padding: 0;
		display: grid;
		gap: 12px;
	}
	.row {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
		padding: 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
	}
	@media (min-width: 900px) {
		.row {
			grid-template-columns: minmax(180px, 1.4fr) 110px 120px minmax(160px, 1fr) auto;
			align-items: start;
		}
	}
	.what {
		display: flex;
		gap: 8px;
		align-items: baseline;
	}
	.no {
		font-weight: 600;
		color: var(--color-text-secondary);
	}
	.muted,
	.alt {
		margin-top: 8px;
	}
	.standalone {
		margin: 12px 0 0;
	}
	.hint,
	.empty {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
		margin: 0;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 8px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.rm {
		align-self: end;
	}
	.actions {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
</style>
