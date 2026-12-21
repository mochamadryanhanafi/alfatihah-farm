<script lang="ts">
	import { date, dateTime, percent, rupiah, weight } from '#lib/format/index';
	import { BATCH_STATUS_LABEL, batchStage, batchStatusTone, ITEM_STATUS_LABEL, lbl, REASON_LABEL } from '#lib/gudang/labels';
	import BatchStepper from '#lib/gudang/BatchStepper.svelte';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import type { SlaughterItem } from '#lib/gudang/types';
	import '#lib/gudang/gudang.css';
	import ActionLink from '#lib/ui/ActionLink.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import GField from '#lib/gudang/ui/GField.svelte';
	import GudangDialog from '#lib/gudang/ui/GudangDialog.svelte';
	import { gramsToKgInput } from '#lib/gudang/forms';

	let { data, form } = $props();
	const b = $derived(data.batch);
	const stage = $derived(batchStage(b.status));
	const dash = '—';
	const wOrDash = (g: number | null | undefined) => (g === null || g === undefined ? dash : weight(g));

	const has = (a: string) => b.allowed_actions.includes(a);
	// Kolom Aksi hanya bila ada butir yang boleh diisi/diubah (allowed_actions dari server).
	const canWeigh = $derived(b.items.some((i: SlaughterItem) => i.allowed_actions.includes('record_weight') || i.allowed_actions.includes('edit_weight')));
	let weightDlg: GudangDialog | undefined = $state();
	let completeDlg: GudangDialog | undefined = $state();
	let cancelDlg: GudangDialog | undefined = $state();

	function openWeight(i: SlaughterItem) {
		const edit = i.allowed_actions.includes('edit_weight');
		weightDlg?.open({
			item_id: i.id,
			eartag: i.eartag,
			item_version: edit ? String(i.version) : '',
			live_kg: gramsToKgInput(edit ? i.live_weight_g : i.last_weight_g),
			carcass_kg: edit ? gramsToKgInput(i.carcass_weight_g) : '',
			mode: edit ? 'edit' : 'isi'
		});
	}
	/** Simpan & Berikutnya: buka butir scheduled berikutnya setelah sukses. */
	function onWeightSaved(d: Record<string, unknown>) {
		const nextId = d.nextItemId as string | null | undefined;
		if (!nextId) return;
		const nx = b.items.find((i: SlaughterItem) => i.id === nextId);
		if (nx && d.wantNext) setTimeout(() => openWeight(nx), 50);
	}

	const columns: Column[] = $derived([
		{ key: 'eartag', label: 'Eartag', min: '110px' },
		{ key: 'pen', label: 'Kandang · Blok' },
		{ key: 'status', label: 'Status' },
		{ key: 'live', label: 'Bobot Hidup', align: 'right' },
		{ key: 'carcass', label: 'Bobot Karkas', align: 'right' },
		{ key: 'yield', label: 'Rendemen', align: 'right' },
		{ key: 'num', label: 'Karkas' },
		...(canWeigh ? [{ key: 'act', label: 'Aksi' } as Column] : [])
	]);
	// Dahulukan butir yang belum diisi mengikuti urutan API (scheduled dulu, lalu slaughtered).
</script>

<svelte:head><title>{b.number} · Pemotongan · AFMS</title></svelte:head>

<a class="g-back" href="/slaughter">← Kembali</a>
<PageHeader title={b.number} subtitle="Tanggal potong {date(b.slaughter_date)} · {lbl(REASON_LABEL, b.reason)}">
	{#snippet actions()}
		<div class="g-actions">
			<Badge tone={batchStatusTone(b.status)}>{lbl(BATCH_STATUS_LABEL, b.status)}</Badge>
			{#if has('receive_to_cold_storage')}
				<Button href="/storages/receive/{b.id}">Terima ke Cold Storage ({b.receivable_carcass_count})</Button>
			{/if}
			{#if has('complete')}<Button onclick={() => completeDlg?.open()}>Selesaikan Batch</Button>{/if}
			{#if has('cancel')}<Button variant="secondary" onclick={() => cancelDlg?.open()}>Batalkan Batch</Button>{/if}
		</div>
	{/snippet}
</PageHeader>

{#if form?.flash}
	<p class="banner ok" role="status">{form.flash}</p>
	{#each form.warnings ?? [] as w (w)}<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{w}</span></p>{/each}
{/if}
{#if data.scheduled}
	<p class="banner ok" role="status">Batch potong {b.number} dijadwalkan untuk {data.scheduled} ekor.</p>
{/if}
{#if data.received.count}
	<p class="banner ok" role="status">
		{data.received.count} karkas ({weight(Number(data.received.weightG) || 0)}) diterima ke {data.received.loc || 'cold storage (belum ditempatkan)'}.
	</p>
	{#if data.received.warn}<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{data.received.warn}</span></p>{/if}
{/if}

{#if data.sample}<SampleBanner what="pemotongan" />{/if}

<div class="g-page">
	<Card><BatchStepper {stage} cancelled={b.status === 'cancelled'} /></Card>

	<div class="g-stats g-4">
		<StatCard label="Jumlah" value="{b.head_count} ekor" />
		<StatCard label="Dipotong" value="{b.slaughtered_count} ekor" sub={b.pending_count > 0 ? `${b.pending_count} ekor belum diisi` : undefined} tone={b.pending_count > 0 ? 'warning' : 'neutral'} />
		<StatCard label="Karkas Tercatat" value="{b.slaughtered_count} karkas" sub="Fresh belum diterima: {b.receivable_carcass_count}" />
		<StatCard label="Total Bobot Karkas" value={weight(b.total_carcass_weight_g)} />
	</div>

	<div class="g-split">
		<div class="g-page">
			<Card>
				<h2 class="g-card-title">Informasi Batch</h2>
				<dl class="g-dl">
					<div><dt>No. Batch</dt><dd>{b.number}</dd></div>
					<div><dt>Tanggal Potong</dt><dd>{date(b.slaughter_date)}</dd></div>
					<div><dt>Alasan Potong</dt><dd>{lbl(REASON_LABEL, b.reason)}</dd></div>
					<div><dt>Catatan</dt><dd>{b.note ?? dash}</dd></div>
					<div><dt>Dibuat oleh</dt><dd>{b.created_by?.name ?? '—'}</dd></div>
					<div><dt>Dibuat</dt><dd>{dateTime(b.created_at)}</dd></div>
					{#if b.completed_at}<div><dt>Selesai</dt><dd>{dateTime(b.completed_at)}</dd></div>{/if}
					{#if b.completion_note}<div><dt>Catatan Penyelesaian</dt><dd>{b.completion_note}</dd></div>{/if}
					<!-- 💰 hanya bila dikirim API (finance.view); tidak pernah "Rp 0" pengganti -->
					{#if b.service_fee_per_head_amount !== undefined && b.service_fee_per_head_amount !== null}
						<div><dt>Jasa Potong per Ekor</dt><dd>{rupiah(b.service_fee_per_head_amount)}</dd></div>
					{/if}
					{#if b.service_fee_total_amount !== undefined && b.service_fee_total_amount !== null}
						<div><dt>Total Jasa Potong</dt><dd>{rupiah(b.service_fee_total_amount)}</dd></div>
					{/if}
					{#if b.cost}<div><dt>Biaya Sistem</dt><dd>{b.cost.number}</dd></div>{/if}
				</dl>
			</Card>
			<Card>
				<h2 class="g-card-title">Ringkasan Hasil Potong</h2>
				<dl class="g-dl">
					<div><dt>Total Bobot Hidup</dt><dd>{weight(b.total_live_weight_g)}</dd></div>
					<div><dt>Total Bobot Karkas</dt><dd>{weight(b.total_carcass_weight_g)}</dd></div>
					<div><dt>Rata-rata Karkas</dt><dd>{wOrDash(b.avg_carcass_weight_g)}</dd></div>
					<div><dt>Susut</dt><dd>{wOrDash(b.shrinkage_weight_g)}</dd></div>
					<div><dt>Rendemen</dt><dd>{b.yield_percent === null ? dash : percent(b.yield_percent)}</dd></div>
				</dl>
			</Card>
		</div>

		<Card pad={false}>
			<div class="g-card-head"><h2 class="g-card-title">Daftar Ternak</h2></div>
			{#if b.items.length === 0}
				<EmptyState icon="circle-alert" title="Tidak ada ternak di batch ini" />
			{:else}
				<DataTable {columns} rows={b.items} rowKey={(r: SlaughterItem) => r.id}>
					{#snippet cell(r: SlaughterItem, c: Column)}
						{#if c.key === 'eartag'}<strong>{r.eartag}</strong>
						{:else if c.key === 'pen'}{r.pen_name} · {r.block_name}
						{:else if c.key === 'status'}<Badge tone={r.status === 'slaughtered' ? 'success' : 'info'}>{lbl(ITEM_STATUS_LABEL, r.status)}</Badge>
						{:else if c.key === 'live'}{wOrDash(r.live_weight_g)}
						{:else if c.key === 'carcass'}{wOrDash(r.carcass_weight_g)}
						{:else if c.key === 'yield'}{r.yield_percent === null ? dash : percent(r.yield_percent)}
						{:else if c.key === 'act'}
							<span class="row-actions">
								{#if r.allowed_actions.includes('record_weight')}<ActionLink icon="pencil" label="Isi" onclick={() => openWeight(r)} />
								{:else if r.allowed_actions.includes('edit_weight')}<ActionLink icon="pencil" label="Edit" onclick={() => openWeight(r)} />{/if}
							</span>
						{:else if r.carcass}
							{#if data.canCarcass}<a href="/carcasses/{r.carcass.id}">{r.carcass.number}</a>{:else}{r.carcass.number}{/if}
						{:else}{dash}{/if}
					{/snippet}
				</DataTable>
			{/if}
		</Card>
	</div>
</div>

<!-- Hasil Potong (AFMS-404): satu endpoint untuk Isi dan Edit; Simpan & Berikutnya membuka butir scheduled berikutnya. -->
{#if canWeigh}
<GudangDialog bind:this={weightDlg} name="weight" title="Hasil Potong" action="?/recordWeight" confirmLabel="Simpan" onsuccess={onWeightSaved}>
	{#snippet children({ errors, initial })}
		<input type="hidden" name="item_id" value={initial.item_id ?? ''} />
		<input type="hidden" name="item_version" value={initial.item_version ?? ''} />
		<p class="who"><strong>{initial.eartag}</strong> · {initial.mode === 'edit' ? 'Ubah bobot' : 'Isi bobot'}</p>
		<GField name="live_kg" label="Bobot Hidup" value={initial.live_kg ?? ''} inputmode="decimal" suffix="kg" error={errors.live_weight_g} />
		<GField name="carcass_kg" label="Bobot Karkas" value={initial.carcass_kg ?? ''} inputmode="decimal" suffix="kg" error={errors.carcass_weight_g} />
	{/snippet}
	{#snippet footExtra({ busy, submitWith })}
		<Button variant="secondary" {busy} onclick={() => submitWith({ next: '1' })}>Simpan &amp; Berikutnya</Button>
	{/snippet}
</GudangDialog>
{/if}

{#if has('complete')}
<GudangDialog
	bind:this={completeDlg}
	name="complete"
	title="Selesaikan Batch Potong"
	description={b.pending_count > 0 ? `${b.pending_count} ekor belum dipotong — dilepas dari batch dan tetap tersedia di kandang.` : undefined}
	action="?/complete"
	confirmLabel="Selesaikan Batch"
	hidden={{ version: String(b.version) }}
>
	{#snippet children({ errors })}
		{#if data.canFee}
			<GField name="service_fee" label="Jasa Potong per Ekor (Rp)" optional inputmode="numeric" error={errors.service_fee_per_head_amount} />
		{/if}
		<GField name="note" type="textarea" label="Catatan" optional error={errors.note} />
	{/snippet}
</GudangDialog>
{/if}

{#if has('cancel')}
<GudangDialog
	bind:this={cancelDlg}
	name="cancel"
	title="Batalkan Batch Potong"
	description="Semua ternak dilepas dan tetap aktif di kandang. Tidak ada karkas atau biaya yang terbentuk."
	action="?/cancel"
	confirmLabel="Batalkan Batch"
	variant="danger"
	hidden={{ version: String(b.version) }}
>
	{#snippet children({ errors })}
		<!-- TODO(design): isi dialog batalkan tidak digambar (kontrak 04 §5.6 ⚠); alasan opsional -->
		<GField name="reason" type="textarea" label="Alasan" optional error={errors.reason} />
	{/snippet}
</GudangDialog>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.who {
		margin: 0;
	}
</style>
