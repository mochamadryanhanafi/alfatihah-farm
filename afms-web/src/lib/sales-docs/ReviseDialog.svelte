<script lang="ts">
	import ActionDialog from '#lib/penjualan/ActionDialog.svelte';
	import { createFeeFocus } from '#lib/penjualan/feeFocus';
	import FeeWarning from '#lib/penjualan/FeeWarning.svelte';
	import { isLowFee, lowFeeMessage } from '#lib/penjualan/fees';
	import Field from '#lib/penjualan/Field.svelte';
	import { EXTRA_COST_LABEL } from './labels';
	import { currentFees, FEE_KINDS, parseRupiah } from './revise';
	import type { InvoiceDetail } from './types';

	// Revisi invoice terbatas (07 §6.13.3). Hanya hal yang tidak memengaruhi stok/ternak: jatuh tempo, PO, tanggal & alamat
	// kirim, harga satuan baris (bila API mengirim `id` baris), dan biaya tambahan. Total/terbilang/status dihitung server.
	// Pasang dengan `{#key}` pada data invoice agar isian awal ikut segar setelah dimuat ulang.
	let { inv, canEditPrices }: { inv: InvoiceDetail; canEditPrices: boolean } = $props();

	/* svelte-ignore state_referenced_locally */
	const init = {
		due: inv.due_date,
		po: inv.customer_po ?? '',
		shipDate: inv.ship_date ?? '',
		shipAddr: inv.ship_address ?? '',
		fees: currentFees(inv),
		prices: inv.items.map((i) => (i.unit_price === undefined ? '' : String(i.unit_price)))
	};
	let due = $state(init.due);
	let po = $state(init.po);
	let shipDate = $state(init.shipDate);
	let shipAddr = $state(init.shipAddr);
	let fees = $state(init.fees);
	let prices = $state(init.prices);
	const feeFocus = createFeeFocus();

	const hidden = $derived<Record<string, string>>(inv.version === undefined ? {} : { version: String(inv.version) });
	const priceEditable = $derived(canEditPrices && inv.items.length > 0 && inv.items.every((i) => Boolean(i.id)));

	// Indeks galat `extra_costs.N` mengikuti urutan baris yang DIKIRIM (baris tanpa nominal dilewati).
	const feeIndex = (kind: string) => {
		let n = 0;
		for (const k of FEE_KINDS) {
			if (k === kind) return fees[k].amount.trim() === '' ? -1 : n;
			if (fees[k].amount.trim() !== '') n++;
		}
		return -1;
	};
</script>

<!-- TODO(design): form & teks revisi invoice belum ada di DESIGN.md §9.5 (hanya "Ubah draft"); mengikuti kontrak 07 §6.13.3. -->
<ActionDialog
	name="revise"
	label="Revisi Invoice"
	triggerVariant="secondary"
	title="Revisi invoice"
	description="Revisi terbatas: tidak mengubah stok atau ternak. Total, terbilang, dan status pembayaran dihitung ulang oleh server; pendapatan menyesuaikan. Kwitansi pembayaran yang sudah terbit tidak berubah."
	action="?/revise"
	confirmLabel="Simpan Revisi"
	variant="primary"
	{hidden}
>
	{#snippet children({ errors })}
		<Field label="Jatuh Tempo" id="rv-due" error={errors.due_date}>
			<input id="rv-due" name="due_date" type="date" bind:value={due} aria-invalid={errors.due_date ? 'true' : undefined} aria-describedby={errors.due_date ? 'rv-due-err' : undefined} />
		</Field>
		<Field label="PO Customer" id="rv-po" error={errors.customer_po}>
			<input id="rv-po" name="customer_po" bind:value={po} autocomplete="off" aria-invalid={errors.customer_po ? 'true' : undefined} aria-describedby={errors.customer_po ? 'rv-po-err' : undefined} />
		</Field>
		<Field label="Tanggal Kirim" id="rv-shipdate" error={errors.ship_date}>
			<input id="rv-shipdate" name="ship_date" type="date" bind:value={shipDate} aria-invalid={errors.ship_date ? 'true' : undefined} aria-describedby={errors.ship_date ? 'rv-shipdate-err' : undefined} />
		</Field>
		<Field label="Alamat Kirim" id="rv-shipaddr" error={errors.ship_address}>
			<textarea id="rv-shipaddr" name="ship_address" rows="2" bind:value={shipAddr} aria-invalid={errors.ship_address ? 'true' : undefined} aria-describedby={errors.ship_address ? 'rv-shipaddr-err' : undefined}></textarea>
		</Field>

		{#if priceEditable}
			<fieldset>
				<legend>Harga Satuan (Rp)</legend>
				{#each inv.items as it, i (it.seq)}
					<input type="hidden" name="item_{i}_id" value={it.id} />
					<Field label="{it.seq}. {it.title}{it.price_unit ? ` (per ${it.price_unit})` : ''}" id="rv-price-{i}" error={errors[`items.${i}.unit_price`] ?? errors[`items.${i}.id`] ?? (i === 0 ? errors.items : undefined)}>
						<input id="rv-price-{i}" name="item_{i}_price" inputmode="numeric" autocomplete="off" bind:value={prices[i]} aria-invalid={errors[`items.${i}.unit_price`] || errors[`items.${i}.id`] ? 'true' : undefined} aria-describedby={errors[`items.${i}.unit_price`] ? `rv-price-${i}-err` : undefined} />
					</Field>
				{/each}
			</fieldset>
		{/if}

		<fieldset>
			<legend>Biaya Tambahan (Rp) — mengganti seluruhnya; kosongkan nominal bila tidak ada</legend>
			{#each FEE_KINDS as k (k)}
				{@const idx = feeIndex(k)}
				{@const ferr = idx >= 0 ? errors[`extra_costs.${idx}`] : undefined}
				{@const low = !ferr && !feeFocus.holds(k) && isLowFee(parseRupiah(fees[k].amount))}
				<div class="fee">
					<Field label={EXTRA_COST_LABEL[k]} id="rv-fee-{k}" error={ferr}>
						<input
							id="rv-fee-{k}"
							name="fee_{k}_amount"
							inputmode="numeric"
							autocomplete="off"
							bind:value={fees[k].amount}
							aria-invalid={ferr ? 'true' : undefined}
							aria-describedby={ferr ? `rv-fee-${k}-err` : low ? `rv-fee-${k}-warn` : undefined}
							onfocus={() => feeFocus.enter(k)}
							onblur={() => feeFocus.leave(k)}
						/>
						{#if low}<FeeWarning id="rv-fee-{k}-warn" message={lowFeeMessage(k)} />{/if}
					</Field>
					<Field label="Keterangan" id="rv-fee-{k}-note">
						<input id="rv-fee-{k}-note" name="fee_{k}_note" bind:value={fees[k].note} autocomplete="off" />
					</Field>
				</div>
			{/each}
		</fieldset>

		<Field label="Alasan revisi" id="rv-reason" error={errors.reason}>
			<textarea id="rv-reason" name="reason" rows="3" aria-invalid={errors.reason ? 'true' : undefined} aria-describedby={errors.reason ? 'rv-reason-err' : undefined}></textarea>
		</Field>
	{/snippet}
</ActionDialog>

<style>
	fieldset {
		display: grid;
		gap: 10px;
		margin: 0;
		padding: 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		min-width: 0;
	}
	legend {
		padding: 0 6px;
		font: 600 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.fee {
		display: grid;
		gap: 8px;
		grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
	}
	@media (max-width: 560px) {
		.fee {
			grid-template-columns: minmax(0, 1fr);
		}
	}
</style>
