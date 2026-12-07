<script lang="ts">
	import { page as appPage, navigating } from '$app/state';
	import { bucketLabel, date, dateTime } from '#lib/format/index';
	import { label, PERIOD_STATUS_LABEL, periodStatusTone } from '#lib/keuangan/labels';
	import { MONTH_NAMES } from '#lib/keuangan/act';
	import type { PeriodClosePreview } from '#lib/keuangan/types';
	import Field from '#lib/keuangan/ui/Field.svelte';
	import FormDialog from '#lib/keuangan/ui/FormDialog.svelte';
	import '#lib/keuangan/ui/form.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	// Bulan terakhir yang sudah berakhir (bulan berjalan belum boleh ditutup).
	const defaultPeriod = $derived.by(() => {
		const [y, m] = data.today.split('-').map(Number);
		return m === 1 ? { year: y - 1, month: 12 } : { year: y, month: m - 1 };
	});
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);

	const columns: Column[] = [
		{ key: 'period', label: 'Periode', min: '110px' },
		{ key: 'range', label: 'Rentang Tanggal', min: '190px' },
		{ key: 'status', label: 'Status' },
		{ key: 'closed', label: 'Ditutup', min: '170px' },
		{ key: 'note', label: 'Catatan', min: '160px' },
		{ key: 'reopened', label: 'Dibuka Kembali', min: '190px' },
		{ key: 'actions', label: 'Aksi' }
	];
</script>

<PageHeader title="Tutup Periode" subtitle="Periode yang CLOSED mengunci semua transaksi bertanggal di dalamnya — koreksi hanya melalui Adjustment.">
	{#snippet actions()}
		{#if data.canAdjustments}
			<Button variant="secondary" href="/period-locks/adjustments">Adjustment ({data.summary?.pending_adjustment_count ?? 0} menunggu)</Button>
		{/if}
		{#if data.canManage}
			<FormDialog
				title="Tutup Periode"
				description="Periode yang ditutup mengunci semua transaksi bertanggal di dalamnya. Koreksi setelahnya hanya lewat Adjustment."
				action="?/close"
				confirmLabel="Tutup Periode"
				variant="danger"
				secondary={{ label: 'Periksa', action: '?/preview' }}
				trigger={{ label: 'Tutup Periode', variant: 'primary' }}
			>
				{#snippet children({ errors, extra, clearExtra })}
					{@const pv = (extra?.preview as PeriodClosePreview | undefined) ?? null}
					<div class="kf-grid two" oninput={clearExtra} role="presentation">
						<Field label="Bulan" error={errors.period}>
							{#snippet children(a)}
								<select class="kf-select" id={a.id} name="month" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}>
									{#each MONTH_NAMES as nm, i (nm)}<option value={i + 1} selected={i + 1 === defaultPeriod.month}>{nm}</option>{/each}
								</select>
							{/snippet}
						</Field>
						<Field label="Tahun">
							{#snippet children(a)}
								<input class="kf-input" id={a.id} name="year" type="text" inputmode="numeric" maxlength="4" value={defaultPeriod.year} />
							{/snippet}
						</Field>
						<Field label="Catatan" optional wide error={errors.note}>
							{#snippet children(a)}
								<textarea class="kf-textarea" id={a.id} name="note" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
							{/snippet}
						</Field>
					</div>
					{#if pv}
						<section class="pv" aria-live="polite">
							<h3>Periode {pv.period}</h3>
							{#if !pv.can_close}
								<p class="warn"><Icon name="circle-alert" size={16} /> {pv.reason_code === 'already_closed' ? 'Periode sudah ditutup.' : 'Periode yang belum berakhir tidak dapat ditutup.'}</p>
							{/if}
							{#each pv.warnings as w (w.code)}<p class="warn"><Icon name="circle-alert" size={16} /> {w.message}</p>{/each}
							{#if pv.warnings.length}
								<label class="kf-check"><input type="checkbox" name="acknowledge_warnings" /> Saya sudah membaca {pv.warnings.length} peringatan dan ingin melanjutkan.</label>
							{:else if pv.can_close}
								<p class="kf-muted">Tidak ada peringatan.</p>
							{/if}
						</section>
					{/if}
				{/snippet}
			</FormDialog>
		{/if}
	{/snippet}
</PageHeader>

{#if form?.notice}
	<p class="banner kf-notice" role="status">{form.notice}</p>
{/if}
{#if data.flash === 'adjusted'}
	<p class="banner kf-notice" role="status">Adjustment berhasil diajukan.</p>
{/if}

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Data contoh: endpoint periode akuntansi belum diimplementasikan di API, baris di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title="Periode tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href={appPage.url.pathname + appPage.url.search}>Coba lagi</a>
			</EmptyState>
		</Card>
	{:else}
		{#if s}
			<div class="grid3">
				<StatCard label="Periode Ditutup" value={s.closed_count.toLocaleString('id-ID')} sub="status CLOSED" />
				<StatCard label="Terakhir Ditutup" value={s.last_closed_period ? bucketLabel(s.last_closed_period) : '—'} />
				<StatCard label="Adjustment Menunggu Persetujuan" value={s.pending_adjustment_count.toLocaleString('id-ID')} tone={s.pending_adjustment_count > 0 ? 'warning' : 'neutral'} />
			</div>
		{/if}

		<FilterBar q={data.q.q ?? ''} placeholder="Cari nama periode atau catatan…" activeCount={data.activeCount} resetHref="/period-locks">
			<label>
				<span>Status</span>
				<select name="status">
					<option value="">Semua</option>
					{#each Object.entries(PERIOD_STATUS_LABEL) as [k, v] (k)}
						<option value={k} selected={k === data.q.status}>{v}</option>
					{/each}
				</select>
			</label>
			<label>
				<span>Tahun</span>
				<input type="text" name="year" inputmode="numeric" maxlength="4" placeholder="2026" value={data.q.year ?? ''} />
			</label>
		</FilterBar>

		<Card pad={false}>
			{#if data.rows.length === 0}
				{#if data.filtered}
					<EmptyState icon="search" title="Tidak ada periode yang cocok" description="Tidak ada periode yang cocok dengan pencarian atau saringan Anda. Ubah saringan atau setel ulang.">
						<a class="retry" href="/period-locks">Reset</a>
					</EmptyState>
				{:else}
					<EmptyState icon="circle-alert" title="Belum ada periode yang ditutup" description="Periode yang ditutup akan tampil di sini." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'period'}
							<strong>{bucketLabel(r.period)}</strong>
						{:else if c.key === 'range'}
							{date(r.date_from)} – {date(r.date_to)}
						{:else if c.key === 'status'}
							<Badge tone={periodStatusTone(r.status)}>{label(PERIOD_STATUS_LABEL, r.status)}</Badge>
						{:else if c.key === 'closed'}
							{#if r.closed_at}
								{dateTime(r.closed_at)}
								{#if r.closed_by}<span class="sub">oleh {r.closed_by.name}</span>{/if}
							{:else}—{/if}
						{:else if c.key === 'note'}
							{r.note ?? '—'}
						{:else if c.key === 'actions'}
							{#if data.canManage && r.allowed_actions.includes('reopen')}
								<FormDialog title="Buka Kembali Periode {r.period}" description="Transaksi bertanggal di periode ini dapat diubah langsung lagi. Alasan dicatat di Audit Trail." action="?/reopen" confirmLabel="Buka Kembali" variant="danger" hidden={{ period_id: r.id, version: String(r.version) }} trigger={{ label: 'Buka Kembali', link: true, variant: 'danger', icon: 'x', ariaLabel: 'Buka kembali periode ' + r.period }}>
									{#snippet children({ errors })}
										<Field label="Alasan" error={errors.reason}>
											{#snippet children(a)}
												<textarea class="kf-textarea" id={a.id} name="reason" rows="3" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
											{/snippet}
										</Field>
									{/snippet}
								</FormDialog>
							{/if}
						{:else if c.key === 'reopened'}
							{#if r.reopened_at}
								{dateTime(r.reopened_at)}
								{#if r.reopened_by}<span class="sub">oleh {r.reopened_by.name}</span>{/if}
								{#if r.reopen_reason}<span class="sub">{r.reopen_reason}</span>{/if}
							{:else}—{/if}
						{/if}
					{/snippet}
				</DataTable>
				<Pagination shown={data.rows.length} total={data.page.total} hasMore={data.page.has_more} nextHref={data.nextUrl} firstHref={data.firstUrl} />
			{/if}
		</Card>
	{/if}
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
	.grid3 {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	@media (min-width: 960px) {
		.grid3 {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
	}
	.pv {
		padding: 12px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		display: grid;
		gap: 8px;
	}
	.pv h3 {
		margin: 0;
		font: 600 14px/20px var(--font-sans);
	}
	.warn {
		display: flex;
		gap: 6px;
		align-items: center;
		margin: 0;
		font: 400 13px/18px var(--font-sans);
	}
	.sub {
		display: block;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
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
