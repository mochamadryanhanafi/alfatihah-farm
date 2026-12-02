<script lang="ts">
	import Field from './Field.svelte';
	import { PARTNER_SCHEME_LABEL } from '../labels';
	import type { PartnerLivestock } from '../types';
	import './form.css';

	// Isian kontrak mitra (Tambah/Ubah). Skema selalu = skema mitra (07 §6.14.2), jadi hanya ditampilkan.
	let {
		errors,
		scheme,
		edit = false,
		initial,
		livestock = []
	}: {
		errors: Record<string, string>;
		scheme: string;
		edit?: boolean;
		initial?: { start_date?: string; end_date?: string; first?: number | null; second?: number | null; note?: string | null };
		livestock?: PartnerLivestock[];
	} = $props();

	const profitSharing = $derived(scheme === 'profit_sharing');
	// Galat ternak per butir: `livestock_ids.{n}` / `add_livestock_ids.{n}`.
	const livestockErrors = $derived(Object.entries(errors).filter(([k]) => /livestock_ids(\.\d+)?$/.test(k)).map(([, m]) => m));
</script>

<div class="kf-grid two">
	<input type="hidden" name="scheme" value={scheme} />
	<Field label="Skema">
		{#snippet children(a)}
			<input class="kf-input" id={a.id} type="text" value={PARTNER_SCHEME_LABEL[scheme] ?? scheme} readonly aria-readonly="true" />
		{/snippet}
	</Field>
	{#if profitSharing}
		<!-- TODO(design): pihak "pertama" dan "kedua" belum dinyatakan di kontrak (06 §6 no. 14); label netral dipakai. -->
		<Field label="Rasio Bagi Hasil (pertama : kedua)" error={errors.share_ratio} hint="Jumlah kedua angka harus 100.">
			{#snippet children(a)}
				<div class="ratio">
					<input class="kf-input" id={a.id} name="ratio_first" type="text" inputmode="numeric" aria-label="Rasio pihak pertama" value={initial?.first ?? ''} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
					<span aria-hidden="true">:</span>
					<input class="kf-input" name="ratio_second" type="text" inputmode="numeric" aria-label="Rasio pihak kedua" value={initial?.second ?? ''} aria-invalid={a.invalid ? 'true' : undefined} />
				</div>
			{/snippet}
		</Field>
	{/if}
	{#if !edit}
		<Field label="Tanggal Mulai" error={errors.start_date}>
			{#snippet children(a)}
				<input class="kf-input" id={a.id} name="start_date" type="date" value={initial?.start_date ?? ''} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
			{/snippet}
		</Field>
	{/if}
	<Field label="Tanggal Akhir" error={errors.end_date}>
		{#snippet children(a)}
			<input class="kf-input" id={a.id} name="end_date" type="date" value={initial?.end_date ?? ''} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
		{/snippet}
	</Field>
	<Field label="Catatan" optional wide error={errors.note}>
		{#snippet children(a)}
			<textarea class="kf-textarea" id={a.id} name="note" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>{initial?.note ?? ''}</textarea>
		{/snippet}
	</Field>
	<div class="wide">
		<fieldset>
			<legend>{edit ? 'Tambah ternak ke kontrak' : 'Ternak kontrak'} <span class="opt">(opsional)</span></legend>
			{#if livestock.length === 0}
				<p class="kf-muted">Tidak ada ternak mitra yang masih di stok.</p>
			{:else}
				<div class="list">
					{#each livestock as l (l.livestock_id)}
						<label class="kf-check"><input type="checkbox" name={edit ? 'add_livestock_ids' : 'livestock_ids'} value={l.livestock_id} /> {l.eartag}{l.pen_name ? ` · ${l.pen_name}` : ''}</label>
					{/each}
				</div>
			{/if}
			{#each livestockErrors as m (m)}<p class="err" role="alert">{m}</p>{/each}
		</fieldset>
	</div>
</div>

<style>
	.ratio {
		display: grid;
		grid-template-columns: 1fr auto 1fr;
		align-items: center;
		gap: 8px;
	}
	fieldset {
		margin: 0;
		padding: 0;
		border: 0;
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
	.list {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
		max-height: 180px;
		overflow: auto;
	}
	.err {
		margin: 4px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
</style>
