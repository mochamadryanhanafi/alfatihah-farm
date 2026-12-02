<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, rupiah } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { nf, periodLabel, qty, signedQty } from '#lib/kandang/helpers';
	import { ITEM_STATUS_LABEL, label, MOVEMENT_TYPE_LABEL, STOCK_STATUS_LABEL, stockTone, TIME_SLOT_LABEL } from '#lib/kandang/labels';
	import PeriodTabs from '#lib/kandang/PeriodTabs.svelte';
	import type { StockMovement } from '#lib/kandang/types';
	import Field from '#lib/kandang/ui/Field.svelte';
	import FormDialog from '#lib/kandang/ui/FormDialog.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data, form } = $props();

	// Aksi tulis: tombol hanya bila `allowed_actions` dari server memuatnya (izin + status). Hasil action dipilah per dialog.
	const canAdjust = $derived(Boolean(data.item.allowed_actions?.includes('adjust')));
	const canUsage = $derived(Boolean(data.item.allowed_actions?.includes('record_usage')));
	let adjustOpen = $state(false);
	let usageOpen = $state(false);
	let deleteOpen = $state(false);
	let delTarget = $state<StockMovement | null>(null);
	const res = (name: string) => (form && form.action === name ? form : null);
	const v = (name: string, key: string, dflt = '') => (res(name)?.values?.[key] ?? dflt);
	const e = (name: string, key: string) => res(name)?.errors?.[key];

	// Buka ulang dialog bila server menolak (galat per field / banner).
	$effect(() => {
		if (form?.banner || (form?.errors && Object.keys(form.errors).length)) {
			if (form.action === 'adjust') adjustOpen = true;
			else if (form.action === 'usage') usageOpen = true;
			else if (form.action === 'deleteMovement') deleteOpen = true;
		}
	});

	const loading = $derived(Boolean(navigating.to));
	const it = $derived(data.item);
	const ds = $derived(data.daily.summary);
	const pLabel = $derived(periodLabel(data.period.key));
	const money = $derived(data.movements.rows.some((m) => m.value_amount !== undefined));

	const dailyCols = [
		{ key: 'date', label: 'Tanggal' },
		{ key: 'open', label: 'Stok Awal', align: 'right' as const },
		{ key: 'in', label: 'Masuk', align: 'right' as const },
		{ key: 'out', label: 'Terpakai', align: 'right' as const },
		{ key: 'close', label: 'Stok Akhir', align: 'right' as const }
	];
	const moveCols = $derived([
		{ key: 'date', label: 'Tanggal' },
		{ key: 'type', label: 'Jenis' },
		{ key: 'qty', label: 'Jumlah', align: 'right' as const },
		{ key: 'desc', label: 'Keterangan' },
		{ key: 'actor', label: 'Petugas' },
		...(money ? [{ key: 'value', label: 'Nilai', align: 'right' as const }] : []),
		...(data.movements.rows.some((m) => m.allowed_actions?.includes('delete')) ? [{ key: 'act', label: 'Aksi' }] : [])
	]);

	function withParam(name: string, value: string | null) {
		const u = new URLSearchParams(page.url.searchParams.toString());
		if (value) u.set(name, value);
		else u.delete(name);
		return `${page.url.pathname}?${u}`;
	}

	/** Keterangan baris transaksi dari field yang ada (tidak mengarang teks). */
	function describe(m: StockMovement): string {
		const parts: string[] = [];
		if (m.source_number) parts.push(m.source_number);
		if (m.pen) parts.push(m.pen.name);
		if (m.time_slot) parts.push(label(TIME_SLOT_LABEL, m.time_slot));
		if (m.package_qty && m.package_unit) parts.push(`${qty(m.package_qty)} ${m.package_unit}`);
		if (m.supplier_name) parts.push(m.supplier_name);
		if (m.invoice_no) parts.push(`Nota ${m.invoice_no}`);
		if (m.before_qty !== null && m.before_qty !== undefined && m.after_qty !== null && m.after_qty !== undefined) parts.push(`Stok ${qty(m.before_qty)} → ${qty(m.after_qty)}`);
		if (m.note) parts.push(m.note);
		return parts.join(' · ') || '—';
	}
</script>

<a class="k-back" href="/feed">← Kembali</a>
<PageHeader title={it.name} subtitle="{it.code} · {it.category.name}">
	{#snippet actions()}
		<Badge tone={stockTone(it.stock_status)}>{label(STOCK_STATUS_LABEL, it.stock_status)}</Badge>
		{#if it.status !== 'active'}<Badge>{label(ITEM_STATUS_LABEL, it.status)}</Badge>{/if}
		{#if canUsage}<Button onclick={() => (usageOpen = true)}>Catat Pemakaian</Button>{/if}
		{#if canAdjust}<Button variant="secondary" onclick={() => (adjustOpen = true)}>Penyesuaian Stok</Button>{/if}
		{#if it.allowed_actions?.includes('edit')}<Button variant="secondary" href="/feed/{it.id}/edit">Ubah Item</Button>{/if}
	{/snippet}
</PageHeader>

{#if data.saved}
	<!-- TODO(design): teks sukses Item Baru / Ubah Item belum ada di DESIGN.md/kontrak -->
	<p class="banner ok k-banner" role="status"><Icon name="circle-alert" size={20} /><span>Item {it.name} {data.saved === 'created' ? 'ditambahkan' : 'diperbarui'}.</span></p>
{/if}
{#if form?.ok}
	<p class="banner ok k-banner" role="status"><Icon name="circle-alert" size={20} /><span>{form.ok}</span></p>
{/if}

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint stok belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}
{#if data.period.invalid}
	<p class="banner danger k-banner" role="alert">
		<Icon name="circle-alert" size={20} />
		<span>Rentang tanggal tidak valid: tanggal mulai tidak boleh setelah tanggal akhir. Menampilkan periode bawaan.</span>
	</p>
{/if}

<PeriodTabs active={data.period.key} from={data.period.from} to={data.period.to} cursorParams={['dcursor', 'mcursor']} />

<div class="k-page" class:loading aria-busy={loading}>
	<div class="k-grid4">
		<StatCard label="Sisa Stok" value="{qty(it.on_hand_qty)} {it.unit}" tone={it.stock_status === 'out' ? 'danger' : it.stock_status === 'low' ? 'warning' : 'neutral'} sub="Minimum {qty(it.min_qty)} {it.unit}" />
		<StatCard label="Masuk {pLabel}" value={ds ? `${qty(ds.in_qty)} ${ds.unit}` : '—'} />
		<StatCard label="Terpakai {pLabel}" value={ds ? `${qty(ds.out_qty)} ${ds.unit}` : '—'} />
		{#if it.stock_value_amount !== undefined}
			<StatCard label="Nilai Stok" value={rupiah(it.stock_value_amount)} sub={it.avg_price !== undefined ? `Rata-rata ${rupiah(it.avg_price)} / ${it.unit}` : undefined} />
		{:else}
			<StatCard label="Kemasan" value={it.package_unit ? `${it.package_unit}` : '—'} sub={it.package_unit && it.package_size_qty ? `isi ${qty(it.package_size_qty)} ${it.unit}` : undefined} />
		{/if}
	</div>

	<Card pad={false}>
		<div class="k-pad k-card-head"><h2>Kartu Stok per Hari</h2></div>
		{#if data.daily.error}
			<EmptyState icon="circle-alert" title="Kartu stok tidak dapat dimuat" description={data.daily.error}>
				<a class="k-retry" href={page.url.pathname + page.url.search}>Coba lagi</a>
			</EmptyState>
		{:else if data.daily.rows.length === 0}
			<!-- TODO(design): teks kosong Kartu Stok belum ada di DESIGN.md -->
			<EmptyState icon="warehouse" title="Belum ada data stok" description="Tidak ada data stok pada periode ini." />
		{:else}
			<DataTable columns={dailyCols} rows={data.daily.rows} rowKey={(r) => r.date}>
				{#snippet cell(r, c)}
					{#if c.key === 'date'}{date(r.date)}
					{:else if c.key === 'open'}{qty(r.opening_qty)}
					{:else if c.key === 'in'}{qty(r.in_qty)}
					{:else if c.key === 'out'}{qty(r.out_qty)}
					{:else}<strong>{qty(r.closing_qty)}</strong>{/if}
				{/snippet}
			</DataTable>
			<nav class="pg" aria-label="Halaman kartu stok">
				<span>Menampilkan {nf(data.daily.rows.length)}{data.daily.page.total !== undefined ? ` dari ${nf(data.daily.page.total)}` : ''} hari · satuan {it.unit}</span>
				<span class="links">
					{#if page.url.searchParams.has('dcursor')}<a href={withParam('dcursor', null)}>Halaman pertama</a>{/if}
					{#if data.daily.page.has_more && data.daily.page.next_cursor}<a href={withParam('dcursor', data.daily.page.next_cursor)} rel="next">Berikutnya</a>{/if}
				</span>
			</nav>
		{/if}
	</Card>

	<Card pad={false}>
		<div class="k-pad k-card-head"><h2>Transaksi</h2></div>
		{#if data.movements.error}
			<EmptyState icon="circle-alert" title="Transaksi tidak dapat dimuat" description={data.movements.error}>
				<a class="k-retry" href={page.url.pathname + page.url.search}>Coba lagi</a>
			</EmptyState>
		{:else if data.movements.rows.length === 0}
			<EmptyState icon="warehouse" title="Belum ada transaksi" description="Tidak ada transaksi stok pada periode ini." />
		{:else}
			<DataTable columns={moveCols} rows={data.movements.rows} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'date'}{date(r.date)}
					{:else if c.key === 'type'}<Badge tone={r.type === 'purchase' ? 'success' : r.type === 'adjustment' ? 'info' : 'neutral'}>{label(MOVEMENT_TYPE_LABEL, r.type)}</Badge>
					{:else if c.key === 'qty'}<strong>{signedQty(r.qty)}</strong> {r.unit}
					{:else if c.key === 'desc'}{describe(r)}
					{:else if c.key === 'actor'}{r.actor_name}
					{:else if c.key === 'act'}
						{#if r.allowed_actions?.includes('delete')}
							<button type="button" class="link-btn" onclick={() => { delTarget = r; deleteOpen = true; }}>Hapus transaksi</button>
						{/if}
					{:else}{r.value_amount === undefined ? '' : rupiah(r.value_amount)}{/if}
				{/snippet}
			</DataTable>
			<nav class="pg" aria-label="Halaman transaksi">
				<span>Menampilkan {nf(data.movements.rows.length)}{data.movements.page.total !== undefined ? ` dari ${nf(data.movements.page.total)}` : ''} transaksi</span>
				<span class="links">
					{#if page.url.searchParams.has('mcursor')}<a href={withParam('mcursor', null)}>Halaman pertama</a>{/if}
					{#if data.movements.page.has_more && data.movements.page.next_cursor}<a href={withParam('mcursor', data.movements.page.next_cursor)} rel="next">Berikutnya</a>{/if}
				</span>
			</nav>
		{/if}
	</Card>
</div>

{#if canAdjust}
	<FormDialog bind:open={adjustOpen} title="Penyesuaian Stok" description="Bandingkan stok sistem dengan hasil hitung fisik." action="?/adjust" submitLabel="Simpan Penyesuaian" result={res('adjust')} hidden={{ system_qty: it.on_hand_qty }}>
		<Field label="Tanggal" error={e('adjust', 'date')}>
			{#snippet children(a)}<input id={a.id} name="date" type="date" value={v('adjust', 'date', data.today)} max={data.today} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
		</Field>
		<Field label="Stok Sistem ({it.unit})">
			{#snippet children(a)}<input id={a.id} type="text" value={qty(it.on_hand_qty)} readonly />{/snippet}
		</Field>
		<Field label="Stok Fisik ({it.unit})" error={e('adjust', 'physical_qty')}>
			{#snippet children(a)}<input id={a.id} name="physical_qty" type="text" inputmode="decimal" autocomplete="off" value={v('adjust', 'physical_qty')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
		</Field>
		<Field label="Alasan Penyesuaian" error={e('adjust', 'reason')}>
			{#snippet children(a)}<textarea id={a.id} name="reason" rows="2" maxlength="200" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v('adjust', 'reason')}</textarea>{/snippet}
		</Field>
	</FormDialog>
{/if}

{#if canUsage}
	<FormDialog bind:open={usageOpen} title="Catat Pemakaian" description="Pemakaian {it.name}. Pemakaian pakan dicatat lewat Pemberian Pakan." action="?/usage" submitLabel="Simpan Pemakaian" result={res('usage')}>
		<Field label="Jumlah dipakai ({it.unit})" error={e('usage', 'qty')}>
			{#snippet children(a)}<input id={a.id} name="qty" type="text" inputmode="decimal" autocomplete="off" value={v('usage', 'qty')} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
		</Field>
		<Field label="Tanggal" error={e('usage', 'date')}>
			{#snippet children(a)}<input id={a.id} name="date" type="date" value={v('usage', 'date', data.today)} max={data.today} aria-invalid={a.invalid} aria-describedby={a.describedby} />{/snippet}
		</Field>
		<Field label="Kandang" error={e('usage', 'pen_id')}>
			{#snippet children(a)}
				<select id={a.id} name="pen_id" aria-invalid={a.invalid} aria-describedby={a.describedby}>
					<option value="">Pilih kandang</option>
					{#each data.pens as p (p.id)}<option value={p.id} selected={p.id === v('usage', 'pen_id')}>{p.label}</option>{/each}
				</select>
			{/snippet}
		</Field>
		<Field label="Catatan (opsional)" error={e('usage', 'notes')}>
			{#snippet children(a)}<textarea id={a.id} name="notes" rows="2" maxlength="200" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v('usage', 'notes')}</textarea>{/snippet}
		</Field>
	</FormDialog>
{/if}

<FormDialog bind:open={deleteOpen} title="Hapus transaksi?" description={delTarget ? `${date(delTarget.date)} · ${label(MOVEMENT_TYPE_LABEL, delTarget.type)} · ${signedQty(delTarget.qty)} ${delTarget.unit}. Stok dikembalikan sesuai jenis transaksi.` : undefined} action="?/deleteMovement" submitLabel="Hapus" variant="danger" result={res('deleteMovement')} hidden={{ movement_id: delTarget?.id ?? v('deleteMovement', 'movement_id') }}>
	<Field label="Alasan" error={e('deleteMovement', 'reason') ?? e('deleteMovement', 'movement_id')}>
		{#snippet children(a)}<textarea id={a.id} name="reason" rows="2" maxlength="200" aria-invalid={a.invalid} aria-describedby={a.describedby}>{v('deleteMovement', 'reason')}</textarea>{/snippet}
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
	.pg {
		display: flex;
		align-items: center;
		justify-content: space-between;
		flex-wrap: wrap;
		gap: 8px;
		padding: 12px 16px;
		border-top: var(--border-width) solid var(--color-border);
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.links {
		display: flex;
		gap: 16px;
	}
	.links a {
		display: inline-flex;
		align-items: center;
		min-height: 36px;
		font: 600 14px/20px var(--font-sans);
	}
</style>
