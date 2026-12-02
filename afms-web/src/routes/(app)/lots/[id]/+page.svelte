<script lang="ts">
	import { date, dateTime, percent, rupiah, weight } from '#lib/format/index';
	import {
		daysToExpiryText,
		lbl,
		locationText,
		MOVEMENT_LABEL,
		signedGrams,
		signedQty,
		STOCK_STATUS_LABEL,
		stockNumber,
		stockStatusTone
	} from '#lib/gudang/labels';
	import SampleBanner from '#lib/gudang/SampleBanner.svelte';
	import type { ProductStockDetail } from '#lib/gudang/types';
	import '#lib/gudang/gudang.css';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable, { type Column } from '#lib/ui/DataTable.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import GField from '#lib/gudang/ui/GField.svelte';
	import GudangDialog from '#lib/gudang/ui/GudangDialog.svelte';
	import LabelDialog from '#lib/gudang/ui/LabelDialog.svelte';

	let { data, form } = $props();
	const s = $derived(data.stock);
	const dash = '—';
	const has = (a: string) => s.allowed_actions.includes(a);
	let moveDlg: GudangDialog | undefined = $state();
	let adjustDlg: GudangDialog | undefined = $state();
	const locationOpts = $derived([
		{ value: '', label: 'Pilih lokasi tujuan' },
		...data.locations.map((l: { id: string; label: string; sublabel?: string | null }) => ({ value: l.id, label: l.sublabel ? `${l.sublabel} · ${l.label}` : l.label }))
	]);
	const qty = (v: string) => v.replace('.', ',');

	// 💰 hanya bila API mengirim field-nya (finance.view / inventory.manage). Tidak ada "Rp 0" pengganti.
	const hasValue = $derived(s.stock_value_amount !== undefined);
	const hppEmpty = $derived(s.cost_per_kg_price === null);

	type Move = ProductStockDetail['recent_movements'][number];
	type Source = ProductStockDetail['source_carcasses'][number];
	type Ship = ProductStockDetail['shipments'][number];

	const moveCols: Column[] = [
		{ key: 'at', label: 'Waktu', min: '140px' },
		{ key: 'type', label: 'Jenis' },
		{ key: 'delta', label: 'Perubahan', align: 'right' },
		{ key: 'loc', label: 'Lokasi' },
		{ key: 'bal', label: 'Saldo', align: 'right' },
		{ key: 'by', label: 'Oleh' }
	];
	const srcCols: Column[] = [
		{ key: 'num', label: 'Karkas' },
		{ key: 'ear', label: 'Eartag' },
		{ key: 'date', label: 'Tanggal Potong' },
		{ key: 'sup', label: 'Supplier' },
		{ key: 'w', label: 'Bobot Karkas', align: 'right' }
	];
	const shipCols: Column[] = [
		{ key: 'num', label: 'No. Pengiriman' },
		{ key: 'date', label: 'Tanggal Kirim' },
		{ key: 'w', label: 'Berat', align: 'right' }
	];

	function moveLoc(m: Move): string {
		if (m.from_location && m.to_location) return `${locationText(m.from_location)} → ${locationText(m.to_location)}`;
		if (m.to_location) return `Ke ${locationText(m.to_location)}`;
		if (m.from_location) return `Dari ${locationText(m.from_location)}`;
		return dash;
	}
</script>

<svelte:head><title>{stockNumber(s.number)} · Produk Daging Potong · AFMS</title></svelte:head>

<a class="g-back" href="/lots">← Kembali</a>
<PageHeader title="{stockNumber(s.number)} · {s.product_type.name}" subtitle="{s.product_type.code} · {s.product_type.category_name}">
	{#snippet actions()}
		<div class="g-actions">
			<Badge tone={stockStatusTone(s.status)}>{lbl(STOCK_STATUS_LABEL, s.status)}</Badge>
			{#if data.canLabel}<LabelDialog name="label" kind="product_lot" ids={[s.id]} triggerLabel="Label QR" title="Cetak Label QR" />{/if}
			{#if has('move')}<Button variant="secondary" onclick={() => moveDlg?.open()}>Pindah Lokasi</Button>{/if}
			{#if has('place')}<Button variant="secondary" onclick={() => moveDlg?.open()}>Tempatkan</Button>{/if}
			{#if has('process')}<Button href="/lots/{s.id}/process">Proses</Button>{/if}
			{#if has('adjust')}<Button variant="ghost" onclick={() => adjustDlg?.open()}>Penyesuaian Stok</Button>{/if}
		</div>
	{/snippet}
</PageHeader>
<!-- TODO(design): TRACE ditunda (modul lain). -->

{#if data.flash === 'processed'}
	<!-- TODO(design): teks sukses proses produk belum ada di spesifikasi -->
	<p class="banner ok" role="status">Proses selesai: {weight(Number(data.proc.input) || 0)} bahan menjadi {weight(Number(data.proc.output) || 0)} hasil (rendemen {percent(Number(data.proc.yield) || 0)}).</p>
{/if}
{#if data.flash === 'received'}
	<!-- TODO(design): teks sukses penerimaan manual belum ada di spesifikasi -->
	<p class="banner ok" role="status">Stok {stockNumber(s.number)} berhasil diterima.</p>
{/if}
{#if form?.flash}<p class="banner ok" role="status">{form.flash}</p>{/if}
{#each [data.warn, ...(form?.warnings ?? [])].filter(Boolean) as w (w)}
	<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span>{w}</span></p>
{/each}

{#if data.sample}<SampleBanner what="produk daging potong" />{/if}

<div class="g-page">
	<div class="g-stats g-4">
		<StatCard label="Stok Berat" value={weight(s.weight_g)} sub="stok awal {weight(s.initial_weight_g)}" />
		<StatCard
			label="Kedaluwarsa"
			value={date(s.expires_on)}
			sub={s.weight_g > 0 ? daysToExpiryText(s.days_to_expiry) : undefined}
			tone={s.weight_g > 0 && s.days_to_expiry < 0 ? 'danger' : s.weight_g > 0 && s.days_to_expiry <= 7 ? 'warning' : 'neutral'}
		/>
		<StatCard label="Umur Stok" value="{s.age_days} hari" />
		{#if hasValue}
			<StatCard label="Nilai Stok" value={hppEmpty ? 'HPP belum diisi' : rupiah(s.stock_value_amount ?? 0)} />
		{/if}
	</div>

	<div class="g-split">
		<div class="g-page">
			<Card>
				<h2 class="g-card-title">Detail LOT</h2>
				<dl class="g-dl">
					<div><dt>No. LOT</dt><dd>{stockNumber(s.number)}</dd></div>
					<div><dt>Produk</dt><dd>{s.product_type.name}</dd></div>
					<div><dt>Jumlah</dt><dd>{qty(s.qty)} {s.unit}</dd></div>
					<div><dt>Lokasi Rak</dt><dd>{locationText(s.location)}</dd></div>
					<div><dt>Tanggal Produksi</dt><dd>{s.production_date ? date(s.production_date) : dash}</dd></div>
					<div><dt>Tanggal Terima</dt><dd>{date(s.received_on)}</dd></div>
					{#if s.fefo_rank !== null}<div><dt>Urutan FEFO</dt><dd>ke-{s.fefo_rank}</dd></div>{/if}
					{#if s.slaughter_batch}
						<div>
							<dt>Batch Potong</dt>
							<dd>{#if data.links.slaughter}<a href="/slaughter/{s.slaughter_batch.id}">{s.slaughter_batch.number}</a>{:else}{s.slaughter_batch.number}{/if}</dd>
						</div>
					{/if}
					{#if hasValue}<div><dt>HPP per kg</dt><dd>{s.cost_per_kg_price === null || s.cost_per_kg_price === undefined ? 'HPP belum diisi' : rupiah(s.cost_per_kg_price)}</dd></div>{/if}
					<div><dt>Catatan</dt><dd>{s.note ?? dash}</dd></div>
				</dl>
			</Card>
		</div>

		<div class="g-page">
			<Card pad={false}>
				<div class="g-card-head"><h2 class="g-card-title">Sumber: Karkas/Ternak</h2></div>
				{#if s.source_carcasses.length === 0}
					<p class="g-note">Stok ini tidak terkait karkas (penerimaan manual).</p>
				{:else}
					<DataTable columns={srcCols} rows={s.source_carcasses} rowKey={(r: Source) => r.id}>
						{#snippet cell(r: Source, c: Column)}
							{#if c.key === 'num'}{#if data.links.carcass}<a href="/carcasses/{r.id}">{r.number}</a>{:else}{r.number}{/if}
							{:else if c.key === 'ear'}{r.eartag}
							{:else if c.key === 'date'}{date(r.slaughter_date)}
							{:else if c.key === 'sup'}{r.supplier_name ?? dash}
							{:else}{weight(r.carcass_weight_g)}{/if}
						{/snippet}
					</DataTable>
				{/if}
			</Card>

			<Card pad={false}>
				<div class="g-card-head"><h2 class="g-card-title">Kartu Stok</h2><p class="g-muted">5 mutasi terbaru.</p></div>
				<!-- TODO(design): mutasi lengkap dengan paging lewat /v1/product-stocks/{id}/movements belum dipakai. -->
				{#if s.recent_movements.length === 0}
					<p class="g-note">Belum ada mutasi tercatat.</p>
				{:else}
					<DataTable columns={moveCols} rows={s.recent_movements} rowKey={(r: Move) => r.id}>
						{#snippet cell(r: Move, c: Column)}
							{#if c.key === 'at'}{dateTime(r.occurred_at)}
							{:else if c.key === 'type'}{lbl(MOVEMENT_LABEL, r.type)}{#if r.note}<span class="g-muted"> · {r.note}</span>{/if}
							{:else if c.key === 'delta'}{signedQty(r.qty_delta)} · {signedGrams(r.weight_delta_g, weight)}
							{:else if c.key === 'loc'}{moveLoc(r)}
							{:else if c.key === 'bal'}{weight(r.balance_weight_g)}
							{:else}{r.actor_name}{/if}
						{/snippet}
					</DataTable>
				{/if}
			</Card>

			<Card pad={false}>
				<div class="g-card-head"><h2 class="g-card-title">Pengiriman</h2></div>
				{#if s.shipments.length === 0}
					<p class="g-note">Belum ada pengiriman dari stok ini.</p>
				{:else}
					<DataTable columns={shipCols} rows={s.shipments} rowKey={(r: Ship) => r.id}>
						{#snippet cell(r: Ship, c: Column)}
							{#if c.key === 'num'}{r.number}
							{:else if c.key === 'date'}{date(r.shipped_on)}
							{:else}{weight(r.weight_g)}{/if}
						{/snippet}
					</DataTable>
				{/if}
			</Card>
		</div>
	</div>
</div>

{#if has('move') || has('place')}
<GudangDialog
	bind:this={moveDlg}
	name="move"
	title={has('place') ? 'Tempatkan Stok' : 'Pindah Lokasi'}
	description={has('place') ? 'Seluruh stok akan ditempatkan di lokasi tujuan.' : 'Seluruh stok berpindah ke lokasi tujuan.'}
	action="?/move"
	confirmLabel={has('place') ? 'Tempatkan' : 'Pindahkan'}
>
	{#snippet children({ errors })}
		<GField name="to_location_id" type="select" label="Lokasi Tujuan" options={locationOpts} error={errors.to_location_id} />
		<GField name="note" type="textarea" label="Catatan" optional error={errors.note} />
	{/snippet}
</GudangDialog>
{/if}

{#if has('adjust')}
<GudangDialog bind:this={adjustDlg} name="adjust" title="Penyesuaian Stok" description="Penyesuaian dicatat di kartu stok dan audit trail." action="?/adjust" confirmLabel="Simpan">
	{#snippet children({ errors })}
		<GField
			name="direction"
			type="select"
			label="Arah Penyesuaian"
			value="decrease"
			options={[
				{ value: 'decrease', label: 'Kurangi stok (−)' },
				{ value: 'increase', label: 'Tambah stok (+)' }
			]}
			error={errors.direction}
		/>
		<GField name="qty_delta" label="Selisih Jumlah" optional inputmode="decimal" suffix={s.unit} error={errors.qty_delta} />
		<GField name="weight_kg" label="Selisih Berat" optional inputmode="decimal" suffix="kg" error={errors.weight_delta_g} />
		<GField name="date" type="date" label="Tanggal" value={data.today} max={data.today} error={errors.date} />
		<GField name="reason" type="textarea" label="Catatan / Alasan" error={errors.reason} />
	{/snippet}
</GudangDialog>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
</style>
