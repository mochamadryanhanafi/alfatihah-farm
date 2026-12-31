<script lang="ts">
	import { enhance } from '$app/forms';
	import SetupLink from '#lib/pengaturan/SetupLink.svelte';
	import { page } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import { cursorHref as nextHref, firstPageHref as firstHref } from '#lib/tim/helpers';
	import { monthLabel } from '#lib/tim/helpers';
	import { EMPLOYEE_STATUS_LABEL, label, PAYROLL_STATUS_LABEL, PAYROLL_STATUS_TONE, SHIFT_LABEL, TRANSFER_TYPE_LABEL } from '#lib/tim/labels';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import TimDialog from '#lib/tim/TimDialog.svelte';
	import TimField from '#lib/tim/TimField.svelte';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimPlacement from '#lib/tim/TimPlacement.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import TimScore from '#lib/tim/TimScore.svelte';
	import TimTaskStatus from '#lib/tim/TimTaskStatus.svelte';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import type { Payroll, StaffTransfer, Task } from '#lib/tim/types';

	let { data, form } = $props();
	let busy = $state<string | null>(null);
	// Kunci idempotensi undangan: satu per pembukaan halaman; kirim ulang tanpa ubah isian = percobaan yang sama.
	const idemKey = crypto.randomUUID();
	let dlg = $state({ invite: false, status: false });
	const submit = (key: string) => () => {
		busy = key;
		return async ({ result, update }: { result: { type: string }; update: (o?: { reset?: boolean }) => Promise<void> }) => {
			await update({ reset: false });
			busy = null;
			if (result.type === 'success') dlg = { invite: false, status: false };
		};
	};
	const err = (action: string, field: string) => (form && !form.ok && form.action === action ? form.errors?.[field] : undefined);
	const val = (action: string, field: string, fallback: string) => (form && form.action === action && form.values ? (form.values[field] ?? fallback) : fallback);
	$effect(() => {
		if (form && !form.ok && (form.action === 'invite' || form.action === 'status')) dlg[form.action] = true;
	});
	const e = $derived(data.employee);
	const mp = $derived(e?.monthly_performance);
	const n = (v: number) => v.toLocaleString('id-ID');

	const tabs = $derived([
		{ key: 'ringkasan', label: 'Ringkasan' },
		{ key: 'perpindahan', label: 'Riwayat Perpindahan' },
		...(data.showTasks ? [{ key: 'tugas', label: 'Tugas' }] : []),
		...(data.showPayroll ? [{ key: 'gaji', label: 'Gaji' }] : [])
	]);

	const trCols: Column[] = [
		{ key: 'date', label: 'Tanggal Efektif' },
		{ key: 'type', label: 'Jenis' },
		{ key: 'from', label: 'Asal' },
		{ key: 'to', label: 'Tujuan' },
		{ key: 'reason', label: 'Alasan' }
	];
	const taskCols: Column[] = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'number', label: 'Nomor' },
		{ key: 'title', label: 'JOBDESK' },
		{ key: 'status', label: 'Status' }
	];
	const payCols: Column[] = [
		{ key: 'month', label: 'Periode' },
		{ key: 'score', label: 'Skor' },
		{ key: 'total', label: 'Total' },
		{ key: 'status', label: 'Status' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
	const cursor = $derived(page.url.searchParams.get('cursor'));
	const nextOf = (p: { next_cursor?: string | null }) => (p.next_cursor ? nextHref(page.url, p.next_cursor) : undefined);
	const firstOf = () => (cursor ? firstHref(page.url) : undefined);
</script>

{#if data.loadError || !e}
	<PageHeader title="Detail ABK" />
	<TimLoadError title="Detail ABK tidak dapat dimuat" message={data.loadError ?? 'Data tidak ditemukan.'} href={page.url.pathname} />
{:else}
	<PageHeader title={e.name} subtitle={e.position?.name ?? 'Jabatan belum diisi'}>
		{#snippet actions()}
			<Badge tone={e.status === 'active' ? 'success' : 'neutral'}>{label(EMPLOYEE_STATUS_LABEL, e.status)}</Badge>
			{#if data.canManage}<Button variant="secondary" href="/employees/{e.id}/edit">Ubah</Button>{/if}
			{#if data.canManage && e.status === 'active'}<Button variant="secondary" href="/employee-movements/new?employee_id={e.id}">Pindahkan</Button>{/if}
			{#if data.canInvite}<Button variant="secondary" onclick={() => (dlg.invite = true)}>Undang Akun Login</Button>{/if}
			{#if data.canManage}<Button variant="secondary" onclick={() => (dlg.status = true)}>{e.status === 'active' ? 'Nonaktifkan' : 'Aktifkan'}</Button>{/if}
			{#if data.canViewPerformance}<Button variant="secondary" href="/performance/{e.id}">Performa</Button>{/if}
			<Button variant="ghost" href="/employees">Kembali ke daftar</Button>
		{/snippet}
	</PageHeader>

	{#if page.url.searchParams.get('dibuat') === '1'}
		<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>ABK berhasil ditambahkan.</span></p>
	{:else if page.url.searchParams.get('diubah') === '1'}
		<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>Data ABK berhasil diubah.</span></p>
	{/if}
	<TimBanner result={form} action="salary" />
	<TimBanner result={form} action="status" />
	{#if form?.ok}<TimBanner result={form} action="invite" />{/if}
	{#if form && 'setupUrl' in form && form.setupUrl}<SetupLink url={form.setupUrl} failed={form.setupFailed} />{/if}

	{#if data.sample}<TimSampleBanner what="Endpoint Data ABK" />{/if}

	{#if mp}
		<div class="grid4">
			<StatCard label="Tugas Bulan Ini" value={n(mp.task_count)} />
			<StatCard label="Tugas Selesai" value={n(mp.completed_count)} />
			<StatCard label="Tepat Waktu" value={n(mp.on_time_count)} />
			{#if mp.performance_score !== undefined}
				<div class="score">
					<span class="lbl">Skor Performa Bulan Ini</span>
					<TimScore score={mp.performance_score} />
				</div>
			{/if}
		</div>
	{/if}

	<nav class="tabs" aria-label="Bagian detail ABK">
		{#each tabs as t (t.key)}
			<a href="?tab={t.key}" class:on={data.tab === t.key} aria-current={data.tab === t.key ? 'page' : undefined}>{t.label}</a>
		{/each}
	</nav>

	{#if data.tab === 'ringkasan'}
		<div class="two">
			<Card>
				<h3>Informasi</h3>
				<dl>
					<dt>Jabatan</dt>
					<dd>{e.position?.name ?? '—'}</dd>
					{#if e.placement}
						<dt>Penempatan saat ini</dt>
						<dd>{e.placement.pen.name} · Blok {e.placement.block.name} · Shift {label(SHIFT_LABEL, e.placement.shift)}</dd>
						<dt>Sejak</dt>
						<dd>{date(e.placement.since_date)}</dd>
					{:else}
						<dt>Penempatan saat ini</dt>
						<dd>Belum ditempatkan</dd>
					{/if}
					<dt>Akun login</dt>
					<dd>{e.has_login_account ? 'Terhubung akun login' : 'Belum terhubung'}</dd>
					{#if e.phone}<dt>No. HP</dt><dd>{e.phone}</dd>{/if}
					{#if e.join_date}<dt>Tanggal masuk</dt><dd>{date(e.join_date)}</dd>{/if}
					{#if e.notes}<dt>Catatan</dt><dd>{e.notes}</dd>{/if}
				</dl>
			</Card>
			{#if e.salary}
				<Card>
					<h3>Gaji</h3>
					<dl>
						<dt>Gaji pokok</dt>
						<dd>{rupiah(e.salary.base_salary_amount)}</dd>
						<dt>Insentif</dt>
						<dd>{rupiah(e.salary.incentive_amount)}</dd>
						<dt>Potongan</dt>
						<dd>{rupiah(e.salary.deduction_amount)}</dd>
					</dl>
					{#if data.canSalary}
						<form class="sal" method="POST" action="?/salary" use:enhance={submit('salary')} novalidate>
							<input type="hidden" name="version" value={e.version ?? 0} />
							<TimField label="Gaji pokok (Rp)" error={err('salary', 'base_salary_amount')}>
								{#snippet children(a)}<input id={a.id} name="base_salary_amount" type="text" inputmode="numeric" autocomplete="off" value={val('salary', 'base_salary_amount', String(e.salary!.base_salary_amount))} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
							</TimField>
							<TimField label="Insentif (Rp)" optional error={err('salary', 'incentive_amount')}>
								{#snippet children(a)}<input id={a.id} name="incentive_amount" type="text" inputmode="numeric" autocomplete="off" value={val('salary', 'incentive_amount', String(e.salary!.incentive_amount))} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
							</TimField>
							<TimField label="Potongan (Rp)" optional error={err('salary', 'deduction_amount')}>
								{#snippet children(a)}<input id={a.id} name="deduction_amount" type="text" inputmode="numeric" autocomplete="off" value={val('salary', 'deduction_amount', String(e.salary!.deduction_amount))} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
							</TimField>
							<p class="hint">Hanya memengaruhi slip gaji yang dibuat sesudahnya.</p>
							<Button type="submit" busy={busy === 'salary'} disabled={busy !== null}>Simpan Gaji Pokok</Button>
						</form>
					{/if}
				</Card>
			{/if}
		</div>
	{:else if data.tab === 'perpindahan' && data.transfers}
		{@const r = data.transfers}
		{#if r.loadError}
			<TimLoadError title="Riwayat perpindahan tidak dapat dimuat" message={r.loadError} href="?tab=perpindahan" />
		{:else}
			{#if r.sample}<TimSampleBanner what="Endpoint Perpindahan ABK" />{/if}
			<Card pad={false}>
				{#if r.items.length === 0}
					<EmptyState icon="circle-alert" title="Belum ada riwayat perpindahan" description="ABK ini belum memiliki catatan perpindahan." />
				{:else}
					<DataTable columns={trCols} rows={r.items as StaffTransfer[]} rowKey={(x) => x.id}>
						{#snippet cell(x, c)}
							{#if c.key === 'date'}{date(x.effective_date)}
							{:else if c.key === 'type'}<Badge>{label(TRANSFER_TYPE_LABEL, x.type)}</Badge>
							{:else if c.key === 'from'}<TimPlacement side={x.from} />
							{:else if c.key === 'to'}<TimPlacement side={x.to} />
							{:else}{x.reason}
							{/if}
						{/snippet}
					</DataTable>
					<Pagination shown={r.items.length} total={r.page.total} hasMore={r.page.has_more} nextHref={nextOf(r.page)} firstHref={firstOf()} />
				{/if}
			</Card>
		{/if}
	{:else if data.tab === 'tugas' && data.tasks}
		{@const r = data.tasks}
		{#if r.loadError}
			<TimLoadError title="Tugas tidak dapat dimuat" message={r.loadError} href="?tab=tugas" />
		{:else}
			{#if r.sample}<TimSampleBanner what="Endpoint Tugas" />{/if}
			<Card pad={false}>
				{#if r.items.length === 0}
					<EmptyState icon="circle-alert" title="Belum ada tugas" description="ABK ini belum memiliki tugas." />
				{:else}
					<DataTable columns={taskCols} rows={r.items as Task[]} rowKey={(x) => x.id}>
						{#snippet cell(x, c)}
							{#if c.key === 'date'}{date(x.date)}
							{:else if c.key === 'number'}<a href="/tasks/{x.id}">{x.number}</a>
							{:else if c.key === 'title'}{x.title}
							{:else}<TimTaskStatus status={x.status} />
							{/if}
						{/snippet}
					</DataTable>
					<Pagination shown={r.items.length} total={r.page.total} hasMore={r.page.has_more} nextHref={nextOf(r.page)} firstHref={firstOf()} />
				{/if}
			</Card>
		{/if}
	{:else if data.tab === 'gaji' && data.payrolls}
		{@const r = data.payrolls}
		{#if r.loadError}
			<TimLoadError title="Riwayat gaji tidak dapat dimuat" message={r.loadError} href="?tab=gaji" />
		{:else}
			{#if r.sample}<TimSampleBanner what="Endpoint Gaji Tim Kandang" />{/if}
			<Card pad={false}>
				{#if r.items.length === 0}
					<EmptyState icon="circle-alert" title="Belum ada slip gaji" description="ABK ini belum memiliki slip gaji." />
				{:else}
					<DataTable columns={payCols} rows={r.items as Payroll[]} rowKey={(x) => x.id}>
						{#snippet cell(x, c)}
							{#if c.key === 'month'}{monthLabel(x.month)}
							{:else if c.key === 'score'}{#if x.performance_score !== null}<TimScore score={x.performance_score} />{:else}—{/if}
							{:else if c.key === 'total'}{#if x.total_amount !== undefined}{rupiah(x.total_amount)}{:else}—{/if}
							{:else if c.key === 'status'}<Badge tone={PAYROLL_STATUS_TONE[x.status] ?? 'neutral'}>{label(PAYROLL_STATUS_LABEL, x.status)}</Badge>
							{:else}<ActionLink icon="eye" label="Detail" href="/payrolls/{x.id}" />
							{/if}
						{/snippet}
					</DataTable>
					<Pagination shown={r.items.length} total={r.page.total} hasMore={r.page.has_more} nextHref={nextOf(r.page)} firstHref={firstOf()} />
				{/if}
			</Card>
		{/if}
	{/if}
{/if}

{#if e && data.canInvite}
	<TimDialog bind:open={dlg.invite} title="Undang Akun Login" description="Server membuat akun login untuk ABK ini dan mengirim undangan untuk mengatur kata sandi.">
		<form method="POST" action="?/invite" use:enhance={submit('invite')} class="dform" novalidate>
			<input type="hidden" name="idem" value={idemKey} />
			<TimBanner result={form} action="invite" />
			<TimField label="Email" error={err('invite', 'email')}>
				{#snippet children(a)}<input id={a.id} name="email" type="email" autocomplete="off" value={val('invite', 'email', '')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
			</TimField>
			{#if data.roles && data.roles.length > 0}
				<TimField label="Role" optional error={err('invite', 'role_id')}>
					{#snippet children(a)}
						<select id={a.id} name="role_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
							<option value="">Role bawaan ABK</option>
							{#each data.roles as r (r.id)}<option value={r.id}>{r.label}</option>{/each}
						</select>
					{/snippet}
				</TimField>
			{/if}
			<Button type="submit" busy={busy === 'invite'} disabled={busy !== null}>Kirim Undangan</Button>
		</form>
	</TimDialog>
{/if}
{#if e && data.canManage}
	<TimDialog bind:open={dlg.status} title={e.status === 'active' ? 'Nonaktifkan ABK' : 'Aktifkan ABK'} description={e.status === 'active' ? 'ABK nonaktif tidak muncul di pilihan ABK dan tidak bisa menjadi PIC tugas baru. Penempatan dan riwayat tidak dihapus.' : 'ABK kembali muncul di pilihan ABK.'}>
		<form method="POST" action="?/status" use:enhance={submit('status')} class="dform">
			<input type="hidden" name="version" value={e.version ?? 0} />
			<input type="hidden" name="status" value={e.status === 'active' ? 'inactive' : 'active'} />
			<TimBanner result={form} action="status" />
			<Button type="submit" variant={e.status === 'active' ? 'danger' : 'primary'} busy={busy === 'status'} disabled={busy !== null}>{e.status === 'active' ? 'Nonaktifkan' : 'Aktifkan'}</Button>
		</form>
	</TimDialog>
{/if}

<style>
	.grid4 {
		display: grid;
		grid-template-columns: repeat(4, 1fr);
		gap: 16px;
		margin-bottom: 16px;
	}
	.score {
		display: grid;
		gap: 6px;
		align-content: start;
		padding: 16px;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
	}
	.lbl {
		font: 500 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.sal,
	.dform {
		display: grid;
		gap: 12px;
		justify-items: start;
	}
	.sal {
		margin-top: 16px;
		padding-top: 16px;
		border-top: var(--border-width) solid var(--color-border);
	}
	.sal :global(.f),
	.dform :global(.f) {
		width: 100%;
	}
	.hint {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.tabs {
		display: flex;
		gap: 4px;
		margin-bottom: 16px;
		border-bottom: var(--border-width) solid var(--color-border);
		overflow-x: auto;
	}
	.tabs a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 14px;
		border-bottom: 2px solid transparent;
		font: 600 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
		text-decoration: none;
		white-space: nowrap;
	}
	.tabs a.on {
		color: var(--color-brand-700);
		border-bottom-color: var(--color-brand-600);
	}
	.two {
		display: grid;
		grid-template-columns: 2fr 1fr;
		gap: 16px;
	}
	h3 {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	dl {
		display: grid;
		grid-template-columns: max-content 1fr;
		gap: 8px 16px;
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	dt {
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
	}
	@media (max-width: 720px) {
		.grid4,
		.two {
			grid-template-columns: 1fr;
		}
	}
</style>
