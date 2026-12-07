<script lang="ts">
	import { page as appPage, navigating } from '$app/state';
	import { date, dateTime, rupiah } from '#lib/format/index';
	import { ADJUSTMENT_KIND_LABEL, ADJUSTMENT_STATUS_LABEL, adjustmentStatusTone, label } from '#lib/keuangan/labels';
	import Field from '#lib/keuangan/ui/Field.svelte';
	import FormDialog from '#lib/keuangan/ui/FormDialog.svelte';
	import '#lib/keuangan/ui/form.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const loading = $derived(Boolean(navigating.to));
	const s = $derived(data.summary);

	const columns: Column[] = [
		{ key: 'number', label: 'Nomor', min: '150px' },
		{ key: 'kind', label: 'Jenis' },
		{ key: 'source', label: 'Dokumen Sumber', min: '160px' },
		{ key: 'effective', label: 'Tanggal Efektif' },
		{ key: 'amount', label: 'Nominal Koreksi', align: 'right', min: '140px' },
		{ key: 'requester', label: 'Pengaju', min: '150px' },
		{ key: 'status', label: 'Status', min: '130px' },
		{ key: 'actions', label: 'Aksi' }
	];
	const sourceHref = (t: string, id: string) => (t === 'expense' ? `/costs/${id}` : null);
</script>

<PageHeader title="Adjustment" subtitle="Koreksi dokumen di periode yang sudah ditutup. Mengajukan tidak mengubah angka apa pun; angka berubah setelah disetujui.">
	{#snippet actions()}
		<Button variant="secondary" href="/period-locks">Kembali</Button>
		{#if data.canAdjust}<Button href="/period-locks/adjustments/new">Ajukan Adjustment</Button>{/if}
	{/snippet}
</PageHeader>

{#if form?.notice}<p class="banner kf-notice" role="status">{form.notice}</p>{/if}
{#if data.flash === 'adjusted'}<p class="banner kf-notice" role="status">Adjustment berhasil diajukan.</p>{/if}

<div class="page" class:loading aria-busy={loading}>
	{#if data.loadError}
		<Card pad={false}>
			<EmptyState icon="circle-alert" title={data.forbidden ? 'Adjustment tidak dapat dibuka' : 'Adjustment tidak dapat dimuat'} description={data.loadError}>
				<a class="retry" href={appPage.url.pathname + appPage.url.search}>Coba lagi</a>
			</EmptyState>
		</Card>
	{:else}
		{#if s}
			<div class="grid3">
				<StatCard label="Menunggu" value={s.pending_count.toLocaleString('id-ID')} tone={s.pending_count > 0 ? 'warning' : 'neutral'} />
				<StatCard label="Disetujui" value={s.approved_count.toLocaleString('id-ID')} />
				<StatCard label="Ditolak" value={s.rejected_count.toLocaleString('id-ID')} />
			</div>
		{/if}

		<FilterBar q={data.q.q ?? ''} placeholder="Cari nomor, nomor sumber, deskripsi…" activeCount={data.activeCount} resetHref="/period-locks/adjustments">
			<label>
				<span>Status</span>
				<select name="status">
					<option value="">Semua</option>
					{#each Object.entries(ADJUSTMENT_STATUS_LABEL) as [k, v] (k)}<option value={k} selected={k === data.q.status}>{v}</option>{/each}
				</select>
			</label>
			<label>
				<span>Jenis</span>
				<select name="kind">
					<option value="">Semua</option>
					{#each Object.entries(ADJUSTMENT_KIND_LABEL) as [k, v] (k)}<option value={k} selected={k === data.q.kind}>{v}</option>{/each}
				</select>
			</label>
			<label>
				<span>Periode sumber</span>
				<input type="text" name="period" placeholder="2026-05" maxlength="7" value={data.q.period ?? ''} />
			</label>
		</FilterBar>

		<Card pad={false}>
			{#if data.rows.length === 0}
				{#if data.filtered}
					<EmptyState icon="search" title="Tidak ada adjustment yang cocok" description="Tidak ada adjustment yang cocok dengan pencarian atau saringan Anda. Ubah saringan atau setel ulang.">
						<a class="retry" href="/period-locks/adjustments">Reset</a>
					</EmptyState>
				{:else}
					<EmptyState icon="circle-alert" title="Belum ada adjustment" description="Adjustment yang diajukan akan tampil di sini." />
				{/if}
			{:else}
				<DataTable {columns} rows={data.rows} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'number'}
							<strong>{r.number}</strong>
							{#if r.description}<span class="sub">{r.description}</span>{/if}
							<span class="sub">Alasan: {r.reason}</span>
						{:else if c.key === 'kind'}
							{label(ADJUSTMENT_KIND_LABEL, r.kind)}
						{:else if c.key === 'source'}
							{#if sourceHref(r.source.type, r.source.id)}<a href={sourceHref(r.source.type, r.source.id)}>{r.source.number}</a>{:else}{r.source.number}{/if}
							<span class="sub">{date(r.source.date)} · periode {r.source_period}</span>
						{:else if c.key === 'effective'}
							{date(r.effective_date)}
						{:else if c.key === 'amount'}
							<span class={r.amount_delta < 0 ? 'dec' : 'inc'}>{r.amount_delta < 0 ? '−' : '+'} {rupiah(Math.abs(r.amount_delta))}</span>
						{:else if c.key === 'requester'}
							{r.requested_by.name}
							<span class="sub">{dateTime(r.requested_at)}</span>
						{:else if c.key === 'status'}
							<Badge tone={adjustmentStatusTone(r.status)}>{label(ADJUSTMENT_STATUS_LABEL, r.status)}</Badge>
							{#if r.decided_by}<span class="sub">oleh {r.decided_by.name}{r.decision_note ? `: ${r.decision_note}` : ''}</span>{/if}
							{#if r.result}<span class="sub">Entri {r.result.number}</span>{/if}
						{:else if c.key === 'actions'}
							<span class="kf-rowacts">
								{#if r.allowed_actions.includes('approve')}
									<FormDialog title="Setujui Adjustment {r.number}" description="Menyetujui membuat entri koreksi bertanggal {date(r.effective_date)} sebesar {rupiah(Math.abs(r.amount_delta))} ({r.amount_delta < 0 ? 'mengurangi' : 'menambah'})." action="?/approve" confirmLabel="Setujui" hidden={{ adjustment_id: r.id, version: String(r.version) }} trigger={{ label: 'Setujui', link: true, icon: 'check', ariaLabel: 'Setujui adjustment ' + r.number }}>
										{#snippet children({ errors })}
											<Field label="Catatan" optional error={errors.note} hint="Maksimal 300 karakter.">
												{#snippet children(a)}
													<textarea class="kf-textarea" id={a.id} name="note" rows="2" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
												{/snippet}
											</Field>
										{/snippet}
									</FormDialog>
								{/if}
								{#if r.allowed_actions.includes('reject')}
									<FormDialog title="Tolak Adjustment {r.number}" description="Tidak ada entri koreksi yang dibuat." action="?/reject" confirmLabel="Tolak Adjustment" variant="danger" hidden={{ adjustment_id: r.id, version: String(r.version) }} trigger={{ label: 'Tolak', link: true, variant: 'danger', icon: 'x', ariaLabel: 'Tolak adjustment ' + r.number }}>
										{#snippet children({ errors })}
											<Field label="Catatan" error={errors.note} hint="Wajib, 5–500 karakter.">
												{#snippet children(a)}
													<textarea class="kf-textarea" id={a.id} name="note" rows="3" aria-invalid={a.invalid ? 'true' : undefined} aria-describedby={a.describedby}></textarea>
												{/snippet}
											</Field>
										{/snippet}
									</FormDialog>
								{/if}
							</span>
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
	.sub {
		display: block;
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.inc {
		color: var(--color-success);
	}
	.dec {
		color: var(--color-danger);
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
