<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { firstPageHref, nextCursorHref, nf, periodLabel, qty } from '#lib/kandang/helpers';
	import KandangFilter from '#lib/kandang/KandangFilter.svelte';
	import { label, PAYMENT_STATUS_LABEL } from '#lib/kandang/labels';
	import PeriodTabs from '#lib/kandang/PeriodTabs.svelte';
	import type { StockPurchase } from '#lib/kandang/types';
	import Field from '#lib/kandang/ui/Field.svelte';
	import FormDialog from '#lib/kandang/ui/FormDialog.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);
	const pLabel = $derived(periodLabel(data.period.key));
	const columns = [
		{ key: 'date', label: 'Tanggal Kirim' },
		{ key: 'invoice', label: 'No. Nota' },
		{ key: 'supplier', label: 'Supplier' },
		{ key: 'items', label: 'Item', min: '180px' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'total', label: 'Total', align: 'right' as const },
		{ key: 'status', label: 'Status Bayar' },
		{ key: 'pic', label: 'PIC' },
		{ key: 'cost', label: 'Biaya' },
		{ key: 'act', label: 'Aksi' }
	];
	const hidden = $derived({
		...(data.period.key !== 'this_month' ? { period: data.period.key } : {}),
		...(data.period.key === 'custom' && data.period.from ? { from: data.period.from, to: data.period.to } : {})
	});

	// Dialog Tandai dibayar / Hapus: tombol baris hanya bila `allowed_actions` server memuatnya.
	let paidOpen = $state(false);
	let delOpen = $state(false);
	let target = $state<StockPurchase | null>(null);
	const targetLabel = (p: StockPurchase) => p.items[0]?.item.name ?? p.invoice_no ?? 'pembelian';
	const res = (name: string) => (form && form.action === name ? form : null);
	$effect(() => {
		if (form?.banner || (form?.errors && Object.keys(form.errors).length)) {
			if (form.action === 'markPaid') paidOpen = true;
			else if (form.action === 'remove') delOpen = true;
		}
	});
	const itemsText = (p: StockPurchase) =>
		p.items.map((i) => `${i.item.name} ${i.package_qty && i.package_unit ? `${qty(i.package_qty)} ${i.package_unit}` : `${qty(i.qty)} ${i.unit}`}`).join(', ');
</script>

<a class="k-back" href="/feed">← Kembali</a>
<PageHeader title="Daftar Pembelian" subtitle="Pembelian persediaan: pakan, obat, vitamin, dan lainnya.">
	{#snippet actions()}
		{#if data.canManage}<Button href="/feed/purchases/new">Pembelian</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.posted}
	<!-- TODO(design): teks mengikuti toast di kontrak 03 §5.5.2 -->
	<p class="banner ok k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Pembelian {data.posted.item} {data.posted.qty} dicatat.{#if data.posted.cost} Pengeluaran {data.posted.cost}{#if data.posted.amount !== null} ({rupiah(data.posted.amount)}){/if} diposting otomatis.{/if}</span>
	</p>
{/if}
{#if form?.ok}
	<p class="banner ok k-banner" role="status"><Icon name="circle-alert" size={20} /><span>{form.ok}</span></p>
{/if}
{#if data.period.invalid}
	<p class="banner danger k-banner" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan periode bawaan.</span>
	</p>
{/if}

<PeriodTabs active={data.period.key} from={data.period.from} to={data.period.to} />

<div class="k-page" class:loading aria-busy={loading}>
	{#if s}
		<div class="k-grid4">
			{#if s.total_amount !== undefined}<StatCard label="Total Pembelian {pLabel}" value={rupiah(s.total_amount)} />{/if}
			<StatCard label="Jumlah Pembelian" value={nf(s.purchase_count)} sub="{nf(s.active_supplier_count)} supplier aktif" />
			{#if s.unpaid_amount !== undefined}<StatCard label="Belum Dibayar" value={rupiah(s.unpaid_amount)} tone={s.unpaid_amount > 0 ? 'warning' : 'neutral'} />{/if}
			{#if s.paid_amount !== undefined}<StatCard label="Sudah Dibayar" value={rupiah(s.paid_amount)} />{/if}
		</div>
	{/if}
	<!-- TODO(design): kartu "Per Supplier" dan "Per Item per Bulan" (DESIGN §6.4) tidak ada di kontrak GET /v1/stock-purchases; belum dirender. -->

	<Card pad={false}>
		<div class="k-pad k-card-head"><h2>Pembelian</h2></div>
		<KandangFilter search={false} activeCount={data.activeCount} resetHref="/feed/purchases" hiddenFields={hidden}>
			<label>
				<span>Status bayar</span>
				<select name="status">
					<option value="">Semua</option>
					{#each Object.entries(PAYMENT_STATUS_LABEL) as [k, v] (k)}<option value={k} selected={data.filters.status === k}>{v}</option>{/each}
				</select>
			</label>
			{#if data.suppliers.length}
				<label>
					<span>Supplier</span>
					<select name="supplier_id">
						<option value="">Semua supplier</option>
						{#each data.suppliers as p (p.id)}<option value={p.id} selected={data.filters.supplier_id === p.id}>{p.label}</option>{/each}
					</select>
				</label>
			{/if}
		</KandangFilter>

		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Pembelian tidak dapat dimuat" description={data.loadError}>
				<a class="k-retry" href={page.url.pathname + page.url.search}>Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Tidak ada pembelian yang cocok" description="Tidak ada pembelian yang sesuai dengan saringan. Ubah atau reset saringan." />
			{:else}
				<EmptyState icon="shopping-cart" title="Belum ada pembelian" description="Pembelian persediaan pada periode ini akan tampil di sini." />
			{/if}
		{:else}
			<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'date'}{date(r.delivery_date)}
					{:else if c.key === 'invoice'}{r.invoice_no ?? '—'}
					{:else if c.key === 'supplier'}{r.supplier?.name ?? '—'}
					{:else if c.key === 'items'}{itemsText(r)}
					{:else if c.key === 'pen'}{r.pen?.name ?? 'Gudang / umum'}
					{:else if c.key === 'total'}{r.total_amount === undefined ? '' : rupiah(r.total_amount)}
					{:else if c.key === 'status'}
						<Badge tone={r.payment_status === 'paid' ? 'success' : 'warning'}>{label(PAYMENT_STATUS_LABEL, r.payment_status)}</Badge>
						{#if r.paid_date}<div class="k-muted">{date(r.paid_date)}</div>{/if}
					{:else if c.key === 'pic'}{r.pic.name}
					{:else if c.key === 'cost'}{r.cost?.number ?? '—'}
					{:else}
						{#if r.allowed_actions?.includes('mark_paid')}
							<button type="button" class="link-btn" onclick={() => { target = r; paidOpen = true; }}>Tandai dibayar</button>
						{/if}
						{#if r.allowed_actions?.includes('delete')}
							<button type="button" class="link-btn danger" onclick={() => { target = r; delOpen = true; }}>Hapus</button>
						{/if}
					{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextCursorHref(new URL(page.url.href), data.page.next_cursor) : undefined}
				firstHref={page.url.searchParams.has('cursor') ? firstPageHref(new URL(page.url.href)) : undefined}
			/>
		{/if}
	</Card>
</div>

<FormDialog
	bind:open={paidOpen}
	title="Tandai sudah dibayar?"
	description={target ? `${targetLabel(target)}${target.invoice_no ? ` · Nota ${target.invoice_no}` : ''}. Kosongkan tanggal bayar untuk mencatat hari ini.` : undefined}
	action="?/markPaid"
	submitLabel="Tandai Dibayar"
	result={res('markPaid')}
	hidden={{ purchase_id: target?.id ?? res('markPaid')?.values?.purchase_id ?? '', label: target ? targetLabel(target) : '' }}
>
	<Field label="Tanggal bayar (opsional)" error={res('markPaid')?.errors?.paid_date ?? res('markPaid')?.errors?.purchase_id}>
		{#snippet children(a)}<input id={a.id} name="paid_date" type="date" max={data.today} value={res('markPaid')?.values?.paid_date ?? ''} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
	</Field>
</FormDialog>

<FormDialog
	bind:open={delOpen}
	title="Hapus pembelian?"
	description={target ? `${targetLabel(target)}${target.invoice_no ? ` · Nota ${target.invoice_no}` : ''}. Stok dikurangi dan Pengeluaran sistem terkait dibatalkan.` : undefined}
	action="?/remove"
	submitLabel="Hapus"
	variant="danger"
	result={res('remove')}
	hidden={{ purchase_id: target?.id ?? res('remove')?.values?.purchase_id ?? '', label: target ? targetLabel(target) : '' }}
>
	<Field label="Alasan" error={res('remove')?.errors?.reason ?? res('remove')?.errors?.purchase_id}>
		{#snippet children(a)}<textarea id={a.id} name="reason" rows="2" maxlength="200" aria-invalid={a.invalid} aria-describedby={a.describedby}>{res('remove')?.values?.reason ?? ''}</textarea>{/snippet}
	</Field>
</FormDialog>

<style>
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.link-btn {
		display: block;
		min-height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-brand-700);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
	.link-btn.danger {
		color: var(--color-danger);
	}
</style>
