<script lang="ts">
	import { navigating, page } from '$app/state';
	import { rupiah } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { byItemText, nf, periodLabel, qty } from '#lib/kandang/helpers';
	import KandangFilter from '#lib/kandang/KandangFilter.svelte';
	import { ITEM_STATUS_LABEL, label, STOCK_STATUS_LABEL, stockTone } from '#lib/kandang/labels';
	import PeriodTabs from '#lib/kandang/PeriodTabs.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const pLabel = $derived(periodLabel(data.period.key));
	// 💰 hanya dirender bila server mengirim fieldnya (peran tanpa izin uang tidak menerimanya).
	const money = $derived(data.rows.some((r) => r.avg_price !== undefined));
	const columns = $derived([
		{ key: 'name', label: 'Nama', min: '160px' },
		{ key: 'supplier', label: 'Supplier' },
		{ key: 'category', label: 'Kategori' },
		{ key: 'unit', label: 'Satuan' },
		{ key: 'onhand', label: 'Sisa Stok', align: 'right' as const },
		{ key: 'min', label: 'Stok Minimum', align: 'right' as const },
		{ key: 'status', label: 'Status' },
		{ key: 'in', label: 'Stok Masuk', align: 'right' as const },
		{ key: 'out', label: 'Stok Terpakai', align: 'right' as const },
		...(money
			? [
					{ key: 'avg', label: 'Harga Beli Rata-rata', align: 'right' as const },
					{ key: 'value', label: 'Nilai Stok Tersisa', align: 'right' as const }
				]
			: []),
		{ key: 'act', label: 'Aksi' }
	]);
	const hidden = $derived({
		...(data.period.key !== 'today' ? { period: data.period.key } : {}),
		...(data.period.key === 'custom' && data.period.from ? { from: data.period.from, to: data.period.to } : {})
	});
</script>

<PageHeader title="Stok & Persediaan" subtitle="Pakan, obat, vitamin, dan persediaan lain: beli, simpan, pakai, sisa, stok minimum.">
	{#snippet actions()}
		{#if data.canPurchase}<Button href="/feed/purchases/new">Pembelian</Button>{/if}
		{#if data.canPurchaseList}<Button variant="secondary" href="/feed/purchases">Daftar Pembelian</Button>{/if}
		{#if data.canPurchase}<Button variant="secondary" href="/feed/new">Item Baru</Button>{/if}
	{/snippet}
</PageHeader>
<!-- TODO(design): aksi header Excel dan menu Lainnya ▾ belum dibuat (Item Baru tampil sebagai tombol); Penyesuaian ada di halaman Kartu Stok per item. -->

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint stok belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.period.invalid}
	<p class="banner danger k-banner" role="alert">
		<Icon name="circle-alert" size={20} />
		<!-- TODO(design): teks galat rentang tanggal belum ada di DESIGN.md -->
		<span>Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan periode bawaan.</span>
	</p>
{/if}

<PeriodTabs active={data.period.key} from={data.period.from} to={data.period.to} />

<div class="k-page" class:loading aria-busy={loading}>
	{#if s}
		<div class="k-grid4">
			<StatCard label="Pakan Terpakai {pLabel}" value="{qty(s.feed_used_qty)} {s.feed_unit}" sub={byItemText(s.feed_used_by_item) || undefined} />
			{#if s.usage_value_amount !== undefined}<StatCard label="Nilai Pemakaian" value={rupiah(s.usage_value_amount)} sub={pLabel} />{/if}
			{#if s.stock_value_amount !== undefined}<StatCard label="Nilai Stok Tersisa" value={rupiah(s.stock_value_amount)} />{/if}
			<StatCard
				label="Item di Bawah Minimum"
				value={nf(s.below_minimum_count)}
				tone={s.below_minimum_count > 0 ? 'warning' : 'neutral'}
				href="/feed?below_minimum=true"
			/>
		</div>
	{/if}

	<Card pad={false}>
		<div class="k-pad k-card-head"><h2>Stok per Item</h2></div>
		<KandangFilter q={data.q} placeholder="Cari nama item…" activeCount={data.activeCount} resetHref="/feed" hiddenFields={hidden}>
			<label>
				<span>Kategori</span>
				<select name="category_id">
					<option value="">Semua kategori</option>
					{#each data.categories as c (c.id)}<option value={c.id} selected={data.filters.category_id === c.id}>{c.label}</option>{/each}
				</select>
			</label>
			<label>
				<span>Status item</span>
				<select name="status">
					<option value="">Aktif (bawaan)</option>
					{#each Object.entries(ITEM_STATUS_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.status === k}>{v}</option>{/each}
				</select>
			</label>
			<label class="check"><input type="checkbox" name="below_minimum" value="true" checked={data.belowMinimum} /> Di bawah minimum</label>
			<!-- TODO(design): baris kaki "Total" tidak dirender: ringkasan server mencakup seluruh farm, bukan hasil saringan. Filter "+ supplier" (DESIGN §6.4) tidak ada di kontrak GET /v1/stock-items. -->
		</KandangFilter>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Stok tidak dapat dimuat" description={data.loadError}>
				<a class="k-retry" href={page.url.pathname + page.url.search}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			<!-- TODO(design): teks kosong Stok & Persediaan belum ada di DESIGN.md -->
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada item yang cocok" description="Tidak ada item yang sesuai dengan pencarian atau saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="warehouse" title="Belum ada item persediaan" description="Item pakan, obat, dan persediaan lain akan tampil di sini setelah didaftarkan." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'name'}
						<a href="/feed/{r.id}">{r.name}</a>
						<div class="k-muted">{r.code}</div>
					{:else if c.key === 'supplier'}{r.default_supplier?.name ?? '—'}
					{:else if c.key === 'category'}{r.category.name}
					{:else if c.key === 'unit'}{r.unit}
					{:else if c.key === 'onhand'}{qty(r.on_hand_qty)}
					{:else if c.key === 'min'}{qty(r.min_qty)}
					{:else if c.key === 'status'}
						<Badge tone={stockTone(r.stock_status)}>{label(STOCK_STATUS_LABEL, r.stock_status)}</Badge>
						{#if r.status !== 'active'}<Badge>{label(ITEM_STATUS_LABEL, r.status)}</Badge>{/if}
					{:else if c.key === 'in'}{qty(r.in_qty)}
					{:else if c.key === 'out'}{qty(r.out_qty)}
					{:else if c.key === 'avg'}{r.avg_price === undefined ? '' : rupiah(r.avg_price)}
					{:else if c.key === 'value'}{r.stock_value_amount === undefined ? '' : rupiah(r.stock_value_amount)}
					{:else}<span class="row-actions"><ActionLink icon="eye" label="Kartu stok" href="/feed/{r.id}" />{#if r.allowed_actions?.includes('edit')}<ActionLink icon="pencil" label="Ubah" href="/feed/{r.id}/edit" />{/if}</span>{/if}
				{/snippet}
			</DataTable>
			<p class="k-table-note">
				{nf(data.rows.length)} item{data.page.total !== undefined && data.page.total !== data.rows.length ? ` dari ${nf(data.page.total)}` : ''}.
			</p>
		{/if}
	</Card>
</div>
