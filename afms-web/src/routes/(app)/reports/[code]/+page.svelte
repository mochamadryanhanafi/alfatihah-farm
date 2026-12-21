<script lang="ts">
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import { useAsyncExport } from '#lib/impor/helpers';
	import { navigating } from '$app/state';
	import { EXPORT_LABEL, REPORT_PERIOD_LABEL, REPORT_QUICK_PERIODS } from '#lib/umum/labels';
	import { cellTone, formatValue, isNumericType, periodLabel, periodParams, rowCountText, truncatedText } from '#lib/umum/report';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import type { ReportKpi } from '#lib/umum/types';

	let { data, form } = $props();

	const r = $derived(data.result);
	const loading = $derived(Boolean(navigating.to));
	const base = $derived(`/reports/${encodeURIComponent(data.id)}`);
	const title = $derived(r?.title ?? data.item?.title ?? 'Laporan');
	const periodText = $derived(r ? periodLabel(r.period_from, r.period_to) : '');

	// Isian tanggal menampilkan rentang efektif; dikirim → periode custom.
	// svelte-ignore state_referenced_locally
	let from = $state(data.result?.period_from ?? '');
	// svelte-ignore state_referenced_locally
	let to = $state(data.result?.period_to ?? '');
	$effect(() => {
		from = data.result?.period_from ?? data.q.from ?? '';
		to = data.result?.period_to ?? data.q.to ?? '';
	});

	function href(extra: Record<string, string | null>): string {
		const p = new URLSearchParams();
		for (const [k, v] of Object.entries(data.q.filters)) p.set(k, v);
		const pp = periodParams(data.q);
		for (const [k, v] of pp) p.set(k, v);
		for (const [k, v] of Object.entries(extra)) {
			if (v === null) p.delete(k);
			else p.set(k, v);
		}
		return `${base}?${p}`;
	}
	const periodHref = (key: string) => {
		const p = new URLSearchParams(data.q.filters);
		p.set('period', key);
		return `${base}?${p}`;
	};
	const exportQs = $derived(href({}).split('?')[1] ?? '');

	const kpiTone = (k: ReportKpi) => (k.tone === 'danger' || k.tone === 'warning' || k.tone === 'success' ? k.tone : 'neutral');
	const kpiValue = (k: ReportKpi) => formatValue(k.value as number | string | boolean | null, k.type);

	const toneClass = (t: string | null) => (t ? `t-${t}` : '');
</script>

<PageHeader title={title} subtitle={data.item?.description} />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data dummy.</strong> Data asli laporan belum ada, jadi periode, angka, dan baris di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.invalidRange}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<!-- TODO(design): teks galat rentang tanggal belum ada di DESIGN.md -->
		<span>Rentang tanggal tidak valid: tanggal mulai dan akhir harus diisi, dan tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan Bulan Ini.</span>
	</p>
{/if}
{#if form?.exportError}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>{form.exportError}</span>
	</p>
{/if}

{#if data.loadError}
	<Card pad={false}>
		<EmptyState icon="circle-alert" title="Laporan tidak dapat dimuat" description={data.loadError}>
			<a class="retry" href={href({})}>Coba lagi</a>
		</EmptyState>
	</Card>
{:else if data.sampleMissing}
	<Card pad={false}>
		<EmptyState icon="chart-column" title="Contoh data belum tersedia untuk laporan ini" description="Data asli laporan belum ada dan hanya beberapa laporan yang punya data dummy.">
			<a class="retry" href="/reports?{periodParams(data.q)}">Kembali ke Pusat Laporan</a>
		</EmptyState>
	</Card>
{:else if r}
	<div class="page" class:loading aria-busy={loading}>
		<Card>
			<form class="filters" method="GET" action={base}>
				{#if !from && !to}<input type="hidden" name="period" value={data.q.period} />{/if}
				<label>Tanggal Mulai <input type="date" name="from" bind:value={from} /></label>
				<label>Tanggal Akhir <input type="date" name="to" bind:value={to} /></label>
				{#each r.filters as f (f.key)}
					{@const sel = data.q.filters[f.key] ?? ''}
					{#if f.type === 'lookup'}
						{#if data.lookups[f.key]}
							<label>
								{f.label}
								<select name={f.key}>
									<option value="">Semua</option>
									{#each data.lookups[f.key] ?? [] as o (o.id)}
										<option value={o.id} selected={sel === o.id} disabled={o.disabled}>{o.label}{o.sublabel ? ` · ${o.sublabel}` : ''}</option>
									{/each}
								</select>
								{#if f.help}<span class="help">{f.help}</span>{/if}
							</label>
						{:else}
							<!-- TODO(design): teks saringan lookup yang daftar pilihannya belum dapat dimuat -->
							<p class="unavail" role="status">Saringan {f.label} belum tersedia: daftar pilihan belum dapat dimuat.</p>
						{/if}
					{:else if f.type === 'boolean'}
						<label>
							{f.label}
							<select name={f.key}>
								<option value="">Semua</option>
								<option value="true" selected={sel === 'true'}>Ya</option>
								<option value="false" selected={sel === 'false'}>Tidak</option>
							</select>
							{#if f.help}<span class="help">{f.help}</span>{/if}
						</label>
					{:else}
						<label>
							{f.label}
							<select name={f.key}>
								<option value="">Semua</option>
								{#each f.options as o (o.value)}
									<option value={o.value} selected={sel === o.value}>{o.label}</option>
								{/each}
							</select>
							{#if f.help}<span class="help">{f.help}</span>{/if}
						</label>
					{/if}
				{/each}
				<div class="act">
					<button type="submit" class="apply">Tampilkan</button>
					<a href={base} class="reset">Reset Filter</a>
				</div>
			</form>
			{#if r.active_filters.length}
				<ul class="chips" aria-label="Saringan aktif">
					{#each r.active_filters as a (a.key)}
						<li>
							<a href={href({ [a.key]: null })} aria-label="Hapus saringan {a.label}: {a.value_label}">
								{a.label}: {a.value_label} <Icon name="x" size={14} />
							</a>
						</li>
					{/each}
				</ul>
			{/if}
		</Card>

		<div class="quick" role="group" aria-label="Periode cepat">
			{#each REPORT_QUICK_PERIODS as p (p)}
				<a href={periodHref(p)} class:on={data.q.period === p} aria-current={data.q.period === p ? 'true' : undefined}>{REPORT_PERIOD_LABEL[p]}</a>
			{/each}
		</div>

		<div class="outputs">
			{#if r.export?.formats.some((f) => f.format === 'pdf')}
				<!-- Cetak = PDF buatan server (kop farm + logo) di tab baru; bukan cetak halaman browser. Tanpa use:enhance agar
				     formulir dikirim biasa ke tab baru dan pengalihan ke berkas PDF terjadi di sana. -->
				<form method="POST" action="?/print&{exportQs}" target="_blank" class="print-form">
					<button type="submit" class="out">Cetak Laporan</button>
				</form>
			{:else}
				<button type="button" class="out" onclick={() => window.print()}>Cetak Laporan</button>
			{/if}
			{#if r.export}
				<!-- Excel/CSV besar -> export-jobs (asinkron, polling /jobs/{id}); selebihnya ekspor langsung. -->
				<ExportButtons
					formats={r.export.formats.map((f) => ({ format: f.format, label: EXPORT_LABEL[f.format] ?? f.format, action: `?/${useAsyncExport(f.format, r.total_row_count) ? 'exportAsync' : 'export'}&${exportQs}` }))}
				/>
			{/if}
			<span class="range">Periode {periodText}</span>
		</div>

		{#if r.kpis.length}
			<div class="kpis">
				{#each r.kpis as k (k.key)}
					<StatCard label={k.label} value={kpiValue(k)} sub={k.sub ?? undefined} tone={kpiTone(k)} />
				{/each}
			</div>
		{/if}

		{#if r.is_truncated}
			<p class="banner warn" role="status">
				<Icon name="circle-alert" size={20} />
				<span>{truncatedText(r.row_count, r.total_row_count)}</span>
			</p>
		{/if}

		<Card pad={false}>
			{#if r.rows.length === 0}
				<EmptyState icon="chart-column" title="Tidak ada data pada periode/filter ini." />
			{:else}
				<div class="scroll">
					<table>
						<thead>
							<tr>
								<th scope="col" class="no">No</th>
								{#each r.columns as c, i (c.key)}
									<th scope="col" class:num={isNumericType(c.type)} class:first={i === 0} style={c.width ? `min-width:${c.width}px` : undefined}>{c.label}</th>
								{/each}
							</tr>
						</thead>
						<tbody>
							{#each r.rows as row, ri (ri)}
								<tr>
									<td class="no">{ri + 1}</td>
									{#each r.columns as c, i (c.key)}
										{@const v = row.cells[i]}
										<td class:num={isNumericType(c.type)} class:first={i === 0} class="{toneClass(cellTone(c, v, row.tones))} {cellTone(c, v, row.tones) ? 'strong' : ''}">{formatValue(v, c.type, c) || '—'}</td>
									{/each}
								</tr>
							{/each}
						</tbody>
						{#if r.totals}
							<tfoot>
								<tr>
									<th scope="row" class="no">Total</th>
									{#each r.columns as c, i (c.key)}
										<td class:num={isNumericType(c.type)} class:first={i === 0}>{formatValue(r.totals[i], c.type, c)}</td>
									{/each}
								</tr>
							</tfoot>
						{/if}
					</table>
				</div>
			{/if}
			<p class="foot">{rowCountText(r)}</p>
		</Card>
	</div>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.banner.warn {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
		color: var(--color-warning);
	}
	.page {
		display: grid;
		gap: 12px;
		transition: opacity 0.15s;
	}
	.page.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.filters {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 12px;
	}
	.filters label {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.filters input,
	.filters select {
		min-height: var(--size-control);
		max-width: 260px;
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
	}
	.help {
		max-width: 260px;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.unavail {
		margin: 0;
		align-self: center;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.act {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.apply,
	.retry {
		min-height: var(--size-control);
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border: 0;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
	}
	.reset {
		font: 500 14px/20px var(--font-sans);
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin: 12px 0 0;
		padding: 0;
		list-style: none;
	}
	.chips a {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		min-height: 36px;
		padding: 0 12px;
		border: var(--border-width) solid var(--color-brand-600);
		border-radius: 18px;
		background: var(--color-brand-100);
		color: var(--color-brand-700);
		font: 600 13px/18px var(--font-sans);
		text-decoration: none;
	}
	.quick {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		width: fit-content;
		max-width: 100%;
		padding: 4px;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.quick a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.quick a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
		box-shadow: var(--shadow-card);
	}
	.outputs {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px;
	}
	.print-form {
		display: contents;
	}
	.out {
		min-height: var(--size-control);
		padding: 0 14px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.out:disabled {
		opacity: 0.6;
		cursor: not-allowed;
	}
	.range {
		margin-left: auto;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.kpis {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	@media (min-width: 900px) {
		.kpis {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.scroll {
		max-height: 70vh;
		overflow: auto;
	}
	table {
		border-collapse: separate;
		border-spacing: 0;
		min-width: 100%;
		font: 400 13px/18px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	th,
	td {
		padding: 11px 10px;
		white-space: nowrap;
		text-align: left;
		border-bottom: var(--border-width) solid var(--color-border);
		background: var(--color-surface);
	}
	thead th {
		position: sticky;
		top: 0;
		z-index: 2;
		background: var(--color-surface-muted);
		color: var(--color-text-strong);
		font: 600 12px/18px var(--font-sans);
	}
	.num {
		text-align: right;
	}
	.no {
		position: sticky;
		left: 0;
		z-index: 1;
		min-width: 56px;
		text-align: right;
		color: var(--color-text-secondary);
	}
	thead th.no {
		z-index: 3;
	}
	.first {
		position: sticky;
		left: 56px;
		z-index: 1;
		border-right: var(--border-width) solid var(--color-border);
		font-weight: 600;
	}
	thead th.first {
		z-index: 3;
	}
	tfoot th,
	tfoot td {
		position: static;
		background: var(--color-bg);
		border-top: 1px solid var(--color-input-border);
		font-weight: 700;
	}
	tfoot .no,
	tfoot .first {
		position: sticky;
	}
	.strong {
		font-weight: 600;
	}
	.t-danger {
		color: var(--color-danger);
	}
	.t-warning {
		color: var(--color-warning);
	}
	.t-success {
		color: var(--color-success);
	}
	.t-info {
		color: var(--color-info);
	}
	.t-neutral {
		color: var(--color-text-secondary);
	}
	.foot {
		margin: 0;
		padding: 10px 12px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	@media print {
		.scroll {
			max-height: none;
			overflow: visible;
		}
	}
</style>
