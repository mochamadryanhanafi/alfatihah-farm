<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import '#lib/kandang/kandang.css';
	import type { FormErrors } from '#lib/kandang/formkit';
	import { emptyPurchaseRow, type PurchaseRow, type PurchaseValues } from '#lib/kandang/stockforms';
	import Field from '#lib/kandang/ui/Field.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	// Formulir Pembelian Persediaan (AFMS-303 / DESIGN §6.4 modal "Pembelian Persediaan"). Validasi saat simpan di server (semua galat sekaligus).
	// svelte-ignore state_referenced_locally
	const init = (form?.values ?? data.values) as PurchaseValues;
	// svelte-ignore state_referenced_locally
	let rows = $state<PurchaseRow[]>(init.rows.map((r: PurchaseRow) => ({ ...r })));
	// svelte-ignore state_referenced_locally
	let payment = $state(init.payment_status);
	// svelte-ignore state_referenced_locally
	let key = $state(data.idem);
	let busy = $state(false);
	const errors: FormErrors = $derived((form?.errors ?? {}) as FormErrors);
	const v: PurchaseValues = $derived((form?.values ?? data.values) as PurchaseValues);

	const itemMeta = (id: string) => {
		const it = data.items.find((i) => i.id === id);
		const m = (it?.meta ?? {}) as { unit?: string; package_unit?: string | null; package_size_qty?: string | null; last_price?: number | null };
		return { unit: m.unit ?? '', packageUnit: m.package_unit ?? null, packageSize: m.package_size_qty ?? null, lastPrice: m.last_price ?? null };
	};

	function pickItem(i: number) {
		const m = itemMeta(rows[i].item_id);
		// Isi otomatis Harga satuan dari `last_price` (hanya bila server mengirimnya dan kolom masih kosong).
		if (m.lastPrice !== null && !rows[i].unit_price.trim()) rows[i].unit_price = String(m.lastPrice);
		if (!m.packageUnit) rows[i].input_unit = 'base';
	}

	const onSubmit: SubmitFunction = () => {
		busy = true;
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			await tick();
			document.querySelector<HTMLElement>('form [aria-invalid="true"]')?.focus();
		};
	};
</script>

<a class="k-back" href="/feed/purchases">← Kembali</a>
<PageHeader title="Pembelian Persediaan" subtitle="Catat pembelian pakan, obat, vitamin, atau persediaan lain. Total dan Pengeluaran dihitung dan diposting oleh server." />

<form method="POST" use:enhance={onSubmit} oninput={() => (key = crypto.randomUUID())} novalidate>
	<input type="hidden" name="idem" value={key} />

	{#if form?.banner}
		<p class="banner danger" role="alert">
			<Icon name="circle-alert" size={20} />
			<span>{form.banner}{#each form.extra ?? [] as m (m)}<br />{m}{/each}</span>
		</p>
	{/if}

	<Card>
		<h2 class="sec">Data Pembelian</h2>
		<div class="grid">
			<Field label="Tanggal Kirim" error={errors.delivery_date}>
				{#snippet children(a)}<input id={a.id} name="delivery_date" type="date" max={data.today} value={v.delivery_date} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="No. Nota (opsional)" error={errors.invoice_no}>
				{#snippet children(a)}<input id={a.id} name="invoice_no" type="text" maxlength="40" autocomplete="off" value={v.invoice_no} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</Field>
			<Field label="Supplier" error={errors.supplier_id} hint="Kosong: memakai supplier bawaan item pertama.">
				{#snippet children(a)}
					<select id={a.id} name="supplier_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Tanpa supplier</option>
						{#each data.suppliers as s (s.id)}<option value={s.id} selected={s.id === v.supplier_id}>{s.label}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<Field label="Kandang" error={errors.pen_id}>
				{#snippet children(a)}
					<select id={a.id} name="pen_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="">Gudang / umum</option>
						{#each data.pens as p (p.id)}<option value={p.id} selected={p.id === v.pen_id}>{p.label}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<Field label="Status Bayar" error={errors.payment_status}>
				{#snippet children(a)}
					<select id={a.id} name="payment_status" bind:value={payment} aria-invalid={a.invalid} aria-describedby={a.describedby}>
						<option value="unpaid">Belum Dibayar</option>
						<option value="paid">Sudah Dibayar</option>
					</select>
				{/snippet}
			</Field>
			{#if payment === 'paid'}
				<Field label="Tanggal Bayar" error={errors.paid_date}>
					{#snippet children(a)}<input id={a.id} name="paid_date" type="date" max={data.today} value={v.paid_date} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
				</Field>
			{/if}
			<div class="wide">
				<Field label="Catatan (opsional, maksimal 200 karakter)" error={errors.notes}>
					{#snippet children(a)}<textarea id={a.id} name="notes" rows="2" maxlength="200" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v.notes}</textarea>{/snippet}
				</Field>
			</div>
		</div>
		<!-- TODO(design): PIC = pengguna yang masuk (dikirim server); pemilih PIC lain menunggu lookup pengguna (kontrak 03 §6 A26). -->
	</Card>

	<Card>
		<h2 class="sec">Item Pembelian</h2>
		{#if errors.items}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {errors.items}</p>{/if}
		<div class="rows">
			{#each rows as r, i (i)}
				{@const m = itemMeta(r.item_id)}
				<div class="row">
					<Field label="Item" error={errors[`items.${i}.item_id`]}>
						{#snippet children(a)}
							<select id={a.id} name="item_id" bind:value={r.item_id} onchange={() => pickItem(i)} aria-invalid={a.invalid} aria-describedby={a.describedby}>
								<option value="">Pilih item</option>
								{#each data.items as it (it.id)}<option value={it.id} disabled={it.disabled}>{it.label}</option>{/each}
							</select>
						{/snippet}
					</Field>
					<Field label="Jumlah" error={errors[`items.${i}.qty`]}>
						{#snippet children(a)}<input id={a.id} name="qty" type="text" inputmode="decimal" autocomplete="off" bind:value={r.qty} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
					</Field>
					<Field label="Satuan" error={errors[`items.${i}.input_unit`]}>
						{#snippet children(a)}
							<select id={a.id} name="input_unit" bind:value={r.input_unit} aria-invalid={a.invalid} aria-describedby={a.describedby}>
								<option value="base">{m.unit || 'Satuan dasar'}</option>
								{#if m.packageUnit}<option value="package">{m.packageUnit}{m.packageSize ? ` (isi ${m.packageSize} ${m.unit})` : ''}</option>{/if}
							</select>
						{/snippet}
					</Field>
					<Field label="Harga satuan (Rp{m.unit ? ` / ${m.unit}` : ''})" error={errors[`items.${i}.unit_price`]}>
						{#snippet children(a)}<input id={a.id} name="unit_price" type="text" inputmode="numeric" autocomplete="off" bind:value={r.unit_price} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
					</Field>
					<div class="rm">
						{#if rows.length > 1}
							<button type="button" class="link-btn" aria-label="Hapus baris item {i + 1}" onclick={() => (rows = rows.filter((_, j) => j !== i))}>Hapus baris</button>
						{/if}
					</div>
				</div>
			{/each}
		</div>
		{#if rows.length < 20}
			<div class="add"><Button variant="secondary" onclick={() => (rows = [...rows, emptyPurchaseRow()])}>Tambah item</Button></div>
		{/if}
		<p class="note">Harga satuan selalu per satuan dasar item. Total pembelian dihitung server.</p>
	</Card>

	<div class="actions">
		<Button type="submit" {busy}>Simpan Pembelian</Button>
		<Button variant="secondary" href="/feed/purchases">Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 960px;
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
	.rows {
		display: grid;
		gap: 16px;
	}
	.row {
		display: grid;
		gap: 12px;
		padding-bottom: 16px;
		border-bottom: var(--border-width) solid var(--color-border);
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.row {
			grid-template-columns: minmax(0, 2fr) minmax(0, 1fr) minmax(0, 1.3fr) minmax(0, 1.3fr);
		}
		.rm {
			grid-column: 1 / -1;
		}
	}
	.link-btn {
		min-height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-danger);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.add {
		margin-top: 12px;
	}
	.note {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0 0 12px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
