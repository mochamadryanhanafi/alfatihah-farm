<script lang="ts">
	import Field from './Field.svelte';
	import { CLAIM_KIND_LABEL, LEDGER_DIRECTION_LABEL } from '../labels';
	import type { PartnerContract, PartnerLivestock } from '../types';
	import './form.css';

	// Isian klaim mitra (Tambah/Ubah) — 07 §6.14.3. Nominal 💰: komponen ini hanya dirender untuk pemegang finance.view.
	let {
		errors,
		today,
		contracts = [],
		livestock = [],
		initial
	}: {
		errors: Record<string, string>;
		today: string;
		contracts?: PartnerContract[];
		livestock?: PartnerLivestock[];
		initial?: { kind?: string; direction?: string; amount?: number; date?: string; description?: string; contract_id?: string; livestock_id?: string };
	} = $props();
</script>

<div class="kf-grid two">
	<Field label="Jenis Klaim" error={errors.kind}>
		{#snippet children(a)}
			<select class="kf-select" id={a.id} name="kind" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
				<option value="">Pilih jenis</option>
				{#each Object.entries(CLAIM_KIND_LABEL) as [k, l] (k)}<option value={k} selected={k === initial?.kind}>{l}</option>{/each}
			</select>
		{/snippet}
	</Field>
	<Field label="Arah" error={errors.direction}>
		{#snippet children(a)}
			<select class="kf-select" id={a.id} name="direction" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
				<option value="">Pilih arah</option>
				{#each Object.entries(LEDGER_DIRECTION_LABEL) as [k, l] (k)}<option value={k} selected={k === initial?.direction}>{l}</option>{/each}
			</select>
		{/snippet}
	</Field>
	<Field label="Nominal (Rp)" error={errors.amount}>
		{#snippet children(a)}
			<input class="kf-input" id={a.id} name="amount" type="text" inputmode="numeric" autocomplete="off" placeholder="Contoh: 250000" value={initial?.amount ?? ''} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
		{/snippet}
	</Field>
	<Field label="Tanggal Kejadian" error={errors.date}>
		{#snippet children(a)}
			<input class="kf-input" id={a.id} name="date" type="date" max={today} value={initial?.date ?? today} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
		{/snippet}
	</Field>
	<Field label="Keterangan" wide error={errors.description} hint="Maksimal 300 karakter.">
		{#snippet children(a)}
			<textarea class="kf-textarea" id={a.id} name="description" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>{initial?.description ?? ''}</textarea>
		{/snippet}
	</Field>
	<Field label="Kontrak" optional error={errors.contract_id}>
		{#snippet children(a)}
			<select class="kf-select" id={a.id} name="contract_id" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
				<option value="">Tanpa kontrak</option>
				{#each contracts as c (c.id)}<option value={c.id} selected={c.id === initial?.contract_id}>{c.number}</option>{/each}
			</select>
		{/snippet}
	</Field>
	<Field label="Ternak" optional error={errors.livestock_id}>
		{#snippet children(a)}
			<select class="kf-select" id={a.id} name="livestock_id" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
				<option value="">Tanpa ternak</option>
				{#each livestock as l (l.livestock_id)}<option value={l.livestock_id} selected={l.livestock_id === initial?.livestock_id}>{l.eartag}</option>{/each}
			</select>
		{/snippet}
	</Field>
</div>
