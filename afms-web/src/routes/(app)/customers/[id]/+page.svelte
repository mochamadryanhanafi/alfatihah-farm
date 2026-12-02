<script lang="ts">
	import { navigating, page as pg } from '$app/state';
	import { date, rupiah, weight } from '#lib/format/index';
	import {
		CUSTOMER_SHIPMENT_STATUS,
		CUSTOMER_TYPE,
		INVOICE_STATUS,
		label,
		PAYMENT_METHOD,
		qtyText,
		SALES_ORDER_STATUS
	} from '#lib/penjualan/labels';
	import ActionDialog from '#lib/penjualan/ActionDialog.svelte';
	import DetailLayout from '#lib/penjualan/DetailLayout.svelte';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import InfoList from '#lib/penjualan/InfoList.svelte';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import { nextHref } from '#lib/penjualan/paging';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const c = $derived(data.customer);
	// Dari allowed_actions server (customer.manage → edit; sales.manage + aktif → create_sales_order); bila tidak dikirim, izin + data.
	const canEdit = $derived(!data.sample && (c.allowed_actions ?? []).includes('edit'));
	const canCreateSo = $derived(!data.sample && (c.allowed_actions ?? []).includes('create_sales_order'));
	const loading = $derived(Boolean(navigating.to));
	const url = $derived(new URL(pg.url.href));

	const TABS = [
		{ key: 'invoices', label: 'Riwayat Invoice' },
		{ key: 'sales-orders', label: 'Sales Order' },
		{ key: 'payments', label: 'Pembayaran' },
		{ key: 'shipments', label: 'Pengiriman' }
	] as const;

	// Kolom per tab; kolom uang hanya bila server mengirimnya (finance.view).
	const columns = $derived.by<Column[]>(() => {
		const money = data.canSeeMoney;
		switch (data.tab) {
			case 'invoices':
				return [
					{ key: 'number', label: 'No. Invoice' },
					{ key: 'status', label: 'Status' },
					{ key: 'invoice_date', label: 'Tanggal' },
					{ key: 'due_date', label: 'Jatuh Tempo' },
					...(money ? [{ key: 'total_amount', label: 'Total', align: 'right' as const }, { key: 'outstanding_amount', label: 'Sisa', align: 'right' as const }] : [])
				];
			case 'sales-orders':
				return [
					{ key: 'number', label: 'No. SO' },
					{ key: 'status', label: 'Status' },
					{ key: 'order_date', label: 'Tanggal' },
					{ key: 'qty', label: 'Ekor/Qty', align: 'right' },
					{ key: 'weight', label: 'Bobot', align: 'right' },
					...(money ? [{ key: 'total_amount', label: 'Total', align: 'right' as const }] : [])
				];
			case 'payments':
				return [
					{ key: 'number', label: 'No. Pembayaran' },
					{ key: 'payment_date', label: 'Tanggal' },
					{ key: 'method', label: 'Metode' },
					{ key: 'invoice_number', label: 'Invoice' },
					{ key: 'receipt_number', label: 'Kwitansi' },
					...(money ? [{ key: 'amount', label: 'Nominal', align: 'right' as const }] : [])
				];
			default:
				return [
					{ key: 'number', label: 'No. Pengiriman' },
					{ key: 'delivery_note_number', label: 'Surat Jalan' },
					{ key: 'status', label: 'Status' },
					{ key: 'date', label: 'Tanggal' },
					{ key: 'destination_city', label: 'Kota' },
					{ key: 'shipped', label: 'Dikirim', align: 'right' },
					{ key: 'weight_diff_g', label: 'Selisih Bobot', align: 'right' }
				];
		}
	});

	const BASE: Record<string, string> = { invoices: '/invoices', 'sales-orders': '/sales-orders', payments: '/payments', shipments: '/shipments' };

	const rows = $derived(
		[
			{ label: 'Jenis', text: label(CUSTOMER_TYPE, c.type) },
			{ label: 'Perusahaan / Instansi', text: c.company },
			{ label: 'No. HP', text: c.phone },
			{ label: 'WhatsApp', text: c.whatsapp },
			{ label: 'Email', text: c.email },
			{ label: 'NPWP', text: c.tax_id },
			{ label: 'Alamat', text: c.address },
			{ label: 'Catatan', text: c.note },
			{ label: 'Pembelian Terakhir', text: c.last_purchase_date ? date(c.last_purchase_date) : null }
		]
	);
</script>

<PageHeader title={c.name} subtitle={c.company ?? undefined}>
	{#snippet actions()}
		<Badge tone={c.is_active ? 'success' : 'neutral'}>{c.is_active ? 'Aktif' : 'Nonaktif'}</Badge>
		{#if canEdit}
			<Button variant="secondary" href="/customers/{c.id}/edit">Ubah</Button>
		{/if}
		{#if canCreateSo}
			<Button href="/sales-orders/new?customer_id={c.id}">Buat Sales Order</Button>
		{/if}
		{#if data.canDelete}
			<!-- TODO(design): teks dialog Hapus Customer mengikuti kontrak 07 §6.13.7; kalimat persisnya belum ada di DESIGN.md. -->
			<ActionDialog
				name="delete"
				label="Hapus Customer"
				triggerVariant="ghost"
				variant="danger"
				title="Hapus customer?"
				description="Hanya customer yang belum pernah punya transaksi yang dapat dihapus. Customer yang sudah punya transaksi cukup dinonaktifkan."
				action="?/delete"
				confirmLabel="Hapus Customer"
				hidden={{ version: String(c.version) }}
			/>
		{/if}
		<a class="back" href="/customers">Kembali ke daftar</a>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Customer" />{/if}
{#if pg.url.searchParams.get('disimpan')}
	<!-- TODO(design): teks sukses simpan customer belum ada di DESIGN.md. -->
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Customer disimpan.</span></p>
{/if}

<DetailLayout>
	{#snippet stats()}
		{#if c.total_purchase_amount !== undefined}
			<StatCard label="Total Pembelian" value={rupiah(c.total_purchase_amount)} sub="{c.issued_invoice_count} invoice terbit" />
		{:else}
			<StatCard label="Invoice Terbit" value={String(c.issued_invoice_count)} />
		{/if}
		{#if c.total_paid_amount !== undefined}<StatCard label="Total Dibayar" value={rupiah(c.total_paid_amount)} tone="success" />{/if}
		{#if c.receivable_amount !== undefined}
			<StatCard
				label="Piutang Berjalan"
				value={rupiah(c.receivable_amount)}
				tone={c.receivable_amount > 0 ? 'warning' : 'neutral'}
				sub={c.overdue_amount === undefined ? undefined : c.overdue_amount > 0 ? `Jatuh tempo ${rupiah(c.overdue_amount)}` : 'Tidak ada yang jatuh tempo'}
			/>
		{/if}
		{#if c.average_order_amount !== undefined && c.average_order_amount !== null}
			<StatCard label="Rata-rata Order" value={rupiah(c.average_order_amount)} />
		{/if}
	{/snippet}
	{#snippet left()}
		<Card>
			<h2 class="h">Profil</h2>
			<InfoList {rows} />
		</Card>
	{/snippet}
	{#snippet right()}
		<Card pad={false}>
			<nav class="tabs" aria-label="Riwayat customer">
				{#each TABS as t (t.key)}
					<a href="?tab={t.key}" class:on={data.tab === t.key} aria-current={data.tab === t.key ? 'page' : undefined}>{t.label}</a>
				{/each}
			</nav>
			<div class="tabbody" class:loading aria-busy={loading}>
				{#if data.tabSample && data.sample === false}<p class="note">Riwayat di bawah adalah data contoh.</p>{/if}
				{#if data.tabError}
					<EmptyState icon="circle-alert" title="Riwayat tidak dapat dimuat" description={data.tabError}>
						<a href={url.pathname + url.search}>Coba lagi</a>
					</EmptyState>
				{:else if data.rows.length === 0}
					<EmptyState icon="shopping-cart" title="Belum ada riwayat" description="Belum ada data pada tab ini untuk customer ini." />
				{:else}
					<DataTable {columns} rows={data.rows} rowKey={(r) => `${r.id ?? r.number}`}>
						{#snippet cell(r, col)}
							{#if col.key === 'number'}
								<DocLink base={BASE[data.tab]} number={r.number} id={r.id} canOpen={r.can_open} />
							{:else if col.key === 'status'}
								{#if data.tab === 'invoices'}<StatusBadge map={INVOICE_STATUS} value={r.status} />
								{:else if data.tab === 'sales-orders'}<StatusBadge map={SALES_ORDER_STATUS} value={r.status} />
								{:else}<StatusBadge map={CUSTOMER_SHIPMENT_STATUS} value={r.status} />{/if}
							{:else if col.key === 'invoice_date' || col.key === 'due_date' || col.key === 'order_date' || col.key === 'payment_date' || col.key === 'date'}
								{@const v = r[col.key as 'date']}
								{v ? date(v) : '—'}
							{:else if col.key === 'method'}
								{label(PAYMENT_METHOD, r.method)}
							{:else if col.key === 'qty'}
								{qtyText(r.total_qty ?? '—', r.qty_unit)}
							{:else if col.key === 'weight'}
								{r.total_weight_g ? weight(r.total_weight_g) : '—'}
							{:else if col.key === 'shipped'}
								{r.shipped_qty ?? '—'} · {r.shipped_weight_g === undefined ? '—' : weight(r.shipped_weight_g)}
							{:else if col.key === 'weight_diff_g'}
								{r.weight_diff_g === null || r.weight_diff_g === undefined ? '—' : weight(r.weight_diff_g)}
							{:else if col.key === 'total_amount' || col.key === 'outstanding_amount' || col.key === 'amount'}
								{@const v = r[col.key as 'amount']}
								{v === undefined ? '—' : rupiah(v)}
							{:else}
								{@const v = (r as unknown as Record<string, unknown>)[col.key]}
								{v ?? '—'}
							{/if}
						{/snippet}
					</DataTable>
					<Pagination
						shown={data.rows.length}
						total={data.page.total}
						hasMore={data.page.has_more}
						nextHref={data.page.next_cursor ? nextHref(url, data.page.next_cursor) : undefined}
						firstHref={data.cursor ? `?tab=${data.tab}` : undefined}
					/>
				{/if}
			</div>
		</Card>
	{/snippet}
</DetailLayout>

<style>
	.h {
		font: 600 16px/24px var(--font-sans);
		margin-bottom: 12px;
	}
	.back {
		font: 500 14px/20px var(--font-sans);
		align-self: center;
	}
	.tabs {
		display: flex;
		gap: 4px;
		padding: 8px 12px 0;
		border-bottom: var(--border-width) solid var(--color-border);
		overflow-x: auto;
	}
	.tabs a {
		padding: 10px 12px;
		min-height: 44px;
		display: inline-flex;
		align-items: center;
		border-bottom: 2px solid transparent;
		color: var(--color-text-secondary);
		text-decoration: none;
		font: 600 14px/20px var(--font-sans);
		white-space: nowrap;
	}
	.tabs a.on {
		color: var(--color-brand-700);
		border-bottom-color: var(--color-brand-600);
	}
	.tabbody {
		transition: opacity 0.15s;
	}
	.tabbody.loading {
		opacity: 0.55;
	}
	.note {
		margin: 0;
		padding: 8px 16px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
</style>
