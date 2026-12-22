<script lang="ts">
	import { INDEX_QUICK_PERIODS, MAIN_REPORT_IDS, REPORT_GROUP_ICON, REPORT_GROUP_LABEL, REPORT_GROUP_ORDER, REPORT_PERIOD_LABEL } from '#lib/umum/labels';
	import { mainReports, periodLabel, periodParams } from '#lib/umum/report';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();

	// svelte-ignore state_referenced_locally
	let from = $state(data.from);
	// svelte-ignore state_referenced_locally
	let to = $state(data.to);
	let q = $state('');

	const needle = $derived(q.trim().toLowerCase());
	const filtering = $derived(needle.length > 0);

	const shown = $derived(
		data.catalog.filter(
			(r) => !needle || `${r.title} ${r.description} ${REPORT_GROUP_LABEL[r.group] ?? r.group}`.toLowerCase().includes(needle)
		)
	);
	const sections = $derived(
		[...REPORT_GROUP_ORDER, ...new Set(data.catalog.map((r) => r.group).filter((g) => !REPORT_GROUP_ORDER.includes(g)))]
			.map((g) => ({ group: g, items: shown.filter((r) => r.group === g) }))
			.filter((s) => s.items.length > 0)
	);

	// Laporan Utama (TODO(design)): tetap juga tampil di kelompoknya; disembunyikan saat mencari agar hasil tidak dobel.
	const mains = $derived(filtering ? [] : mainReports(data.catalog, MAIN_REPORT_IDS));

	const qs = $derived(periodParams({ period: data.period, from: data.from, to: data.to }).toString());
	const activeLabel = $derived(periodLabel(data.from, data.to));
</script>

<PageHeader title="Pusat Laporan" subtitle="Semua laporan mendukung rentang tanggal bebas, cetak, PDF, Excel, dan CSV." />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data dummy.</strong> Data asli katalog laporan belum ada, jadi daftar di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.invalidRange}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<!-- TODO(design): teks galat rentang tanggal belum ada di DESIGN.md -->
		<span>Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan Bulan Ini.</span>
	</p>
{/if}

{#if data.loadError}
	<Card pad={false}>
		<EmptyState icon="circle-alert" title="Laporan tidak dapat dimuat" description={data.loadError}>
			<a class="retry" href="/reports?{qs}">Coba lagi</a>
		</EmptyState>
	</Card>
{:else}
	<Card>
		<form class="period" method="GET" action="/reports">
			<label>Tanggal Mulai <input type="date" name="from" bind:value={from} required /></label>
			<label>Tanggal Akhir <input type="date" name="to" bind:value={to} required /></label>
			<button type="submit" class="apply">Pakai Periode</button>
		</form>
		<div class="quick" role="group" aria-label="Periode cepat">
			{#each INDEX_QUICK_PERIODS as p (p)}
				<a href="/reports?period={p}" class:on={data.period === p} aria-current={data.period === p ? 'true' : undefined}>{REPORT_PERIOD_LABEL[p]}</a>
			{/each}
		</div>
		<p class="active">
			Periode aktif: <strong>{activeLabel}</strong>
			<span class="muted">· berlaku untuk laporan yang Anda buka berikutnya.</span>
		</p>
	</Card>

	<form class="search" role="search" onsubmit={(e) => e.preventDefault()}>
		<Icon name="search" size={18} />
		<input type="search" bind:value={q} placeholder="Cari laporan… (mis. piutang, bobot, mitra)" aria-label="Cari laporan" />
	</form>

	<div class="body" aria-live="polite">
		{#if data.catalog.length === 0}
			<Card pad={false}>
				<EmptyState icon="chart-column" title="Belum ada laporan untuk ditampilkan" description="Akun Anda belum punya hak akses ke laporan mana pun. Hubungi admin farm bila Anda memerlukannya." />
			</Card>
		{:else if sections.length === 0}
			<Card pad={false}>
				<EmptyState icon="chart-column" title="Tidak ada laporan yang cocok" description="Coba kata lain, misalnya piutang, bobot, atau mitra." />
			</Card>
		{:else}
			{#if mains.length}
				<section class="group main" aria-labelledby="g-main">
					<div class="g-head">
						<h2 id="g-main">Laporan Utama</h2>
						<span class="count">Paling sering dipakai</span>
					</div>
					<div class="grid">
						{#each mains as r (r.id)}
							<a class="rep" href="/reports/{r.id}?{qs}">
								<span class="ico"><Icon name={REPORT_GROUP_ICON[r.group] ?? 'chart-column'} size={22} /></span>
								<span class="txt">
									<strong>{r.title}</strong>
									<span>{r.description}</span>
								</span>
							</a>
						{/each}
					</div>
				</section>
			{/if}
			{#each sections as s (s.group)}
				<section class="group" aria-labelledby="g-{s.group}">
					<div class="g-head">
						<h2 id="g-{s.group}">{REPORT_GROUP_LABEL[s.group] ?? s.group}</h2>
						<span class="count">{s.items.length} laporan</span>
					</div>
					<div class="grid">
						{#each s.items as r (r.id)}
							<a class="rep" href="/reports/{r.id}?{qs}">
								<span class="ico"><Icon name={REPORT_GROUP_ICON[r.group] ?? 'chart-column'} size={22} /></span>
								<span class="txt">
									<strong>{r.title}</strong>
									<span>{r.description}</span>
								</span>
							</a>
						{/each}
					</div>
				</section>
			{/each}
			<p class="foot">
				{filtering ? `${shown.length} laporan cocok` : `${data.catalog.length} laporan tersedia untuk Anda`}
			</p>
		{/if}
	</div>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.period {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 12px;
	}
	.period label {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
	}
	input[type='date'] {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 400 14px/20px var(--font-sans);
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
	.quick {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		width: fit-content;
		max-width: 100%;
		margin-top: 16px;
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
	.active {
		margin: 12px 0 0;
		font: 400 14px/20px var(--font-sans);
	}
	.muted {
		color: var(--color-text-secondary);
	}
	.search {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 16px 0;
		padding: 0 12px;
		min-height: var(--size-control);
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		color: var(--color-text-secondary);
	}
	.search:focus-within {
		outline: 2px solid var(--color-brand-600);
		border-color: var(--color-brand-600);
	}
	.search input {
		flex: 1;
		min-width: 0;
		height: 38px;
		border: 0;
		background: transparent;
		font: 400 15px/20px var(--font-sans);
		color: var(--color-text);
	}
	.search input:focus {
		outline: none;
	}
	.body {
		display: grid;
		gap: 24px;
	}
	.g-head {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 12px;
	}
	h2 {
		margin: 0;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.count {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.grid {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 720px) {
		.grid {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	@media (min-width: 1100px) {
		.grid {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	.rep {
		display: flex;
		gap: 12px;
		align-items: flex-start;
		min-height: 64px;
		padding: 14px 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		box-shadow: var(--shadow-card);
		color: inherit;
		text-decoration: none;
	}
	.rep:hover {
		border-color: var(--color-brand-600);
	}
	.rep:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
	}
	.ico {
		flex: none;
		display: grid;
		place-items: center;
		width: 40px;
		height: 40px;
		border-radius: var(--radius-control);
		background: var(--color-brand-100);
		color: var(--color-brand-700);
	}
	.txt {
		display: grid;
		gap: 2px;
		min-width: 0;
	}
	.txt strong {
		font: 600 15px/20px var(--font-sans);
	}
	.txt span {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	/* Laporan Utama: judul berwarna merek + kartu berlatar tint agar menonjol dari kelompok di bawahnya. */
	.main h2 {
		color: var(--color-brand-700);
	}
	.main .rep {
		background: var(--color-brand-tint);
		border-color: var(--color-brand-line);
	}
	.main .rep:hover {
		border-color: var(--color-brand-600);
	}
	.main .ico {
		background: var(--color-brand-600);
		color: var(--color-on-brand);
	}
	.foot {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>
