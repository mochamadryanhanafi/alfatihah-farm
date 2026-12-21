<script lang="ts">
	import { page as appPage, navigating } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import { label, REVENUE_STATUS_LABEL, revenueStatusTone } from '#lib/keuangan/labels';
	import PeriodFields from '#lib/keuangan/PeriodFields.svelte';
	import { INVALID_CUSTOM_MESSAGE } from '#lib/keuangan/period';
	import Field from '#lib/keuangan/ui/Field.svelte';
	import FormDialog from '#lib/keuangan/ui/FormDialog.svelte';
	import '#lib/keuangan/ui/form.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);

	const columns = $derived<Column[]>([
		{ key: 'date', label: 'Tanggal', min: '110px' },
		{ key: 'category', label: 'Kategori' },
		{ key: 'description', label: 'Keterangan', min: '160px' },
		{ key: 'customer', label: 'Customer', min: '160px' },
		{ key: 'source', label: 'Sumber', min: '150px' },
		{ key: 'amount', label: 'Nominal', align: 'right', min: '120px' },
		{ key: 'status', label: 'Status' },
		...(data.canVoid || data.canAdjust ? [{ key: 'actions', label: 'Aksi' }] : [])
	]);
</script>

<!-- Temuan DESIGN.md §14 #8: beri teks bantu agar tidak dikira tombol tambah hilang. -->
<PageHeader title="Pendapatan" subtitle="Pendapatan dari transaksi penjualan dan pembayaran. Pendapatan tercatat otomatis dari invoice, jadi tidak ada tombol tambah di sini.">
	{#snippet actions()}
		{#if data.canExport}<ExportButtons formats={[{ format: 'xlsx', label: 'Excel', action: `?/export&${appPage.url.searchParams}` }, { format: 'csv', label: 'CSV', action: `?/export&${appPage.url.searchParams}` }]} />{/if}
	{/snippet}
</PageHeader>
{#if form?.notice}<p class="banner kf-notice" role="status">{form.notice}</p>{/if}

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Data dummy: data asli pendapatan belum ada, angka dan baris di bawah hanya contoh, bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.period.invalid}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>{INVALID_CUSTOM_MESSAGE}</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Pendapatan tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={appPage.url.pathname + appPage.url.search}>Coba lagi</a>
			</EmptyState>
		</Card>
	{:else}
		{#if s}
			<div class="grid">
				<StatCard label="Total Pendapatan (tercatat, sesuai filter)" value={rupiah(s.total_amount)} sub="{s.posted_count.toLocaleString('id-ID')} transaksi tercatat" tone="success" />
				<!-- TODO(design): kartu "Per Kategori" (5 kategori teratas) tidak punya sumber di kontrak 06 §5.2 (summary hanya total_amount & posted_count). Dihitung di klien dari satu halaman akan salah, jadi tidak ditampilkan. -->
			</div>
		{/if}

		<FilterBar q={data.q.q ?? ''} placeholder="Cari keterangan, customer, invoice…" activeCount={data.activeCount} resetHref="/revenues">
			<PeriodFields period={data.period.period} from={data.period.from} to={data.period.to} />
			<label>
				<span>Status</span>
				<select name="status">
					<option value="">Semua</option>
					{#each Object.entries(REVENUE_STATUS_LABEL) as [k, v] (k)}
						<option value={k} selected={k === data.q.status}>{v}</option>
					{/each}
				</select>
			</label>
			<!-- TODO(design): saringan Kategori dan Customer (DESIGN.md §10.3) belum ada parameternya di kontrak 06 §5.2. -->
		</FilterBar>

		<Card pad={false}>
			{#if data.rows.length === 0}
				{#if data.filtered}
					<EmptyState icon="search" title="Tidak ada pendapatan yang cocok" description="Tidak ada pendapatan yang cocok dengan pencarian atau saringan Anda. Ubah saringan atau setel ulang.">
						<a class="retry" href="/revenues">Reset</a>
					</EmptyState>
				{:else}
					<EmptyState icon="handshake" title="Belum ada pendapatan" description="Pendapatan akan tercatat otomatis saat invoice penjualan diterbitkan." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'date'}
							{date(r.date)}
							<span class="sub">{r.number}</span>
						{:else if c.key === 'category'}
							{r.category_name}
						{:else if c.key === 'description'}
							{r.description ?? '—'}
						{:else if c.key === 'customer'}
							{r.party_name}
						{:else if c.key === 'source'}
							{#if r.source === 'invoice' && r.invoice}
								Sumber:
								{#if data.canInvoice}<a href="/invoices/{r.invoice.id}">{r.invoice.number}</a>{:else}{r.invoice.number}{/if}
							{:else}
								Manual
							{/if}
						{:else if c.key === 'amount'}
							<span class:struck={r.status === 'void'}>{rupiah(r.total_amount)}</span>
						{:else if c.key === 'status'}
							<Badge tone={revenueStatusTone(r.status)}>{label(REVENUE_STATUS_LABEL, r.status)}</Badge>
							{#if r.status === 'void' && r.void_reason}<span class="sub">Alasan pembatalan: {r.void_reason}</span>{/if}
						{:else if c.key === 'actions'}
							<span class="kf-rowacts">
								<!-- Void hanya untuk pendapatan manual lama yang masih posted; bila server mengirim allowed_actions, itu yang dipakai. -->
								{#if data.canVoid && (r.allowed_actions ? r.allowed_actions.includes('void') : r.source === 'manual' && r.status === 'posted')}
									<FormDialog title="Batalkan Pendapatan {r.number}" description="Pendapatan manual yang dibatalkan keluar dari semua total dan tidak dapat dikembalikan. Nomor dokumen tetap tercatat." action="?/void" confirmLabel="Batalkan Pendapatan" variant="danger" hidden={{ revenue_id: r.id }} trigger={{ label: 'Void', link: true, variant: 'danger', icon: 'trash', ariaLabel: 'Void pendapatan ' + r.number }}>
										{#snippet children({ errors })}
											<Field label="Alasan" error={errors.reason}>
												{#snippet children(a)}
													<textarea class="kf-textarea" id={a.id} name="reason" rows="3" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
												{/snippet}
											</Field>
										{/snippet}
									</FormDialog>
								{/if}
								{#if data.canAdjust && r.status === 'posted' && (r.allowed_actions?.includes('adjust') || data.closed.includes(r.date.slice(0, 7)))}
									<ActionLink icon="pencil" label="Koreksi" href="/period-locks/adjustments/new?kind=revenue_correction&source_id={r.id}&source_number={r.number}" />
								{/if}
							</span>
						{/if}
					{/snippet}
					{#snippet footer()}
						{#if s}
							<tr>
								<th scope="row" colspan="5" class="foot">Total tercatat</th>
								<td class="r">{rupiah(s.total_amount)}</td>
								<td></td>
							</tr>
						{/if}
					{/snippet}
				</DataTable>
				<Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
			{/if}
		</Card>
	{/if}
</div>

<style>
	.page {
		display: grid;
		gap: 12px;
		transition: opacity 0.15s;
	}
	.page.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.banner {
		margin: 0 0 12px;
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
	.sub {
		display: block;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.struck {
		text-decoration: line-through;
		color: var(--color-text-secondary);
	}
	.foot {
		text-align: right;
		padding: 12px;
	}
	.r {
		text-align: right;
	}
	.retry {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
</style>
