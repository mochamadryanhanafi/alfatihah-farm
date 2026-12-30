<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import Field from '#lib/penjualan/Field.svelte';
	import { DELIVERY_NOTE_TYPE } from '#lib/penjualan/labels';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import { MAX_ITEMS, type DeliveryRow, type DeliveryValues, type RowErrors } from './delivery';

	// Formulir Buat & Ubah Surat Jalan. Induk membungkusnya dengan {#key} bila data awalnya dimuat ulang.
	let {
		values,
		initialRows,
		invoiceRows = [],
		invoiceId = '',
		invoiceNumber = null,
		customer = null,
		customers = [],
		idem,
		version,
		itemsLocked = false,
		result,
		submitLabel,
		cancelHref
	}: {
		values: Partial<DeliveryValues>;
		initialRows: DeliveryRow[];
		/** Semua item invoice: yang sudah dihapus dari surat jalan ditawarkan lagi. */
		invoiceRows?: DeliveryRow[];
		invoiceId?: string;
		invoiceNumber?: string | null;
		/** Customer tetap (dari invoice); `null` = dipilih dari `customers`. */
		customer?: { id: string; name: string } | null;
		customers?: { id: string; label: string }[];
		idem: string;
		/** Terisi = mode ubah. */
		version?: number;
		itemsLocked?: boolean;
		result?: {
			values?: DeliveryValues;
			rows?: DeliveryRow[];
			errors?: Record<string, string>;
			rowErrors?: Record<number, RowErrors>;
			itemsError?: string | null;
			banner?: string;
			code?: string;
			extra?: string[];
		} | null;
		submitLabel: string;
		cancelHref: string;
	} = $props();

	const v = $derived<Partial<DeliveryValues>>(result?.values ?? values);
	const errors = $derived<Record<string, string>>(result?.errors ?? {});
	const rowErrors = $derived<Record<number, RowErrors>>(result?.rowErrors ?? {});

	// Nilai awal: hasil gagal lebih dulu, lalu data yang dimuat. Setelah berangkat baris tidak ikut dikirim.
	// svelte-ignore state_referenced_locally
	let rows = $state<DeliveryRow[]>((itemsLocked ? undefined : result?.rows) ?? initialRows);
	// svelte-ignore state_referenced_locally
	let nextK = rows.reduce((m, r) => Math.max(m, r.k), -1) + 1;
	// svelte-ignore state_referenced_locally
	let key = $state(idem);
	let busy = $state(false);
	const removed = $derived(invoiceRows.filter((x) => !rows.some((r) => r.invoice_item_id === x.invoice_item_id)));

	const rotateKey = () => (key = crypto.randomUUID());
	function addManual() {
		if (rows.length >= MAX_ITEMS) return;
		rows.push({ k: nextK++, invoice_item_id: '', title: '', subtitle: '', unit: '', qty: '1', weight_kg: '', note: '' });
		rotateKey();
	}
	function restore(r: DeliveryRow) {
		rows.push({ ...r, k: nextK++ });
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
</script>

<form class="main" method="POST" novalidate use:enhance={onSubmit} oninput={rotateKey}>
	<input type="hidden" name="idem" value={key} />
	<input type="hidden" name="invoice_id" value={invoiceId} />
	{#if version !== undefined}<input type="hidden" name="version" value={version} />{/if}
	{#if itemsLocked}<input type="hidden" name="locked" value="1" />{/if}

	{#if result?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>
				{result.banner}
				{#each result.extra ?? [] as m (m)}<br />{m}{/each}
				{#if version !== undefined && (result.code === 'stale_version' || result.code === 'state_conflict')}<br /><a href="?" data-sveltekit-reload>Muat ulang</a>{/if}
			</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Header Surat Jalan</h2>
		<div class="grid">
			{#if !itemsLocked}
			<Field label="Tanggal" id="f-date" error={errors.date} hint={version === undefined ? 'Kosongkan untuk hari ini.' : undefined}>
				<input id="f-date" name="date" type="date" value={v.date ?? ''} aria-invalid={errors.date ? 'true' : undefined} />
			</Field>
			<Field label="Jenis" id="f-type" error={errors.type}>
				<select id="f-type" name="type" aria-invalid={errors.type ? 'true' : undefined}>
					<option value="">Pilih jenis</option>
					{#each Object.entries(DELIVERY_NOTE_TYPE) as [k, l] (k)}<option value={k} selected={v.type === k}>{l}</option>{/each}
				</select>
			</Field>
			{#if customer}
				<div class="pf-static">
					<span class="lbl">Customer</span>
					<strong>{customer.name}</strong>
					<input type="hidden" name="customer_id" value={customer.id} />
				</div>
			{:else}
				<Field label="Customer" id="f-customer_id" error={errors.customer_id} hint={customers.length === 0 ? 'Daftar customer tidak tersedia. Pastikan akun Anda boleh melihat customer.' : undefined}>
					<select id="f-customer_id" name="customer_id" aria-invalid={errors.customer_id ? 'true' : undefined}>
						<option value="">Pilih customer</option>
						{#each customers as c (c.id)}<option value={c.id} selected={v.customer_id === c.id}>{c.label}</option>{/each}
					</select>
				</Field>
			{/if}
			{/if}
			<Field label="Keperluan" id="f-purpose" error={errors.purpose}>
				<input id="f-purpose" name="purpose" maxlength="120" value={v.purpose ?? ''} aria-invalid={errors.purpose ? 'true' : undefined} />
			</Field>
			<div class="wide">
				<Field label="Tujuan / Alamat Kirim" id="f-destination" error={errors.destination}>
					<textarea id="f-destination" name="destination" rows="2" maxlength="300" aria-invalid={errors.destination ? 'true' : undefined}>{v.destination ?? ''}</textarea>
				</Field>
			</div>
			<Field label="Unit Asal" id="f-origin_unit" error={errors.origin_unit}>
				<input id="f-origin_unit" name="origin_unit" maxlength="80" value={v.origin_unit ?? ''} aria-invalid={errors.origin_unit ? 'true' : undefined} />
			</Field>
			<Field label="Unit Tujuan" id="f-destination_unit" error={errors.destination_unit}>
				<input id="f-destination_unit" name="destination_unit" maxlength="80" value={v.destination_unit ?? ''} aria-invalid={errors.destination_unit ? 'true' : undefined} />
			</Field>
			<Field label="Driver" id="f-driver_name" error={errors.driver_name}>
				<input id="f-driver_name" name="driver_name" maxlength="80" value={v.driver_name ?? ''} aria-invalid={errors.driver_name ? 'true' : undefined} />
			</Field>
			<Field label="Akomodasi" id="f-vehicle" error={errors.vehicle}>
				<input id="f-vehicle" name="vehicle" maxlength="60" value={v.vehicle ?? ''} aria-invalid={errors.vehicle ? 'true' : undefined} />
			</Field>
			<Field label="Nomor Polisi" id="f-plate_number" error={errors.plate_number}>
				<input id="f-plate_number" name="plate_number" maxlength="15" value={v.plate_number ?? ''} aria-invalid={errors.plate_number ? 'true' : undefined} />
			</Field>
			<div class="wide">
				<Field label="Catatan" id="f-note" error={errors.note}>
					<textarea id="f-note" name="note" rows="2" maxlength="500" aria-invalid={errors.note ? 'true' : undefined}>{v.note ?? ''}</textarea>
				</Field>
			</div>
		</div>
	</Card>

	<Card>
		<div class="head">
			<h2 class="sec">Item Barang</h2>
			{#if !itemsLocked}<Button variant="secondary" onclick={addManual} disabled={rows.length >= MAX_ITEMS}>Tambah Baris Manual</Button>{/if}
		</div>
		{#if itemsLocked}
		<!-- TODO(design): kalimat item terkunci belum ada di DESIGN.md. -->
		<p class="hint">Pengiriman sudah berangkat, jadi tanggal, jenis, dan item tidak bisa diubah lagi.</p>
		<ul class="rows">
			{#each rows as r, i (r.k)}
				<li class="fixed">
					<div class="what">
						<span class="no">{i + 1}.</span>
						<div><strong>{r.title || 'Baris manual'}</strong>{#if r.subtitle || r.note}<div class="muted">{r.subtitle || r.note}</div>{/if}</div>
					</div>
					<span>{r.qty} {r.unit}{r.weight_kg ? ` · ${r.weight_kg} kg` : ''}</span>
				</li>
			{/each}
		</ul>
		{:else}
		{#if invoiceId}<p class="hint">Hapus baris yang tidak ikut dikirim. Item yang tidak dikirim tidak dilacak di aplikasi (satu surat jalan aktif per invoice).</p>{/if}
		{#if result?.itemsError}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {result.itemsError}</p>{/if}

		{#if rows.length === 0}
			<p class="empty">Belum ada item. {invoiceId ? 'Semua baris sudah dihapus.' : 'Tambahkan baris manual atau buat dari invoice.'}</p>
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
		{#if removed.length > 0}
			<!-- TODO(design): cara mengembalikan item invoice yang dihapus belum ada di DESIGN.md. -->
			<div class="restore">
				<p class="hint">Item invoice yang tidak ikut dikirim:</p>
				{#each removed as r (r.invoice_item_id)}
					<Button variant="secondary" onclick={() => restore(r)} disabled={rows.length >= MAX_ITEMS}>Tambahkan {r.title}</Button>
				{/each}
			</div>
		{/if}
		{/if}
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>{submitLabel}</Button>
		<Button variant="secondary" href={cancelHref}>Batal</Button>
	</div>
	{#if invoiceNumber}<p class="hint">Dibuat dari invoice {invoiceNumber}.</p>{/if}
</form>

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
	.fixed {
		display: flex;
		flex-wrap: wrap;
		justify-content: space-between;
		gap: 8px 16px;
		padding: 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
	}
	.restore {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
		margin-top: 12px;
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
	.muted {
		margin-top: 4px;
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
