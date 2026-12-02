<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { tick } from 'svelte';
	import { ADJUSTMENT_KIND_LABEL } from '#lib/keuangan/labels';
	import Field from '#lib/keuangan/ui/Field.svelte';
	import '#lib/keuangan/ui/form.css';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();
	const v = $derived((form?.values as Record<string, string> | undefined) ?? data.values);
	const err = $derived((form?.fields ?? {}) as Record<string, string>);
	// svelte-ignore state_referenced_locally
	let idem = $state(data.idem);
	let busy = $state(false);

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

<PageHeader title="Ajukan Adjustment" subtitle="Koreksi dokumen di periode yang sudah ditutup. Mengajukan tidak mengubah angka apa pun." />

<form method="POST" use:enhance={onSubmit} oninput={() => (idem = crypto.randomUUID())} novalidate>
	<input type="hidden" name="idem" value={idem} />
	{#if form?.message}
		<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
	{/if}
	<Card>
		<h2 class="kf-sec">Data Adjustment</h2>
		<div class="kf-grid two">
			<Field label="Jenis" error={err.kind}>
				{#snippet children(a)}
					<select class="kf-select" id={a.id} name="kind" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
						<option value="">Pilih jenis</option>
						{#each Object.entries(ADJUSTMENT_KIND_LABEL) as [k, l] (k)}<option value={k} selected={k === v.kind}>{l}</option>{/each}
					</select>
				{/snippet}
			</Field>
			<!-- TODO(design): pemilih dokumen sumber di periode CLOSED belum ada di DESIGN.md; sementara dokumen dipilih dari Biaya (tombol Ajukan Adjustment) atau diisi ID-nya. -->
			<Field label="Dokumen Sumber" error={err.source_id} hint={data.sourceNumber ? `Dokumen ${data.sourceNumber}` : 'ID dokumen biaya/pendapatan di periode yang ditutup.'}>
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="source_id" type="text" autocomplete="off" value={v.source_id} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Tanggal Efektif" optional error={err.effective_date} hint="Bawaan hari ini; harus di periode yang masih terbuka.">
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="effective_date" type="date" max={data.today} value={v.effective_date} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Nominal Koreksi (Rp)" error={err.amount_delta} hint="Bertanda: positif menambah, negatif mengurangi (mis. -150000).">
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="amount_delta" type="text" inputmode="numeric" autocomplete="off" value={v.amount_delta} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Keterangan" optional wide error={err.description} hint="Maksimal 200 karakter.">
				{#snippet children(a)}
					<input class="kf-input" id={a.id} name="description" type="text" autocomplete="off" value={v.description} aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby} />
				{/snippet}
			</Field>
			<Field label="Alasan" wide error={err.reason}>
				{#snippet children(a)}
					<textarea class="kf-textarea" id={a.id} name="reason" rows="3" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>{v.reason}</textarea>
				{/snippet}
			</Field>
		</div>
	</Card>
	<div class="actions">
		<Button type="submit" {busy}>Ajukan Adjustment</Button>
		<Button variant="secondary" href="/period-locks/adjustments">Batal</Button>
	</div>
</form>

<style>
	form {
		display: grid;
		gap: 12px;
		max-width: 880px;
	}
	.banner {
		margin: 0;
	}
	.actions {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
</style>
