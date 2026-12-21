<script lang="ts">
	import { date, weight } from '#lib/format/index';
	import ActionDialog from '#lib/penjualan/ActionDialog.svelte';
	import DetailLayout from '#lib/penjualan/DetailLayout.svelte';
	import DocLink from '#lib/penjualan/DocLink.svelte';
	import InfoList from '#lib/penjualan/InfoList.svelte';
	import LinesEditor from '#lib/penjualan/LinesEditor.svelte';
	import ReasonDialog from '#lib/penjualan/ReasonDialog.svelte';
	import { WEIGH_NOTE_STATUS } from '#lib/penjualan/labels';
	import SampleBanner from '#lib/penjualan/SampleBanner.svelte';
	import StatusBadge from '#lib/penjualan/StatusBadge.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const w = $derived(data.note);

	// Aksi nota draft lama / void (07 §6.13.2); server tetap memvalidasi status & izin.
	const isDraft = $derived(!data.sample && w.status === 'draft');
	const canEdit = $derived(data.canManage && isDraft);
	const canVoid = $derived(data.canVoid && !data.sample && w.status === 'completed' && (!w.invoice || w.invoice.status === 'cancelled'));
	let editing = $state(false);

	const columns: Column[] = [
		{ key: 'seq', label: 'No.' },
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'category', label: 'Kategori' },
		{ key: 'weight', label: 'Bobot', align: 'right' }
	];

	const info = $derived([
		{ label: 'Customer', ref: { base: '/customers', number: w.customer.name, id: w.customer.id, canOpen: w.customer.can_open } },
		{ label: 'Tanggal', text: date(w.date) },
		{ label: 'No. SO', ref: w.sales_order ? { base: '/sales-orders', number: w.sales_order.number, id: w.sales_order.id, canOpen: w.sales_order.can_open } : { base: '', number: null } },
		{ label: 'Invoice', ref: w.invoice ? { base: '/invoices', number: w.invoice.number, id: w.invoice.id, canOpen: w.invoice.can_open } : { base: '', number: null } },
		{ label: 'Kwitansi', ref: w.receipt ? { base: '/receipts', number: w.receipt.number, id: w.receipt.id, canOpen: w.receipt.can_open } : { base: '', number: null } },
		{ label: 'Alamat Customer', text: w.customer_address },
		{ label: 'PO Customer', text: w.customer_po },
		{ label: 'Checker', text: w.checker_name },
		{ label: 'Dibuat oleh', text: w.created_by?.name },
		{ label: 'Catatan', text: w.note }
	]);
</script>

<PageHeader title={w.number} subtitle="Nota Timbang">
	{#snippet actions()}
		<StatusBadge map={WEIGH_NOTE_STATUS} value={w.status} />
		{#if !data.sample && w.allowed_actions.includes('view_pdf')}<Button variant="secondary" file href="/weighing-notes/{w.id}/pdf">Cetak / PDF</Button>{/if}
		{#if canEdit}
			<ActionDialog
				name="complete"
				label="Selesaikan Nota"
				title="Selesaikan nota timbang?"
				description="Semua baris harus punya bobot. Jumlah ekor, total bobot, dan rata-rata dihitung oleh server. Nota lama tidak membuat invoice."
				action="?/complete"
				confirmLabel="Selesaikan Nota"
			/>
		{/if}
		{#if canVoid}
			<!-- TODO(design): teks modal Void Nota Timbang mengikuti kontrak 07 §6.13.2; kalimat persisnya belum ada di DESIGN.md. -->
			<ReasonDialog
				name="void"
				label="Batalkan Nota Timbang"
				triggerVariant="secondary"
				title="Batalkan nota timbang?"
				description="Nota yang dipakai invoice aktif tidak dapat dibatalkan."
				action="?/void"
				confirmLabel="Batalkan Nota Timbang"
			/>
		{/if}
		{#if data.canVoid && isDraft}
			<ActionDialog
				name="delete"
				label="Hapus Draft"
				triggerVariant="ghost"
				variant="danger"
				title="Hapus draft nota timbang?"
				description="Draft dihapus; hanya nota timbang draft yang dapat dihapus."
				action="?/delete"
				confirmLabel="Hapus Draft"
			/>
		{/if}
		<a class="back" href="/weighing-notes">Kembali ke daftar</a>
	{/snippet}
</PageHeader>

{#if data.sample}<SampleBanner what="Nota Timbang" />{/if}
{#if form?.message}
	<p class="banner {form.ok ? 'info' : 'danger'}" role={form.ok ? 'status' : 'alert'}><Icon name="circle-alert" size={20} /><span>{form.message}</span></p>
{/if}

<DetailLayout>
	{#snippet stats()}
		<StatCard label="Total Ekor" value={String(w.head_count)} />
		<StatCard label="Total Bobot" value={w.total_weight_g === null ? '—' : weight(w.total_weight_g)} sub={w.total_weight_g === null ? 'bobot belum diisi' : undefined} />
		<StatCard label="Rata-rata Bobot" value={w.average_weight_g === null ? '—' : weight(w.average_weight_g)} />
	{/snippet}
	{#snippet left()}
		<Card>
			<h2 class="h">Informasi</h2>
			<InfoList rows={info} />
		</Card>
	{/snippet}
	{#snippet right()}
		<Card pad={false}>
			<div class="rh">
				<h2 class="h">Rincian Penimbangan</h2>
				{#if canEdit && !editing}<Button variant="secondary" onclick={() => (editing = true)}>Ubah Rincian</Button>{/if}
			</div>
			{#if editing}
				<LinesEditor lines={w.lines} onclose={() => (editing = false)} />
			{:else}
			<DataTable {columns} rows={w.lines} rowKey={(r) => String(r.seq)}>
				{#snippet cell(r, c)}
					{#if c.key === 'seq'}
						{r.seq}
					{:else if c.key === 'eartag'}
						{#if r.livestock}<DocLink base="/animals" number={r.eartag} id={r.livestock.id} canOpen={r.livestock.can_open} />{:else}{r.eartag}{/if}
						{#if !r.is_registered}<Badge tone="warning">tidak terdaftar</Badge>{/if}
					{:else if c.key === 'category'}
						{r.category_name ?? '—'}
					{:else}
						{weight(r.weight_g)}
					{/if}
				{/snippet}
			</DataTable>
			{/if}
		</Card>
	{/snippet}
</DetailLayout>

<style>
	.h {
		font: 600 16px/24px var(--font-sans);
		margin-bottom: 12px;
	}
	.rh {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding: 16px 16px 0;
	}
	.rh .h {
		margin: 0;
	}
	.banner {
		margin: 0 0 12px;
	}
	.back {
		font: 500 14px/20px var(--font-sans);
		align-self: center;
	}
</style>
