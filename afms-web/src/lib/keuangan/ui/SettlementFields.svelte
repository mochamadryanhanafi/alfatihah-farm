<script lang="ts">
	import Field from './Field.svelte';
	import { rupiah } from '#lib/format/index';
	import { label, SETTLEMENT_LINE_LABEL } from '../labels';
	import type { PartnerContract, SettlementPreview } from '../types';
	import Icon from '#lib/ui/Icon.svelte';
	import './form.css';

	// Isian + hasil pratinjau settlement (07 §6.14.4). Angka (lines, net_amount, warnings) dari server — tidak dihitung di klien.
	let {
		errors,
		today,
		contracts,
		preview,
		onchange
	}: {
		errors: Record<string, string>;
		today: string;
		contracts: PartnerContract[];
		preview: SettlementPreview | null;
		/** Isian berubah → pratinjau lama tidak berlaku lagi. */
		onchange: () => void;
	} = $props();

	let rows = $state([{ id: 1 }]);
	let seq = 1;
	const rowErr = (i: number, f: 'description' | 'amount') => errors[`manual_lines.${i}.${f}`];
</script>

<div class="kf-grid two" oninput={onchange} role="presentation">
	<Field label="Kontrak" wide error={errors.contract_id}>
		{#snippet children(a)}
			<select class="kf-select" id={a.id} name="contract_id" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
				<option value="">Pilih kontrak</option>
				{#each contracts as c (c.id)}<option value={c.id}>{c.number} · {c.status === 'active' ? 'Aktif' : 'Selesai'}</option>{/each}
			</select>
		{/snippet}
	</Field>
	<Field label="Periode Dari" error={errors.period_from}>
		{#snippet children(a)}
			<input class="kf-input" id={a.id} name="period_from" type="date" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
		{/snippet}
	</Field>
	<Field label="Periode Sampai" error={errors.period_to}>
		{#snippet children(a)}
			<input class="kf-input" id={a.id} name="period_to" type="date" max={today} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
		{/snippet}
	</Field>
	<div class="wide">
		<fieldset>
			<legend>Baris manual <span class="opt">(opsional; nominal bertanda, − mengurangi)</span></legend>
			{#each rows as r, i (r.id)}
				<div class="mrow">
					<Field label="Uraian" error={rowErr(i, 'description')}>
						{#snippet children(a)}
							<input class="kf-input" id={a.id} name="ml_desc" type="text" autocomplete="off" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
						{/snippet}
					</Field>
					<Field label="Nominal (Rp)" error={rowErr(i, 'amount')}>
						{#snippet children(a)}
							<input class="kf-input" id={a.id} name="ml_amount" type="text" inputmode="numeric" autocomplete="off" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
						{/snippet}
					</Field>
					{#if rows.length > 1}<button type="button" class="kf-linkbtn danger" onclick={() => (rows = rows.filter((x) => x.id !== r.id))}>Hapus baris</button>{/if}
				</div>
			{/each}
			<button type="button" class="kf-linkbtn" onclick={() => rows.push({ id: ++seq })}>Tambah baris manual</button>
		</fieldset>
	</div>
	<Field label="Catatan" optional wide error={errors.note}>
		{#snippet children(a)}
			<textarea class="kf-textarea" id={a.id} name="note" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
		{/snippet}
	</Field>
</div>

{#if preview}
	<section class="pv" aria-live="polite">
		<h3>Pratinjau dari server</h3>
		{#if preview.lines.length === 0}
			<p class="kf-muted">Tidak ada baris.</p>
		{:else}
			<table>
				<tbody>
					{#each preview.lines as l, i (i)}
						<tr><td>{label(SETTLEMENT_LINE_LABEL, l.kind)}</td><td>{l.description}</td><td class="r">{rupiah(l.amount)}</td></tr>
					{/each}
					<tr class="tot"><th scope="row" colspan="2">Bersih</th><td class="r">{rupiah(preview.net_amount)}</td></tr>
				</tbody>
			</table>
		{/if}
		{#each preview.warnings as w (w.code)}
			<p class="warn"><Icon name="circle-alert" size={16} /> {w.message}</p>
		{/each}
		<p class="kf-muted">Hasil pratinjau sama persis dengan yang akan disimpan.</p>
	</section>
{/if}

<style>
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
		display: grid;
		gap: 8px;
	}
	legend {
		padding: 0;
		margin-bottom: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.opt {
		font-weight: 400;
		color: var(--color-text-secondary);
	}
	.mrow {
		display: grid;
		grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
		gap: 8px;
	}
	.mrow button {
		grid-column: 1 / -1;
		justify-self: start;
	}
	.pv {
		padding: 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		display: grid;
		gap: 8px;
	}
	.pv h3 {
		margin: 0;
		font: 600 14px/20px var(--font-sans);
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	td,
	th {
		padding: 6px 0;
		border-bottom: var(--border-width) solid var(--color-border);
		text-align: left;
	}
	.r {
		text-align: right;
	}
	.tot th,
	.tot td {
		font-weight: 600;
	}
	.warn {
		display: flex;
		gap: 6px;
		align-items: center;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-warning, var(--color-text-strong));
	}
</style>
