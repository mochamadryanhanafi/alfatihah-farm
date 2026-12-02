<script lang="ts">
	import { goto } from '$app/navigation';
	import { weight } from '#lib/format/index';
	import { REASON_LABEL } from '#lib/gudang/labels';
	import GField from '#lib/gudang/ui/GField.svelte';
	import GForm from '#lib/gudang/ui/GForm.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import '#lib/gudang/gudang.css';

	let { data, form } = $props();

	type Cand = { id: string; label: string; sublabel?: string | null; disabled?: boolean; meta?: { last_weight_g?: number; pen_id?: string } };
	const cands = $derived(data.candidates as Cand[]);

	// svelte-ignore state_referenced_locally
	let date = $state(form?.values?.slaughter_date ?? data.today);
	// svelte-ignore state_referenced_locally
	let reason = $state(form?.values?.reason ?? data.reason);
	// svelte-ignore state_referenced_locally
	let picked = $state<string[]>(form?.values?.livestock_ids ? form.values.livestock_ids.split(',').filter(Boolean) : []);
	let q = $state('');
	let pen = $state('');

	// Saring langsung (tanpa muat ulang): eartag dan kandang.
	const shown = $derived(
		cands.filter((c) => (!q.trim() || c.label.toLowerCase().includes(q.trim().toLowerCase())) && (!pen || c.meta?.pen_id === pen))
	);
	const chosen = $derived(cands.filter((c) => picked.includes(c.id)));
	const totalG = $derived(chosen.reduce((a, c) => a + (c.meta?.last_weight_g ?? 0), 0));
	const toggle = (id: string, on: boolean) => (picked = on ? [...new Set([...picked, id])] : picked.filter((x) => x !== id));

	// Alasan menentukan himpunan ternak yang boleh dipilih (sakit/karantina ikut bila Sakit) → muat ulang daftar.
	function changeReason(v: string) {
		reason = v;
		if (v !== data.reason) goto(`/slaughter/new?reason=${v}`);
	}
	const penOpts = $derived([{ value: '', label: 'Semua kandang' }, ...data.pens.map((p: { id: string; label: string }) => ({ value: p.id, label: p.label }))]);
</script>

<svelte:head><title>Jadwalkan Potong · AFMS</title></svelte:head>

<a class="g-back" href="/slaughter">← Kembali</a>
<PageHeader title="Jadwalkan Potong" />

<GForm result={form} idem={data.idem} submitLabel="Simpan Jadwal" cancelHref="/slaughter">
	{#snippet children({ errors })}
		<Card>
			<h2 class="g-card-title">Jadwal</h2>
			<div class="g-form-grid">
				<GField name="slaughter_date" type="date" label="Tanggal Potong" bind:value={date} error={errors.slaughter_date} />
				<GField
					name="reason"
					type="select"
					label="Alasan Potong"
					options={Object.entries(REASON_LABEL).map(([value, label]) => ({ value, label }))}
					error={errors.reason}
					bind:value={reason}
					oninput={() => queueMicrotask(() => changeReason(reason))}
				/>
				<GField name="note" type="textarea" label="Catatan" optional wide value={form?.values?.note ?? ''} error={errors.note} />
			</div>
		</Card>

		<Card pad={false}>
			<div class="g-card-head"><h2 class="g-card-title">Pilih Ternak</h2></div>
			<div class="filters">
				<input type="search" class="srch" placeholder="Cari eartag…" aria-label="Cari eartag" bind:value={q} />
				<select aria-label="Kandang" bind:value={pen}>
					{#each penOpts as o (o.value)}<option value={o.value}>{o.label}</option>{/each}
				</select>
			</div>
			{#if errors.livestock_ids}<p class="err" role="alert">{errors.livestock_ids}</p>{/if}
			{#if cands.length === 0}
				<EmptyState icon="circle-alert" title="Tidak ada ternak yang tersedia untuk dipotong" description="Ternak yang sudah masuk batch aktif atau terkunci tidak tampil di sini." />
			{:else if shown.length === 0}
				<EmptyState icon="circle-alert" title="Tidak ada ternak yang cocok" description="Ubah pencarian atau kandang." />
			{:else}
				<ul class="list">
					{#each shown as c (c.id)}
						<li>
							<label class:dim={c.disabled}>
								<input type="checkbox" name="livestock_ids" value={c.id} checked={picked.includes(c.id)} disabled={c.disabled} onchange={(e) => toggle(c.id, e.currentTarget.checked)} aria-invalid={errors.livestock_ids ? 'true' : undefined} />
								<span><strong>{c.label}</strong> <span class="g-muted">{c.sublabel ?? ''}</span></span>
								<span class="g-muted w">{c.meta?.last_weight_g ? weight(c.meta.last_weight_g) : ''}</span>
							</label>
						</li>
					{/each}
				</ul>
			{/if}
			<p class="g-muted bar" aria-live="polite">{chosen.length} ekor dipilih · total bobot terakhir {weight(totalG)}</p>
		</Card>
	{/snippet}
</GForm>

<style>
	.filters {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		padding: 12px 16px;
	}
	.srch,
	select {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
	}
	.srch {
		flex: 1;
		min-width: 180px;
	}
	.list {
		margin: 0;
		padding: 0 16px;
		list-style: none;
		max-height: 420px;
		overflow: auto;
	}
	.list label {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 44px;
		font: 400 14px/20px var(--font-sans);
	}
	.list input {
		width: 20px;
		height: 20px;
	}
	.dim {
		opacity: 0.55;
	}
	.w {
		margin-left: auto;
	}
	.bar {
		margin: 0;
		padding: 12px 16px;
		position: sticky;
		bottom: 0;
		background: var(--color-surface);
		border-top: var(--border-width) solid var(--color-border);
	}
	.err {
		margin: 0;
		padding: 0 16px 8px;
		color: var(--color-danger);
		font: 400 13px/18px var(--font-sans);
	}
</style>
