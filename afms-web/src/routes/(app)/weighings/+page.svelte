<script lang="ts">
	import { enhance } from '$app/forms';
	import { invalidateAll } from '$app/navigation';
	import { navigating, page } from '$app/state';
	import { tick } from 'svelte';
	import { date as fmtDate, weight } from '#lib/format/index';
	import { locationText, signedPercent, signedWeight } from '#lib/kesehatan/labels';
	import FormField from '#lib/kesehatan/FormField.svelte';
	import KesehatanDialog from '#lib/kesehatan/KesehatanDialog.svelte';
	import type { OverdueLivestock, Weighing } from '#lib/kesehatan/types';
	import { firstHref, nextHref } from '#lib/kesehatan/paging';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import FilterBar from '#lib/ui/FilterBar.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import FlashNotice from '#lib/ternakform/FlashNotice.svelte';
	import ExportButtons from '#lib/impor/ExportButtons.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import Pagination from '#lib/ui/Pagination.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	const loading = $derived(Boolean(navigating.to));
	const n = (v: number) => v.toLocaleString('id-ID');
	// Kartu dan judul tabel memakai angka yang sama; overdue_count memuat yang belum pernah ditimbang.
	const neverCount = $derived(data.summary?.never_weighed_count ?? 0);
	const lateCount = $derived((data.summary?.overdue_count ?? 0) - neverCount);

	// ---- Modal Input Timbang (satu ekor) ----
	let createOpen = $state(false);
	let createBusy = $state(false);
	let cv = $state({ date: '', eartag: '', weight_kg: '', notes: '' });
	function openCreate(eartag = '') {
		cv = { date: '', eartag, weight_kg: '', notes: '' };
		toast = null;
		createOpen = true;
	}

	// ---- Modal Koreksi Bobot ----
	let correctOpen = $state(false);
	let correctBusy = $state(false);
	let target = $state<Weighing | null>(null);
	let kv = $state({ new_weight_kg: '', reason: '' });
	function openCorrect(w: Weighing) {
		target = w;
		kv = { new_weight_kg: '', reason: '' };
		toast = null;
		correctOpen = true;
	}

	let toast = $state<{ message: string; detail: string; warning: string | null } | null>(null);

	const fe = $derived(form && 'fields' in form ? form : null);
	const createErr = $derived(fe?.form === 'create' ? fe : null);
	const correctErr = $derived(fe?.form === 'correct' ? fe : null);
	const cf = $derived<Record<string, string>>(createErr?.fields ?? {});
	const kf = $derived<Record<string, string>>(correctErr?.fields ?? {});

	$effect(() => {
		if (!form) return;
		if ('success' in form && form.success) {
			createOpen = false;
			correctOpen = false;
			toast = { message: form.message, detail: form.detail, warning: form.warning };
		} else if ('fields' in form) {
			if (form.form === 'create') createOpen = true;
			if (form.form === 'correct') correctOpen = true;
			// fokus ke galat pertama
			tick().then(() => document.querySelector<HTMLElement>('dialog[open] [aria-invalid="true"]')?.focus());
		}
	});

	const todayHref = '/weighings';

	const neverCols: Column[] = $derived([
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		{ key: 'w', label: 'Bobot Awal', align: 'right' },
		// TODO(design): kolom "Tanggal Masuk" (DESIGN §5.3) tidak ada di OverdueLivestock (kontrak 02-ternak §4.5)
		...(data.canManage ? [{ key: 'act', label: 'Aksi', align: 'right' as const }] : [])
	]);
	const lateCols: Column[] = $derived([
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		{ key: 'last', label: 'Tgl Timbang Terakhir' },
		{ key: 'days', label: 'Belum Ditimbang', align: 'right' },
		...(data.canManage ? [{ key: 'act', label: 'Aksi', align: 'right' as const }] : [])
	]);
	const resultCols: Column[] = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'pen', label: 'Kandang' },
		{ key: 'block', label: 'Blok' },
		// TODO(design): DESIGN §5.3 menamai kolom ini "Bobot Awal", kontrak mengirim previous_weight_g (bobot sebelumnya)
		{ key: 'prev', label: 'Bobot Sebelumnya', align: 'right' },
		{ key: 'w', label: 'Bobot Timbang (kg)', align: 'right' },
		{ key: 'delta', label: 'Selisih (kg)', align: 'right' },
		{ key: 'officer', label: 'Operator' },
		{ key: 'notes', label: 'Catatan' },
		{ key: 'act', label: 'Aksi', align: 'right' }
	];
	const hasActions = $derived(data.rows.some((r: Weighing) => r.allowed_actions.includes('correct')));
	const resultColsShown = $derived(hasActions ? resultCols : resultCols.filter((c) => c.key !== 'act'));
</script>

<PageHeader title="Penimbangan" subtitle="Pilih tanggal dan catat bobot ternak.">
	{#snippet actions()}
		{#if data.canExport}<ExportButtons formats={[{ format: 'xlsx', label: 'Export Excel', action: `?/export&${page.url.searchParams}` }]} formError={form?.exportError} />{/if}
		{#if data.importHref}<Button variant="secondary" href={data.importHref}>Import Excel/CSV</Button>{/if}
		{#if data.canManage}<Button variant="secondary" href="/weighings/new">Timbang per Kandang / Blok</Button>{/if}
		{#if data.canManage}<Button onclick={() => openCreate()}>Input Timbang</Button>{/if}
	{/snippet}
</PageHeader>

<FlashNotice messages={{ batch: { text: '{e} bobot tersimpan.' } }} />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data dummy.</strong> Data asli penimbangan belum ada, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.dateInvalid}
	<!-- TODO(design): teks galat tanggal belum ada di DESIGN.md -->
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>Tanggal tidak valid atau melewati hari ini. Menampilkan data hari ini.</span>
	</p>
{/if}
{#if toast}
	<div class="banner ok" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>{toast.message}</strong> {toast.detail}{#if toast.warning}<br />{toast.warning}{/if}</span>
	</div>
{/if}

<form class="daterow" method="GET">
	<label>
		Tanggal penimbangan
		<input class="date" type="date" name="date" value={data.date} max={data.today} required />
	</label>
	<button type="submit" class="go">Tampilkan</button>
	<a class="today" href={todayHref}>Hari ini</a>
</form>

<div class="page" class:loading aria-busy={loading}>
	{#if data.summary}
		{@const s = data.summary}
		<div class="grid4">
			<StatCard label="Ditimbang pada {fmtDate(data.date)}" value={n(s.weighed_count)} sub="ekor" />
			<StatCard label="Rata-rata Bobot" value={s.weighed_count > 0 ? weight(s.avg_weight_g) : '—'} />
			<StatCard label="Belum Pernah Ditimbang" value={n(neverCount)} tone={neverCount > 0 ? 'warning' : 'neutral'} sub="ekor" />
			<!-- TODO(design): "Sudah ≥ N Hari Tidak Ditimbang" — N adalah pengaturan farm yang tidak dikirim API -->
			<StatCard label="Lewat Jadwal Timbang" value={n(lateCount)} tone={lateCount > 0 ? 'warning' : 'neutral'} sub="ekor · pernah ditimbang" />
		</div>
	{/if}

	{#if !data.loadError}
		<div class="two">
			{#each [{ key: 'never', title: 'Belum Pernah Ditimbang', count: neverCount, ...data.never, cols: neverCols }, { key: 'late', title: 'Lewat Jadwal Timbang', count: lateCount, ...data.late, cols: lateCols }] as c (c.key)}
				<Card pad={false}>
					<div class="card-head">
						<h2>{c.title} <span class="cnt">{n(c.count)}</span></h2>
						{#if data.canManage}<Button variant="secondary" onclick={() => openCreate()}>Mulai Timbang</Button>{/if}
					</div>
					{#if c.error}
						<EmptyState icon="circle-alert" title="Data penimbangan tidak dapat dimuat" description={c.error} />
					{:else if c.rows.length === 0}
						<EmptyState icon="scale" title="Tidak ada ternak" description="Semua ternak aktif sudah masuk jadwal timbang." />
					{:else}
						<DataTable columns={c.cols} rows={c.rows as OverdueLivestock[]} rowKey={(r) => r.livestock.id}>
							{#snippet cell(r, col)}
								{#if col.key === 'eartag'}<strong>{r.livestock.eartag}</strong>
								{:else if col.key === 'pen'}{r.livestock.location?.pen_name ?? '—'}
								{:else if col.key === 'block'}{r.livestock.location?.block_code ?? '—'}
								{:else if col.key === 'w'}{weight(r.last_weight_g)}
								{:else if col.key === 'last'}{r.last_weighed_on ? fmtDate(r.last_weighed_on) : '—'}
								{:else if col.key === 'days'}{r.days_since_last_weighing === null ? '—' : `${n(r.days_since_last_weighing)} hari`}
								{:else if col.key === 'act'}<span class="row-actions"><ActionLink icon="scale" label="Timbang" onclick={() => openCreate(r.livestock.eartag)} /></span>
								{/if}
							{/snippet}
						</DataTable>
						{#if c.count > c.rows.length}<p class="more">Menampilkan {n(c.rows.length)} dari {n(c.count)} ternak</p>{/if}
					{/if}
				</Card>
			{/each}
		</div>
	{/if}

	<Card pad={false}>
		<div class="card-head"><h2>Hasil Penimbangan</h2></div>
		<div class="filters">
			<FilterBar q={data.q} placeholder="Cari eartag…" resetHref="/weighings?date={data.date}" activeCount={data.includeSuperseded ? 1 : 0} hiddenFields={{ date: data.date }}>
				<!-- TODO(design): saringan Kandang & Blok menunggu endpoint lookup (pen_id/block_id) -->
				<label class="chk"><span>&nbsp;</span><span class="chk-in"><input type="checkbox" name="include_superseded" value="true" checked={data.includeSuperseded} /> Tampilkan yang dikoreksi</span></label>
			</FilterBar>
		</div>
		{#if data.loadError}
			<EmptyState icon="circle-alert" title="Data penimbangan tidak dapat dimuat" description={data.loadError}>
				<a class="retry" href="/weighings?date={data.date}">Coba lagi</a>
			</EmptyState>
		{:else if data.rows.length === 0}
			{#if data.filtered}
				<EmptyState icon="search" title="Penimbangan tidak ditemukan" description="Tidak ada catatan yang cocok dengan pencarian atau saringan. Ubah kata kunci atau Reset." />
			{:else}
				<EmptyState icon="scale" title="Belum ada penimbangan pada {fmtDate(data.date)}" description="Catatan timbang pada tanggal ini akan tampil di sini." />
			{/if}
		{:else}
			<DataTable columns={resultColsShown} rows={data.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, col)}
					{#if col.key === 'date'}{fmtDate(r.date)}
					{:else if col.key === 'eartag'}<strong>{r.livestock.eartag}</strong>
						{#if r.correction_state === 'corrected'}<Badge tone="info">Dikoreksi</Badge>{/if}
						{#if r.correction_state === 'superseded'}<Badge>Sudah dikoreksi</Badge>{/if}
						{#if r.is_unusual}<Badge tone="warning">Tidak wajar</Badge>{/if}
					{:else if col.key === 'pen'}{r.livestock.location?.pen_name ?? '—'}
					{:else if col.key === 'block'}{r.livestock.location?.block_code ?? '—'}
					{:else if col.key === 'prev'}{r.previous_weight_g === null ? '—' : weight(r.previous_weight_g)}
					{:else if col.key === 'w'}{weight(r.weight_g)}
					{:else if col.key === 'delta'}{signedWeight(r.delta_weight_g)}{#if r.delta_percent !== null}<span class="pct"> ({signedPercent(r.delta_percent)})</span>{/if}
					{:else if col.key === 'officer'}{r.officer.name}
					{:else if col.key === 'notes'}{r.notes ?? '—'}
					{:else if col.key === 'act'}
						<span class="row-actions">
							{#if r.allowed_actions.includes('correct')}<ActionLink icon="pencil" label="Koreksi Bobot" onclick={() => openCorrect(r)} />{/if}
						</span>
					{/if}
				{/snippet}
			</DataTable>
			<Pagination
				shown={data.rows.length}
				total={data.page.total}
				hasMore={data.page.has_more}
				nextHref={data.page.next_cursor ? nextHref(new URL(page.url.href), data.page.next_cursor) : undefined}
				firstHref={page.url.searchParams.has('cursor') ? firstHref(new URL(page.url.href)) : undefined}
			/>
		{/if}
		<p class="foot"><a href="/reports">Riwayat penimbangan semua tanggal</a></p>
	</Card>
</div>

{#if data.canManage}
<KesehatanDialog bind:open={createOpen} title="Input Timbang">
	<form
		method="POST"
		action="?/create"
		class="form"
		novalidate
		use:enhance={() => {
			createBusy = true;
			return async ({ update }) => {
				await update({ reset: false });
				createBusy = false;
				await invalidateAll();
			};
		}}
	>
		<!-- TODO(design): tab "Per kandang / blok" dan kolom Bobot Awal/Petugas belum dibuat (butuh lookup kandang/blok & pegawai) -->
		{#if createErr?.message}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{createErr.message}</span></p>
		{/if}
		<FormField label="Tanggal" error={cf.date} hint="Kosongkan untuk memakai hari ini.">
			{#snippet children(f)}
				<input class="kf-in" type="date" name="date" id={f.id} max={data.today} bind:value={cv.date} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby} />
			{/snippet}
		</FormField>
		<FormField label="Eartag" error={cf.eartag}>
			{#snippet children(f)}
				<input class="kf-in" type="text" name="eartag" id={f.id} autocomplete="off" bind:value={cv.eartag} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby} />
			{/snippet}
		</FormField>
		<FormField label="Bobot Timbang Sekarang (kg)" error={cf.weight_g}>
			{#snippet children(f)}
				<input class="kf-in" type="text" inputmode="decimal" name="weight_kg" id={f.id} autocomplete="off" bind:value={cv.weight_kg} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby} />
			{/snippet}
		</FormField>
		<FormField label="Catatan" error={cf.notes}>
			{#snippet children(f)}
				<textarea class="kf-in" name="notes" id={f.id} maxlength="255" bind:value={cv.notes} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby}></textarea>
			{/snippet}
		</FormField>
		<div class="btns">
			<Button type="submit" busy={createBusy}>Simpan</Button>
			<Button variant="secondary" onclick={() => (createOpen = false)}>Batal</Button>
		</div>
	</form>
</KesehatanDialog>

<KesehatanDialog bind:open={correctOpen} title="Koreksi Bobot">
	{#if target}
		<form
			method="POST"
			action="?/correct"
			class="form"
			novalidate
			use:enhance={() => {
				correctBusy = true;
				return async ({ update }) => {
					await update({ reset: false });
					correctBusy = false;
					await invalidateAll();
				};
			}}
		>
			<input type="hidden" name="id" value={target.id} />
			<input type="hidden" name="eartag" value={target.livestock.eartag} />
			<p class="ctx"><strong>{target.livestock.eartag}</strong> · {fmtDate(target.date)} · tercatat {weight(target.weight_g)} · {locationText(target.livestock.location)}</p>
			{#if correctErr?.message}
				<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{correctErr.message}</span></p>
			{/if}
			<FormField label="Bobot Baru (kg)" error={kf.new_weight_g}>
				{#snippet children(f)}
					<input class="kf-in" type="text" inputmode="decimal" name="new_weight_kg" id={f.id} autocomplete="off" bind:value={kv.new_weight_kg} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby} />
				{/snippet}
			</FormField>
			<FormField label="Alasan Koreksi" error={kf.reason} hint="Data lama tidak dihapus, hanya ditandai sudah dikoreksi.">
				{#snippet children(f)}
					<textarea class="kf-in" name="reason" id={f.id} maxlength="255" bind:value={kv.reason} aria-invalid={f.invalid || undefined} aria-describedby={f.describedby}></textarea>
				{/snippet}
			</FormField>
			<div class="btns">
				<Button type="submit" busy={correctBusy}>Simpan Koreksi</Button>
				<Button variant="secondary" onclick={() => (correctOpen = false)}>Batal</Button>
			</div>
		</form>
	{/if}
</KesehatanDialog>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.daterow {
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		gap: 12px;
		margin-bottom: 16px;
	}
	.daterow label {
		display: grid;
		gap: 4px;
		font: 500 13px/18px var(--font-sans);
	}
	.date {
		min-height: var(--size-control);
		padding: 0 10px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
	}
	.go,
	.retry {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		padding: 0 16px;
		border: 0;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
	}
	.today {
		display: inline-flex;
		align-items: center;
		min-height: var(--size-control);
		font: 600 14px/20px var(--font-sans);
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
	.two {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	.card-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 8px;
		padding: 16px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	h2 {
		margin: 0;
		font: 600 16px/24px var(--font-sans);
	}
	.cnt {
		margin-left: 6px;
		color: var(--color-text-secondary);
		font-weight: 500;
	}
	.filters {
		padding: 16px 16px 0;
	}
	.chk .chk-in {
		display: inline-flex;
		align-items: center;
		gap: 8px;
		min-height: var(--size-control);
	}
	.chk input[type='checkbox'] {
		min-height: auto;
		width: 18px;
		height: 18px;
		padding: 0;
	}
	.more,
	.foot {
		margin: 0;
		padding: 12px 16px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.foot {
		border-top: var(--border-width) solid var(--color-border);
	}
	.pct {
		color: var(--color-text-secondary);
	}
	.form {
		display: grid;
		gap: 16px;
	}
	.ctx {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.btns {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	@media (min-width: 900px) {
		.grid4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
		.two {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
</style>
