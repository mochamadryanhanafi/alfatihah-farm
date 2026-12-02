<script lang="ts">
	import { date, dateTime, rupiah } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { nf, qty } from '#lib/kandang/helpers';
	import { label, TIME_SLOT_LABEL } from '#lib/kandang/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import Field from '#lib/kandang/ui/Field.svelte';
	import FormDialog from '#lib/kandang/ui/FormDialog.svelte';

	let { data, form } = $props();

	// Hapus baris pakan: tombol hanya bila server mengizinkan (`remove_item` + `items[].allowed_actions` memuat `delete`).
	const canRemove = $derived(Boolean(data.feeding.allowed_actions?.includes('remove_item')));
	let removeOpen = $state(false);
	let target = $state<{ id: string; name: string; qty: string; unit: string } | null>(null);
	const res = $derived(form && form.action === 'removeItem' ? form : null);
	$effect(() => {
		if (form?.action === 'removeItem' && (form.banner || (form.errors && Object.keys(form.errors).length))) removeOpen = true;
	});
	const f = $derived(data.feeding);
	// 💰 hanya bila server mengirim fieldnya.
	const money = $derived(f.items.some((i) => i.avg_price !== undefined || i.value_amount !== undefined) || f.total_value_amount !== undefined);
	const columns = $derived([
		{ key: 'item', label: 'Jenis Pakan' },
		{ key: 'qty', label: 'Jumlah', align: 'right' as const },
		{ key: 'unit', label: 'Satuan' },
		...(money
			? [
					{ key: 'avg', label: 'Harga Rata-rata', align: 'right' as const },
					{ key: 'value', label: 'Nilai', align: 'right' as const }
				]
			: []),
		...(canRemove ? [{ key: 'act', label: 'Aksi' }] : [])
	]);
</script>

<a class="k-back" href="/feedings">← Kembali</a>
<PageHeader title={f.number} subtitle="{f.pen.name}{f.block ? ` / ${f.block.name}` : ''} · {date(f.date)} · {label(TIME_SLOT_LABEL, f.time_slot)}">
	{#snippet actions()}
		{#if f.allowed_actions?.includes('create_again')}<Button variant="secondary" href="/feedings/new?from={f.id}">Catat lagi</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.saved}
	<!-- Teks banner dari kontrak 03 §5.6.3, disusun dari data server (bukan dari URL). `, nilai …` hanya bila field uang dikirim. -->
	<p class="banner ok k-banner" role="status"><Icon name="circle-alert" size={20} /><span>Pemberian pakan {f.number} dicatat: {nf(f.item_count)} jenis pakan{f.total_value_amount !== undefined ? `, nilai ${rupiah(f.total_value_amount)}` : ''}.</span></p>
{/if}

{#if form?.ok}
	<p class="banner ok k-banner" role="status"><Icon name="circle-alert" size={20} /><span>{form.ok}</span></p>
{/if}

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint pemberian pakan belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if f.is_deleted}
	<!-- TODO(design): teks catatan terhapus belum ada di DESIGN.md -->
	<p class="banner danger k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span>Seluruh baris catatan ini sudah dihapus.</span>
	</p>
{/if}

<div class="k-page">
	<div class="k-grid3">
		<StatCard label="Total Pakan" value="{qty(f.total_qty)} {f.unit}" sub="{nf(f.item_count)} jenis pakan" />
		{#if f.total_value_amount !== undefined}<StatCard label="Nilai Pemakaian" value={rupiah(f.total_value_amount)} />{/if}
	</div>

	<div class="k-split third">
		<Card>
			<div class="k-card-head"><h2>Data Pemberian</h2></div>
			<dl class="k-dl">
				<div><dt>Nomor</dt><dd>{f.number}</dd></div>
				<div><dt>Tanggal</dt><dd>{date(f.date)}</dd></div>
				<div><dt>Waktu</dt><dd><Badge>{label(TIME_SLOT_LABEL, f.time_slot)}</Badge></dd></div>
				<div><dt>Kandang</dt><dd>{f.pen.name}</dd></div>
				<div><dt>Blok</dt><dd>{f.block ? `${f.block.name} (${f.block.code})` : 'Tanpa blok'}</dd></div>
				<div><dt>Petugas</dt><dd>{f.officer.name}</dd></div>
				<div><dt>Tujuan</dt><dd>{f.purpose}</dd></div>
				<div><dt>Keterangan</dt><dd>{f.notes ?? '-'}</dd></div>
				{#if f.created_at}<div><dt>Dicatat</dt><dd>{dateTime(f.created_at)}</dd></div>{/if}
			</dl>
		</Card>

		<Card pad={false}>
			<div class="k-pad k-card-head"><h2>Rincian Pakan</h2></div>
			{#if f.items.length === 0}
				<p class="k-table-note">Tidak ada rincian pakan.</p>
			{:else}
				<DataTable {columns} rows={f.items} rowKey={(r) => r.id}>
					{#snippet cell(r, c)}
						{#if c.key === 'item'}{r.item.name}
						{:else if c.key === 'qty'}{qty(r.qty)}
						{:else if c.key === 'unit'}{r.unit}
						{:else if c.key === 'act'}
							{#if r.allowed_actions?.includes('delete')}
								<button type="button" class="link-btn" onclick={() => { target = { id: r.id, name: r.item.name, qty: r.qty, unit: r.unit }; removeOpen = true; }}>Hapus catatan</button>
							{/if}
						{:else if c.key === 'avg'}{r.avg_price === undefined ? '' : rupiah(r.avg_price)}
						{:else}{r.value_amount === undefined ? '' : rupiah(r.value_amount)}{/if}
					{/snippet}
				</DataTable>
				<p class="k-table-note">
					<strong>Total: {qty(f.total_qty)} {f.unit}{f.total_value_amount !== undefined ? ` · ${rupiah(f.total_value_amount)}` : ''}</strong>
				</p>
			{/if}
		</Card>
	</div>
</div>

<FormDialog bind:open={removeOpen} title="Hapus catatan?" description={target ? `${target.name} ${qty(target.qty)} ${target.unit} dihapus dari catatan ini dan stoknya dikembalikan.` : undefined} action="?/removeItem" submitLabel="Hapus" variant="danger" result={res} hidden={{ feeding_item_id: target?.id ?? res?.values?.feeding_item_id ?? "" }}>
	<Field label="Alasan" error={res?.errors?.reason ?? res?.errors?.feeding_item_id}>
		{#snippet children(a)}<textarea id={a.id} name="reason" rows="2" maxlength="200" aria-invalid={a.invalid} aria-describedby={a.describedby}>{res?.values?.reason ?? ""}</textarea>{/snippet}
	</Field>
</FormDialog>

<style>
	.banner.ok {
		background: var(--color-success-bg);
		border-color: var(--color-success-border);
		color: var(--color-success);
	}
	.link-btn {
		min-height: 36px;
		padding: 0;
		border: 0;
		background: transparent;
		color: var(--color-danger);
		font: 600 14px/20px var(--font-sans);
		cursor: pointer;
	}
</style>
