<script lang="ts">
	import { weight } from '#lib/format/index';
	import { kgToGrams } from '#lib/ternakform/forms';
	import Fld from '#lib/ternakform/Fld.svelte';
	import FormShell from '#lib/ternakform/FormShell.svelte';
	import LookupPicker from '#lib/ternakform/LookupPicker.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data, form } = $props();

	const v = $derived((form?.values ?? {}) as Record<string, string>);
	const err = $derived((form?.errors ?? {}) as Record<string, string>);

	// Baris yang sudah tersimpan pada percobaan sebelumnya (tetap terkunci; tidak dikirim ulang).
	// Dikumpulkan di klien (hasil validasi gagal tidak membawa `done`); di SSR/tanpa JS dibaca langsung dari hasil action.
	let doneKept = $state<string[]>([]);
	$effect(() => {
		if (form && 'done' in form && Array.isArray(form.done)) doneKept = form.done as string[];
	});
	const done = $derived([...new Set([...doneKept, ...(form && 'done' in form && Array.isArray(form.done) ? (form.done as string[]) : [])])]);

	// Pratinjau selisih terhadap bobot terakhir (hitungan lokal sementara; nilai resmi dari server).
	let kg = $state<Record<string, string>>({});
	function delta(id: string, last: number | null): string | null {
		const g = kgToGrams((kg[id] ?? v[`w_${id}`] ?? '').trim());
		if (g === null || g <= 0 || last === null) return null;
		const d = g - last;
		return `${d > 0 ? '+' : d < 0 ? '−' : ''}${weight(Math.abs(d))}`;
	}
	const loc = (r: { location: { pen_name: string; block_code: string | null } | null }) => (r.location ? [r.location.pen_name, r.location.block_code].filter(Boolean).join(' · ') : '—');
	const pending = $derived(data.rows.filter((r: { id: string }) => !done.includes(r.id)));
</script>

<PageHeader title="Timbang per Kandang / Blok" subtitle="Pilih kandang dan blok, muat daftar ternak, lalu isi bobot setiap ekor." />

<!-- Langkah 1: pilih tanggal, kandang, blok → muat daftar ternak (GET, sehingga bisa dibagikan/dimuat ulang). -->
<Card>
	<form method="GET" class="pick">
		<Fld label="Tanggal">
			{#snippet children({ id })}
				<input {id} name="date" type="date" max={data.today} value={data.date} />
			{/snippet}
		</Fld>
		<Fld label="Kandang" required>
			{#snippet children({ id })}
				<LookupPicker {id} name="pen_id" lookup="pens" value={data.penId} text={data.penText} placeholder="Cari kandang" />
			{/snippet}
		</Fld>
		<Fld label="Blok">
			{#snippet children({ id })}
				<LookupPicker {id} name="block_id" lookup="blocks" params={data.penId ? { pen_id: data.penId, with_occupancy: 'true' } : {}} value={data.blockId} text={data.blockText} placeholder={data.penId ? 'Semua blok' : 'Muat daftar dulu untuk memilih blok'} disabled={!data.penId} />
			{/snippet}
		</Fld>
		<div class="go"><Button type="submit" variant="secondary">Muat Daftar Ternak</Button></div>
	</form>
</Card>

{#if !data.penId}
	<EmptyState icon="scale" title="Pilih kandang untuk memulai" description="Setelah daftar ternak dimuat, isi bobot setiap ekor lalu simpan." />
{:else if data.loadError}
	<EmptyState icon="circle-alert" title="Daftar ternak tidak dapat dimuat" description={data.loadError}>
		<a class="retry" href="/weighings/new?pen_id={data.penId}&block_id={data.blockId}&date={data.date}">Coba lagi</a>
	</EmptyState>
{:else if data.rows.length === 0}
	<EmptyState icon="rabbit" title="Tidak ada ternak aktif di lokasi ini" description="Pilih kandang atau blok lain." />
{:else}
	<FormShell banner={form?.banner} extra={form?.extra} idem={data.idem} cancelHref="/weighings" submitLabel="Simpan Bobot">
		<input type="hidden" name="date" value={data.date} />
		{#if err.date}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {err.date}</p>{/if}
		{#each done as d (d)}<input type="hidden" name="done" value={d} />{/each}

		{#if data.truncated}
			<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Hanya 300 ternak pertama yang dimuat. Pilih blok untuk mempersempit.</span></p>
		{/if}
		{#if err._}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {err._}</p>{/if}

		<Card>
			<div class="meta">
				<Fld label="Petugas" error={err.officer_id}>
					{#snippet children({ id, describedby, invalid })}
						<LookupPicker {id} name="officer_id" lookup="employees" value={v.officer_id ?? data.officer?.id ?? ''} text={v.officer_id__label ?? data.officer?.name ?? ''} placeholder="Cari petugas" {describedby} {invalid} />
					{/snippet}
				</Fld>
				<p class="count">{pending.length} ternak · tanggal {data.date}</p>
			</div>
			<div class="scroll">
				<table>
					<thead>
						<tr><th>Eartag</th><th>Lokasi</th><th class="r">Bobot terakhir</th><th>Bobot sekarang (kg)</th><th class="r">Selisih (pratinjau)</th></tr>
					</thead>
					<tbody>
						{#each data.rows as r (r.id)}
							{@const saved = done.includes(r.id)}
							{@const e = err[`w_${r.id}`]}
							<tr class:saved>
								<td data-l="Eartag">
									<input type="hidden" name="row" value={r.id} />
									<input type="hidden" name="e_{r.id}" value={r.eartag} />
									<strong>{r.eartag}</strong>
								</td>
								<td data-l="Lokasi">{loc(r)}</td>
								<td data-l="Bobot terakhir" class="r">{r.last_weight_g === null ? '—' : weight(r.last_weight_g)}</td>
								<td data-l="Bobot sekarang (kg)">
									{#if saved}
										<span class="ok"><Icon name="circle-alert" size={16} /> Tersimpan</span>
									{:else}
										<input
											name="w_{r.id}"
											type="text"
											inputmode="decimal"
											autocomplete="off"
											aria-label="Bobot {r.eartag} (kg)"
											placeholder="kg"
											value={v[`w_${r.id}`] ?? ''}
											oninput={(ev) => (kg[r.id] = ev.currentTarget.value)}
											aria-invalid={e ? 'true' : undefined}
											aria-describedby={e ? `e-${r.id}` : undefined}
										/>
										{#if e}<p class="err" id="e-{r.id}" role="alert"><Icon name="circle-alert" size={16} /> {e}</p>{/if}
									{/if}
								</td>
								<td data-l="Selisih (pratinjau)" class="r">{delta(r.id, r.last_weight_g) ?? '—'}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
			<p class="hint">Baris yang dibiarkan kosong tidak ditimbang. Bobot di luar batas wajar ditolak server per ekor; perubahan &gt; 30% tetap tersimpan dengan peringatan.</p>
		</Card>
	</FormShell>
{/if}

<style>
	.pick {
		display: grid;
		gap: 16px;
		grid-template-columns: minmax(0, 1fr);
		align-items: end;
	}
	@media (min-width: 900px) {
		.pick {
			grid-template-columns: 200px minmax(0, 1fr) minmax(0, 1fr) auto;
		}
	}
	.go {
		display: flex;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: 16px;
		align-items: end;
		justify-content: space-between;
		margin-bottom: 12px;
	}
	.meta :global(.f) {
		min-width: min(320px, 100%);
	}
	.count {
		margin: 0;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.scroll {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	th {
		text-align: left;
		padding: 8px 10px;
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
		border-bottom: var(--border-width) solid var(--color-border);
		white-space: nowrap;
	}
	td {
		padding: 8px 10px;
		border-bottom: var(--border-width) solid var(--color-border);
		vertical-align: top;
	}
	.r {
		text-align: right;
	}
	td input[type='text'] {
		min-height: var(--size-control);
		width: 120px;
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		font: 400 14px/20px var(--font-sans);
		background: var(--color-surface);
	}
	td input[aria-invalid='true'] {
		border-color: var(--color-danger);
	}
	tr.saved {
		background: var(--color-success-bg);
	}
	.ok {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		color: var(--color-success);
		font-weight: 600;
	}
	.err {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 4px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	.hint {
		margin: 12px 0 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.banner {
		margin: 0;
	}
	.retry {
		min-height: var(--size-control);
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
	@media (max-width: 640px) {
		thead {
			display: none;
		}
		tr {
			display: grid;
			gap: 2px;
			padding: 8px 0;
			border-bottom: var(--border-width) solid var(--color-border);
		}
		td {
			display: flex;
			justify-content: space-between;
			gap: 12px;
			border: 0;
			padding: 4px 10px;
		}
		td::before {
			content: attr(data-l);
			color: var(--color-text-secondary);
			font-weight: 500;
		}
	}
</style>
