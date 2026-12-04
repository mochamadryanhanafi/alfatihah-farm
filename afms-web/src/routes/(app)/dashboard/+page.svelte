<script lang="ts">
	import { goto } from '$app/navigation';
	import { navigating } from '$app/state';
	import { bucketLabel, date, dateTime, percent, rupiah, weight } from '#lib/format/index';
	import { compactRupiah } from '#lib/dashboard/chart';
	import { CONDITION_LABEL, label, SEVERITY_LABEL, STATUS_LABEL } from '#lib/dashboard/labels';
	import { PERIODS } from '#lib/dashboard/period';
	import Badge from '#lib/ui/Badge.svelte';
	import BarChart from '#lib/ui/charts/BarChart.svelte';
	import Card from '#lib/ui/Card.svelte';
	import Donut from '#lib/ui/charts/Donut.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import HBarChart from '#lib/ui/charts/HBarChart.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const d = $derived(data.dashboard);
	const t = $derived(data.trends);
	const loading = $derived(Boolean(navigating.to));
	// svelte-ignore state_referenced_locally
	let from = $state(data.range.from);
	// svelte-ignore state_referenced_locally
	let to = $state(data.range.to);

	const subtitle = $derived(
		data.range.from === data.range.to ? `Periode: ${date(data.range.from)}` : `Periode: ${date(data.range.from)} – ${date(data.range.to)}`
	);
	const n = (v: number) => v.toLocaleString('id-ID');
	const sevTone = (s: string) => (s === 'important' ? 'danger' : s === 'warning' ? 'warning' : 'info');

	const hasAnyBlock = $derived(
		d && Boolean(d.population || d.intakes || d.conditions || d.operations || d.finance || d.slaughter_storage || d.latest_alerts || d.overdue_invoices)
	);

	function applyCustom(e: SubmitEvent) {
		e.preventDefault();
		goto(`/dashboard?period=custom&from=${from}&to=${to}`);
	}
</script>

<div class="hero">
	<PageHeader title="Dashboard" {subtitle} />
	<!-- Logo berlatar putih buram: ditaruh di atas permukaan putih (sama seperti halaman login). Dekoratif karena judul sudah ada. -->
	<a class="brandmark" href="/dashboard" aria-label="Alfatihah Farm"><img src="/brand/logo.png" alt="" width="140" height="53" /></a>
</div>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint dashboard belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.customInvalid}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<!-- TODO(design): teks galat rentang tanggal belum ada di DESIGN.md -->
		<span>Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan Bulan Ini.</span>
	</p>
{/if}

<div class="periods" role="group" aria-label="Periode">
	{#each PERIODS as p (p.key)}
		<a href={p.key === 'custom' ? `/dashboard?period=custom&from=${data.range.from}&to=${data.range.to}` : `/dashboard?period=${p.key}`} class:on={data.key === p.key} aria-current={data.key === p.key ? 'true' : undefined}>{p.label}</a>
	{/each}
</div>
{#if data.key === 'custom'}
	<form class="custom" onsubmit={applyCustom}>
		<label>Tanggal Mulai <input type="date" bind:value={from} required /></label>
		<label>Tanggal Akhir <input type="date" bind:value={to} required /></label>
		<button type="submit" class="apply">Terapkan</button>
	</form>
{/if}
<!-- TODO(design): panel filter (Farm, Kandang, Mitra, Customer, Jenis Ternak, Status) menunggu endpoint /v1/lookups/{name}. -->

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Dashboard tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href="/dashboard?period={data.key}">Coba lagi</a>
			</EmptyState>
		</Card>
	{:else if !hasAnyBlock}
		<Card pad={false}>
			<EmptyState icon="layout-dashboard" title="Belum ada ringkasan untuk ditampilkan" description="Akun Anda belum punya hak akses ke data dashboard. Hubungi admin farm bila Anda memerlukannya." />
		</Card>
	{:else if d}
		{#if d.population}
			{@const p = d.population}
			<h2 class="sec">Ringkasan Populasi</h2>
			<div class="grid4">
				<StatCard label="Total Ternak (di stok)" value={n(p.in_stock_count)} sub="Jantan {n(p.male_count)} · Betina {n(p.female_count)}" href="/animals" />
				<StatCard label="Ternak Aktif" value={n(p.active_count)} sub="Siap Potong {p.ready_to_slaughter_count === null ? '—' : n(p.ready_to_slaughter_count)}" href="/animals" />
				<StatCard label="Sakit & Dikarantina" value={n(p.sick_count)} sub="Dikarantina {n(p.quarantined_count)}" tone={p.sick_count > 0 ? 'warning' : 'neutral'} href="/quarantines" />
				<StatCard label="Ternak Keluar" value={n(p.exited_count)} sub="Terjual {n(p.sold_count)} + Dipotong {n(p.slaughtered_count)} · Mati {n(p.dead_count)}" href="/exits" />
			</div>
		{/if}

		{#if d.intakes || d.conditions}
			<div class="two">
				{#if d.intakes}
					{@const i = d.intakes}
					<Card>
						<div class="card-head"><h3>Ternak Masuk</h3><a href="/animals/incoming">Lihat semua</a></div>
						<div class="cols3">
							{#each [['Hari Ini', i.today], ['Minggu Ini', i.this_week], ['Bulan Ini', i.this_month]] as [lab, v] (lab)}
								{@const x = v as { head_count: number; initial_weight_g: number }}
								<div class="mini">
									<span class="mini-label">{lab}</span>
									<strong>{n(x.head_count)} ekor</strong>
									<span class="mini-sub">{weight(x.initial_weight_g)}</span>
								</div>
							{/each}
						</div>
						<p class="note">
							Supplier utama bulan ini:
							{#if i.top_supplier}<strong>{i.top_supplier.name}</strong> ({n(i.top_supplier.head_count)} ekor){:else}—{/if}
						</p>
					</Card>
				{/if}
				{#if d.conditions}
					{@const c = d.conditions}
					<Card>
						<div class="card-head"><h3>Kondisi Ternak</h3></div>
						<ul class="rows">
							{#each c.items as it (it.condition)}
								<li><Badge tone={it.condition === 'healthy' ? 'success' : it.condition === 'sick' ? 'danger' : 'neutral'}>{label(CONDITION_LABEL, it.condition)}</Badge><b>{n(it.count)}</b></li>
							{/each}
							<li class="sep"><Badge tone="warning">Dikarantina</Badge><b>{n(c.quarantined_count)}</b></li>
						</ul>
					</Card>
				{/if}
			</div>
		{/if}

		{#if d.operations}
			{@const o = d.operations}
			<h2 class="sec">Operasional</h2>
			<div class="grid4">
				{#if o.utilization_percent !== undefined}
					<StatCard label="Kandang" value={percent(o.utilization_percent)} sub="Kapasitas {n(o.capacity ?? 0)} · {n(o.pen_count ?? 0)} kandang" href="/barns" tone={o.utilization_percent >= 90 ? 'danger' : o.utilization_percent >= 75 ? 'warning' : 'neutral'} />
				{/if}
				{#if o.block_count !== undefined}
					<StatCard label="Blok" value={n(o.block_count)} sub="Kosong {n(o.empty_block_count ?? 0)}" href="/barns" />
				{/if}
				{#if o.weighed_today_count !== undefined}
					<StatCard label="Timbang Hari Ini" value={n(o.weighed_today_count)} sub="ekor ditimbang" href="/weighings" />
				{/if}
				{#if o.transferred_today_count !== undefined}
					<StatCard label="Mutasi Hari Ini" value={n(o.transferred_today_count)} sub="ekor dipindah" href="/transfers" />
				{/if}
			</div>
		{/if}

		{#if d.finance}
			{@const f = d.finance}
			<h2 class="sec">Keuangan</h2>
			<div class="grid4">
				<StatCard label="Pendapatan" value={rupiah(f.revenue_amount)} href="/revenues" />
				<StatCard label="Biaya" value={rupiah(f.expense_amount)} href="/costs" />
				<StatCard label="Laba" value={rupiah(f.profit_amount)} sub="Margin {percent(f.margin_percent)}" tone={f.profit_amount < 0 ? 'danger' : 'success'} href="/profitability" />
				<StatCard label="Piutang Customer" value={rupiah(f.receivable_amount)} href="/invoices?status=overdue" />
			</div>
		{/if}

		{#if d.slaughter_storage}
			{@const s = d.slaughter_storage}
			<h2 class="sec">Pemotongan & Gudang</h2>
			<div class="grid4">
				{#if s.slaughtered_count !== undefined}
					<StatCard label="Ternak Disembelih" value={n(s.slaughtered_count)} sub={s.yield_percent !== undefined ? `Rendemen ${percent(s.yield_percent)}` : undefined} href="/slaughter" />
				{/if}
				{#if s.carcass_count !== undefined}
					<StatCard label="Total Karkas" value={n(s.carcass_count)} sub="ekor di stok" href="/carcasses" />
				{/if}
				{#if s.cold_storage_stock_weight_g !== undefined}
					<StatCard label="Stok Cold Storage" value={weight(s.cold_storage_stock_weight_g)} sub={s.utilization_percent !== undefined ? `Utilisasi ${percent(s.utilization_percent)}` : undefined} href="/storages" />
				{/if}
				{#if s.near_expiry_count !== undefined}
					<StatCard label="Hampir Kedaluwarsa" value={n(s.near_expiry_count)} sub="Sudah kedaluwarsa {n(s.expired_count ?? 0)}" tone={(s.near_expiry_count ?? 0) + (s.expired_count ?? 0) > 0 ? 'warning' : 'neutral'} href="/lots" />
				{/if}
			</div>
		{/if}

		{#if t.finance_monthly || t.population_vs_capacity || t.status_composition || t.intake_exit}
			<h2 class="sec">Tren</h2>
			<div class="two eq">
				{#if t.finance_monthly}
					{@const m = t.finance_monthly}
					<Card>
						<div class="card-head"><h3>Pendapatan, Biaya & Laba — {m.length} Bulan</h3></div>
						<BarChart
							labels={m.map((x) => bucketLabel(x.month))}
							bars={[
								{ name: 'Pendapatan', color: 'var(--chart-3)', values: m.map((x) => x.revenue_amount) },
								{ name: 'Biaya', color: 'var(--chart-4)', values: m.map((x) => x.expense_amount) }
							]}
							line={{ name: 'Laba', color: 'var(--chart-1)', values: m.map((x) => x.profit_amount) }}
							format={rupiah}
							axisFormat={compactRupiah}
							caption="Pendapatan, biaya, dan laba per bulan"
						/>
					</Card>
				{/if}
				{#if t.population_vs_capacity}
					<Card>
						<div class="card-head"><h3>Populasi vs Kapasitas Kandang</h3></div>
						<HBarChart
							rows={t.population_vs_capacity.map((x) => ({ label: x.pen.name, value: x.population, max: x.capacity }))}
							color="var(--chart-2)"
							valueLabel="Populasi"
							trackLabel="Kapasitas"
							caption="Populasi dibanding kapasitas tiap kandang"
						/>
					</Card>
				{/if}
				{#if t.status_composition}
					{@const total = t.status_composition.reduce((a, x) => a + x.count, 0)}
					<Card>
						<div class="card-head"><h3>Komposisi Status Ternak</h3></div>
						<Donut
							slices={t.status_composition.map((x, i) => ({ label: label(STATUS_LABEL, x.status), value: x.count, color: `var(--chart-${(i % 5) + 1})` }))}
							centerValue={n(total)}
							centerLabel="ekor"
							caption="Komposisi status ternak"
						/>
					</Card>
				{/if}
				{#if t.intake_exit}
					{@const ie = t.intake_exit}
					<Card>
						<div class="card-head"><h3>Ternak Masuk & Keluar</h3></div>
						<BarChart
							labels={ie.points.map((x) => bucketLabel(x.bucket))}
							bars={[
								{ name: 'Masuk', color: 'var(--chart-3)', values: ie.points.map((x) => x.intake_count) },
								{ name: 'Keluar', color: 'var(--chart-1)', values: ie.points.map((x) => x.exit_count) }
							]}
							format={(v) => `${v} ekor`}
							axisFormat={(v) => String(v)}
							caption="Ternak masuk dan keluar pada periode"
						/>
					</Card>
				{/if}
			</div>
		{/if}

		{#if d.latest_alerts || d.overdue_invoices}
			<div class="two eq">
				{#if d.latest_alerts}
					<Card>
						<div class="card-head"><h3>Peringatan Terbaru</h3><a href="/notifications">Semua notifikasi</a></div>
						{#if d.latest_alerts.length === 0}
							<p class="note">Tidak ada peringatan.</p>
						{:else}
							<ul class="alerts">
								{#each d.latest_alerts as a (a.id)}
									<li class:read={a.is_read}>
										<Badge tone={sevTone(a.severity)}>{label(SEVERITY_LABEL, a.severity)}</Badge>
										<div>
											<strong>{a.title}</strong>
											<p>{a.message}</p>
											<time datetime={a.created_at}>{dateTime(a.created_at)}</time>
										</div>
									</li>
								{/each}
							</ul>
						{/if}
					</Card>
				{/if}
				{#if d.overdue_invoices}
					{@const oi = d.overdue_invoices}
					<Card>
						<div class="card-head"><h3>Invoice Jatuh Tempo</h3><a href="/invoices?status=overdue">Lihat semua</a></div>
						{#if oi.items.length === 0}
							<p class="note">Tidak ada invoice jatuh tempo.</p>
						{:else}
							<div class="tbl">
								<table>
									<thead>
										<tr><th>Invoice</th><th>Customer</th><th>Jatuh Tempo</th><th class="r">Sisa Tagihan</th></tr>
									</thead>
									<tbody>
										{#each oi.items as inv (inv.id)}
											<tr>
												<td data-label="Invoice"><a href="/invoices">{inv.number}</a></td>
												<td data-label="Customer">{inv.customer_name}</td>
												<td data-label="Jatuh Tempo">{date(inv.due_date)} <Badge tone="danger">{inv.days_overdue} hari</Badge></td>
												<td data-label="Sisa Tagihan" class="r">{rupiah(inv.outstanding_amount)}</td>
											</tr>
										{/each}
									</tbody>
								</table>
							</div>
						{/if}
					</Card>
				{/if}
			</div>
		{/if}
	{/if}
</div>

<style>
	.hero {
		display: flex;
		flex-wrap: wrap-reverse;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.brandmark {
		display: block;
		padding: 6px 10px;
		background: var(--color-surface);
		border-radius: var(--radius-card);
	}
	.brandmark img {
		display: block;
		width: 140px;
		height: auto;
		max-width: 100%;
	}
	.periods {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
		padding: 4px;
		margin-bottom: 12px;
		width: fit-content;
		max-width: 100%;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
	}
	.periods a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
	}
	.periods a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
		box-shadow: var(--shadow-card);
	}
	.custom {
		display: flex;
		flex-wrap: wrap;
		align-items: end;
		gap: 12px;
		margin-bottom: 12px;
	}
	.custom label {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
	}
	.custom input {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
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
	.banner {
		margin: 0 0 12px;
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
	.sec {
		margin: 12px 0 0;
		font: 600 12px/16px var(--font-sans);
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--color-text-secondary);
	}
	.grid4 {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.two {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	.card-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		margin-bottom: 12px;
	}
	.card-head h3 {
		font: 600 16px/24px var(--font-sans);
	}
	.card-head a {
		font: 500 13px/18px var(--font-sans);
	}
	.cols3 {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 8px;
	}
	.mini {
		display: grid;
		gap: 2px;
		padding: 12px;
		background: var(--color-bg);
		border-radius: var(--radius-control);
	}
	.mini-label,
	.mini-sub {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.mini strong {
		font: 700 18px/24px var(--font-sans);
	}
	.note {
		margin: 12px 0 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.rows {
		display: grid;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.rows li {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.rows .sep {
		padding-top: 8px;
		border-top: var(--border-width) solid var(--color-border);
	}
	.alerts {
		display: grid;
		gap: 12px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.alerts li {
		display: flex;
		gap: 10px;
		align-items: flex-start;
	}
	.alerts li.read {
		opacity: 0.65;
	}
	.alerts p {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	.alerts time {
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.tbl {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	th {
		text-align: left;
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
		padding: 8px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	td {
		padding: 10px 8px;
		border-bottom: var(--border-width) solid var(--color-border);
		font-variant-numeric: tabular-nums;
	}
	.r {
		text-align: right;
	}
	/* HP: tabel menjadi satu kartu per baris (DESIGN.md §3) */
	@media (max-width: 640px) {
		thead {
			display: none;
		}
		tr {
			display: grid;
			gap: 2px;
			padding: 10px 0;
			border-bottom: var(--border-width) solid var(--color-border);
		}
		td {
			display: flex;
			justify-content: space-between;
			gap: 12px;
			border: 0;
			padding: 2px 0;
		}
		td::before {
			content: attr(data-label);
			color: var(--color-text-secondary);
		}
		.r {
			text-align: left;
		}
	}
	@media (min-width: 900px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.two {
			grid-template-columns: 2fr 1fr;
		}
		.two.eq {
			grid-template-columns: 1fr 1fr;
		}
	}
</style>
