<script lang="ts">
	import { enhance } from '$app/forms';
	import { page } from '$app/state';
	import { dateTime, percent } from '#lib/format/index';
	import { kpiBasis, kpiLabel, monthLabel } from '#lib/tim/helpers';
	import TimBanner from '#lib/tim/TimBanner.svelte';
	import TimField from '#lib/tim/TimField.svelte';
	import TimLoadError from '#lib/tim/TimLoadError.svelte';
	import TimSampleBanner from '#lib/tim/TimSampleBanner.svelte';
	import TimScore from '#lib/tim/TimScore.svelte';
	import type { Kpi } from '#lib/tim/types';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();
	const d = $derived(data.detail);
	// Kunci idempotensi catatan: satu per percobaan; dibuat ulang saat isian berubah atau setelah sukses.
	let idem = $state(crypto.randomUUID());
	let busy = $state(false);
	const fv = (f: string) => (form && form.action === 'note' && !form.ok ? (form.values?.[f] ?? '') : '');
	const fe = (f: string) => (form && form.action === 'note' && !form.ok ? form.errors?.[f] : undefined);

	// TODO(design): kartu Aktivitas Sistem, Tugas pada Periode, dan Snapshot Tersimpan belum dibuat (tidak ada data di kontrak untuk aktivitas/snapshot).
	const columns: Column[] = [
		{ key: 'kpi', label: 'KPI' },
		{ key: 'weight', label: 'Bobot', align: 'right' },
		{ key: 'value', label: 'Nilai', align: 'right' },
		{ key: 'points', label: 'Kontribusi', align: 'right' },
		{ key: 'basis', label: 'Dasar' }
	];
</script>

{#if data.loadError || !d}
	<PageHeader title="Performa ABK" />
	<TimLoadError title="Performa tidak dapat dimuat" message={data.loadError ?? 'Data tidak ditemukan.'} href={page.url.pathname + page.url.search} />
{:else}
	<PageHeader title={d.employee_name} subtitle="Periode: {monthLabel(d.month)} · dihitung otomatis dari tugas dan aktivitas sistem.">
		{#snippet actions()}
			<Button variant="secondary" href="/employees/{d.employee_id}">Data ABK</Button>
			<Button variant="ghost" href="/performance?month={d.month}">Kembali ke dasbor</Button>
		{/snippet}
	</PageHeader>

	{#if data.sample}<TimSampleBanner what="Endpoint Performa ABK" />{/if}

	<div class="grid4">
		<div class="score">
			<span class="lbl">Skor</span>
			<TimScore score={d.score} tone={d.score_tone} />
		</div>
		<StatCard label="Tugas" value="{d.task_completed_count} / {d.task_total_count}" sub="selesai / total" />
		<StatCard label="Tepat Waktu" value={String(d.on_time_count)} />
		<StatCard label="Kehadiran Shift" value={d.attendance_percent === null ? '—' : percent(d.attendance_percent)} />
	</div>

	<div class="two">
		<Card pad={false}>
			<h2 class="ct">Komponen Skor</h2>
			{#if d.kpis.length === 0}
				<EmptyState icon="circle-alert" title="Rincian skor belum tersedia" description="Belum ada rincian komponen skor untuk periode ini." />
			{:else}
				<DataTable {columns} rows={d.kpis as Kpi[]} rowKey={(k) => k.key}>
					{#snippet cell(k, c)}
						{#if c.key === 'kpi'}{kpiLabel(k.key)}
						{:else if c.key === 'weight'}{k.weight}%
						{:else if c.key === 'value'}{k.value}
						{:else if c.key === 'points'}{k.points}
						{:else}{kpiBasis(k)}
						{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Card>

		{#if d.notes !== undefined}
			<Card>
				<h2 class="ct flat">Catatan Manager</h2>
				{#if data.canNote}
					<form
						class="noteform"
						method="POST"
						action="?/note"
						novalidate
						oninput={() => (idem = crypto.randomUUID())}
						use:enhance={() => {
							busy = true;
							return async ({ result, update }) => {
								await update({ reset: result.type === 'success' });
								busy = false;
								if (result.type === 'success') idem = crypto.randomUUID();
							};
						}}
					>
						<input type="hidden" name="idem" value={idem} />
						<input type="hidden" name="month" value={d.month} />
						<TimBanner result={form} action="note" />
						<TimField label="Catatan" optional error={fe('note')} hint="Maksimal 1000 karakter.">
							{#snippet children(a)}<textarea id={a.id} name="note" rows="3" maxlength="1000" aria-invalid={a.invalid} aria-describedby={a.describedby}>{fv('note')}</textarea>{/snippet}
						</TimField>
						<TimField label="Nilai tambahan" optional error={fe('bonus_score')} hint="Bilangan bulat 0–100; pengaruhnya pada skor ditentukan server.">
							{#snippet children(a)}<input id={a.id} name="bonus_score" type="text" inputmode="numeric" autocomplete="off" value={fv('bonus_score')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
						</TimField>
						<Button type="submit" {busy}>Simpan Catatan</Button>
					</form>
				{/if}
				{#if d.notes.length === 0}
					<p class="sub">Belum ada catatan untuk ABK ini.</p>
				{:else}
					<ul class="plain">
						{#each d.notes as n (n.id)}
							<li>
								{#if n.note}<p>{n.note}</p>{/if}
								{#if n.bonus_score !== null}<p class="sub">Nilai tambahan: {n.bonus_score}</p>{/if}
								<span class="sub">Oleh {n.author_name} · {dateTime(n.created_at)}</span>
							</li>
						{/each}
					</ul>
				{/if}
			</Card>
		{/if}
	</div>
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
	.two {
		display: grid;
		grid-template-columns: 2fr 1fr;
		gap: 16px;
		align-items: start;
	}
	.ct {
		margin: 0;
		padding: 16px 16px 8px;
		font: 600 16px/24px var(--font-sans);
	}
	.ct.flat {
		padding: 0 0 12px;
	}
	.noteform {
		display: grid;
		gap: 12px;
		justify-items: start;
		margin-bottom: 16px;
		padding-bottom: 16px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.noteform :global(.f) {
		width: 100%;
	}
	.plain {
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 12px;
	}
	.plain p {
		margin: 0 0 2px;
		font: 400 14px/20px var(--font-sans);
	}
	.sub {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	@media (max-width: 960px) {
		.two {
			grid-template-columns: 1fr;
		}
	}
	@media (max-width: 720px) {
		.grid4 {
			grid-template-columns: 1fr 1fr;
		}
	}
</style>
