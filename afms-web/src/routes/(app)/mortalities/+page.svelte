<script lang="ts">
	import { enhance } from '$app/forms';
	import type { SubmitFunction } from '$app/forms';
	import { navigating, page } from '$app/state';
	import { date, rupiah, weight } from '#lib/format/index';
	import { firstHref, nextHref } from '#lib/ternak/links';
	import { MORTALITY_PERIODS, type PeriodKey } from '#lib/ternak/period';
	import { MORTALITY_STATUS_LABEL, label, mortalityStatusTone } from '#lib/ternak/labels';
	import TernakPeriodBar from '#lib/ternak/TernakPeriodBar.svelte';
	import Button from '#lib/ui/Button.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import ListActions from '#lib/ternakform/ListActions.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	const s = $derived(data.summary);
	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');
	const retryHref = $derived(page.url.pathname + page.url.search);
	const hasCursor = $derived(Boolean(page.url.searchParams.get('cursor')));
	const carry = $derived({
		period: data.period.key,
		...(data.period.key === 'custom' && data.period.range ? { from: data.period.range.from, to: data.period.range.to } : {})
	});

	// TODO(design): label kartu stat ikut periode terpilih (kontrak 02 Q-12); DESIGN.md hanya menulis "Bulan Ini".
	const SUFFIX: Record<PeriodKey, string> = { today: 'Hari Ini', this_week: 'Minggu Ini', this_month: 'Bulan Ini', this_year: 'Tahun Ini', all: 'Seluruh Periode', custom: 'Rentang Dipilih' };
	const suffix = $derived(SUFFIX[data.period.key as PeriodKey]);

	// 💰 Kolom & kartu kerugian hanya bila server mengirim field (finance.view / mortality.approve); tidak pernah "Rp 0".
	const showLoss = $derived((s !== null && typeof s.loss_amount === 'number') || data.rows.some((r) => typeof r.loss_amount === 'number'));

	// Setujui yang dipilih (web saja; TODO(design): bar & teksnya belum ada di DESIGN.md). Kotak centang hanya untuk
	// pemilik mortality.approve dan hanya di baris berstatus Dilaporkan; server tetap memeriksa tiap catatan.
	const pendingRows = $derived(data.canApprove ? data.rows.filter((r) => r.status === 'reported') : []);
	const selectable = $derived(pendingRows.length > 0);
	let selected = $state<string[]>([]);
	let confirming = $state(false);
	let busy = $state(false);
	let pickError = $state<string | null>(null);
	const allOnPage = $derived(selectable && pendingRows.every((r) => selected.includes(r.id)));
	const numberOf = $derived(new Map(data.rows.map((r) => [r.id, r.number])));
	// Form action membawa saringan halaman (period, status, …) agar daftar dimuat ulang dengan saringan yang sama.
	const approveAction = $derived(page.url.search ? `${page.url.search}&/approve` : '?/approve');
	const reportedHref = $derived(`/mortalities?${new URLSearchParams({ ...carry, status: 'reported' })}`);
	// Setelah muat ulang, buang pilihan yang sudah tidak berstatus Dilaporkan / tidak tampil lagi.
	$effect(() => {
		const ok = new Set(pendingRows.map((r) => r.id));
		if (selected.some((id) => !ok.has(id))) selected = selected.filter((id) => ok.has(id));
	});
	function toggle(id: string, on: boolean) {
		selected = on ? (selected.includes(id) ? selected : [...selected, id]) : selected.filter((x) => x !== id);
		pickError = null;
	}
	function toggleAll(on: boolean) {
		selected = on ? pendingRows.map((r) => r.id) : [];
		pickError = null;
	}
	function askConfirm() {
		if (selected.length === 0) {
			pickError = 'Pilih laporan kematian terlebih dahulu.';
			return;
		}
		pickError = null;
		confirming = true;
	}
	const onApprove: SubmitFunction = () => {
		busy = true; // kunci tombol selama proses (cegah kirim ganda)
		return async ({ update }) => {
			await update({ reset: false });
			busy = false;
			confirming = false;
		};
	};

	const columns = $derived<Column[]>([
		...(selectable ? [{ key: 'pick', label: 'Pilih', align: 'center' } as Column] : []),
		{ key: 'date', label: 'Tanggal' },
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		{ key: 'weight', label: 'Bobot Saat Mati', align: 'right' },
		...(showLoss ? [{ key: 'loss', label: 'Estimasi Kerugian', align: 'right' } as Column] : []),
		{ key: 'cause', label: 'Penyebab' },
		{ key: 'officer', label: 'Petugas' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	]);
</script>

<PageHeader title="Kematian Ternak" subtitle="Catatan kematian — bobot saat mati × harga per kg = estimasi kerugian; ternak keluar dari stok saat dicatat.">
	{#snippet actions()}
		<ListActions createHref={data.canCreate ? '/mortalities/new' : null} createLabel="Catat Kematian" />
	{/snippet}
</PageHeader>

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data dummy.</strong> Data asli Kematian belum ada, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}
<!-- TODO(design): tombol Laporan (DESIGN.md §5.7) belum dibangun. -->

<TernakPeriodBar periods={MORTALITY_PERIODS} current={data.period.key} range={data.period.range} today={data.today} customInvalid={data.period.customInvalid} />

<div class="page" class:loading aria-busy={loading}>
	{#if s}
		<div class="grid4">
			<StatCard label="Mati {suffix}" value="{n(s.dead_count)} ekor" tone={s.dead_count > 0 ? 'danger' : 'neutral'} />
			{#if typeof s.loss_amount === 'number'}
				<StatCard label="Kerugian {suffix}" value={rupiah(s.loss_amount)} />
			{/if}
			<StatCard label="Menunggu Persetujuan" value={n(s.pending_approval_count)} tone={s.pending_approval_count > 0 ? 'warning' : 'neutral'} href="/mortalities?period={data.period.key}&status=reported" />
			<StatCard label="Total Ekor (sesuai filter)" value={data.page.total === undefined ? '—' : n(data.page.total)} />
		</div>
	{/if}

	<FilterBar q={data.filters.q ?? ''} placeholder="Cari eartag / penyebab" activeCount={data.advanced} resetHref="/mortalities?period={data.period.key}" hiddenFields={carry}>
		{#if data.pens && data.pens.length}
			<label>
				<span>Kandang</span>
				<select name="pen_id">
					<option value="">Semua</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={data.filters.pen_id === p.id}>{p.label}</option>{/each}
				</select>
			</label>
		{/if}
		<label>
			<span>Status</span>
			<select name="status">
				<option value="">Semua</option>
				{#each Object.entries(MORTALITY_STATUS_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.status === k}>{v}</option>{/each}
			</select>
		</label>
	</FilterBar>

	{#if form?.bulk}
		{#if form.summary}
			<div class="banner {form.stopped || form.failed?.length ? 'warn' : 'ok'}" role="status">
				<Icon name="circle-alert" size={20} />
				<div>
					<p>{form.summary}</p>
					{#if form.stopped}<p>Proses dihentikan: {form.stopped}</p>{/if}
					{#if form.failed?.length}
						<ul class="fails">
							{#each form.failed.slice(0, 50) as f (f.id)}<li><strong>{numberOf.get(f.id) ?? 'Laporan'}</strong> — {f.message}</li>{/each}
						</ul>
					{/if}
				</div>
			</div>
		{:else if form.message}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
		{/if}
	{/if}

	{#if data.canApprove && !data.loadError}
		{#if selectable}
			<form class="approve-bar" method="POST" action={approveAction} use:enhance={onApprove} aria-label="Setujui laporan kematian terpilih">
				{#each selected as id (id)}<input type="hidden" name="ids" value={id} />{/each}
				<strong role="status">{n(selected.length)} laporan dipilih</strong>
				{#if confirming && selected.length > 0}
					<span class="ask">Setujui {n(selected.length)} laporan kematian terpilih? Status berubah menjadi Disetujui.</span>
					<Button type="submit" {busy}>Ya, setujui</Button>
					<Button type="button" variant="secondary" disabled={busy} onclick={() => (confirming = false)}>Batal</Button>
				{:else}
					<Button type="button" onclick={askConfirm}>Setujui yang dipilih</Button>
					{#if data.filters.status !== 'reported'}
						<a class="tip" href={reportedHref}>Tampilkan hanya yang Dilaporkan (100 per halaman)</a>
					{/if}
				{/if}
				{#if pickError}<p class="err" role="alert"><Icon name="circle-alert" size={16} /> {pickError}</p>{/if}
			</form>
		{:else if s && s.pending_approval_count > 0 && data.filters.status !== 'reported'}
			<p class="approve-hint"><a href={reportedHref}>Lihat {n(s.pending_approval_count)} laporan yang menunggu persetujuan</a></p>
		{/if}
	{/if}

	<Card pad={false}>
		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Data kematian tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={retryHref}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada catatan kematian yang cocok dengan filter" description="Ubah kata kunci atau saringan, lalu coba lagi." />
			{:else}
				<EmptyState icon="rabbit" title="Belum ada catatan kematian pada periode ini" description="Pilih periode lain untuk melihat catatan sebelumnya." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet head(c)}
					{#if c.key === 'pick'}<label class="hit"><input class="pick" type="checkbox" checked={allOnPage} onchange={(e) => toggleAll(e.currentTarget.checked)} aria-label="Pilih semua laporan Dilaporkan di halaman ini" /></label>{:else}{c.label}{/if}
				{/snippet}
				{#snippet cell(r, c)}
					{#if c.key === 'pick'}{#if r.status === 'reported'}<label class="hit"><input class="pick" type="checkbox" checked={selected.includes(r.id)} onchange={(e) => toggle(r.id, e.currentTarget.checked)} aria-label="Pilih {r.number}" /></label>{/if}
					{:else if c.key === 'date'}{date(r.date)}
					{:else if c.key === 'eartag'}<a href="/animals/{r.livestock.id}">{r.livestock.eartag}</a>
					{:else if c.key === 'pen'}{r.livestock.location?.pen_name ?? '—'}
					{:else if c.key === 'block'}{r.livestock.location?.block_code ?? '—'}
					{:else if c.key === 'weight'}{weight(r.death_weight_g)}
					{:else if c.key === 'loss'}{typeof r.loss_amount === 'number' ? rupiah(r.loss_amount) : '—'}
					{:else if c.key === 'cause'}{r.cause}
					{:else if c.key === 'officer'}{r.officer.name}
					{:else if c.key === 'status'}<Badge tone={mortalityStatusTone(r.status)}>{label(MORTALITY_STATUS_LABEL, r.status)}</Badge>
					{:else if c.key === 'act'}<span class="row-actions"><ActionLink icon="eye" label="Detail {r.number}" href="/mortalities/{r.id}" /></span>{/if}
				{/snippet}
				{#snippet footer()}
					<!-- Total kerugian sesuai filter tidak dikirim server (summary tidak mengikuti filter) → hanya jumlah ekor. -->
					<tr><td colspan={columns.length}>Total (sesuai filter): {data.page.total === undefined ? n(data.rows.length) : n(data.page.total)} ekor</td></tr>
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(new URL(page.url.href), data.page.next_cursor) : undefined}
				firstHref={hasCursor ? firstHref(new URL(page.url.href)) : undefined}
			/>
		{/if}
	</Card>
</div>

<style>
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
	.grid4 {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	@media (min-width: 900px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.approve-bar {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 8px 12px;
		padding: 12px 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		position: sticky;
		top: 0;
		z-index: 2;
		font: 400 14px/20px var(--font-sans);
	}
	.ask {
		flex: 1 1 260px;
		color: var(--color-text-strong);
	}
	.tip,
	.approve-hint a {
		color: var(--color-brand-700);
		font: 600 14px/20px var(--font-sans);
	}
	.approve-hint {
		margin: 0;
	}
	.err {
		flex-basis: 100%;
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-danger);
	}
	/* Target sentuh 44px tanpa memperbesar kotak centang. */
	.hit {
		display: inline-grid;
		place-items: center;
		min-width: 44px;
		min-height: 44px;
		margin: -12px;
		cursor: pointer;
	}
	.pick {
		width: 20px;
		height: 20px;
		margin: 0;
		accent-color: var(--color-brand-600);
		cursor: pointer;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.banner.warn {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
		color: var(--color-warning);
	}
	.banner p {
		margin: 0;
	}
	.fails {
		margin: 6px 0 0;
		padding-left: 18px;
		max-height: 200px;
		overflow: auto;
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
</style>
