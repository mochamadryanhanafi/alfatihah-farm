<script lang="ts">
	import { date, dateTime, weight } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import { nf } from '#lib/kandang/helpers';
	import { FILL_STATE_LABEL, fillTone, HEALTH_LABEL, label, SEX_LABEL } from '#lib/kandang/labels';
	import UtilBar from '#lib/kandang/UtilBar.svelte';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import DataTable from '#lib/ui/DataTable.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();
	const b = $derived(data.block);
	const pct = $derived(b.capacity > 0 ? (b.population / b.capacity) * 100 : 0); // hanya untuk lebar bar; angka resmi dari server
	const cols = [
		{ key: 'eartag', label: 'Eartag' },
		{ key: 'sex', label: 'Jenis Kelamin' },
		{ key: 'breed', label: 'Ras' },
		{ key: 'weight', label: 'Bobot', align: 'right' as const },
		{ key: 'health', label: 'Kondisi' }
	];
	const place = (x: { pen: { name: string } | null; block: { name: string } | null } | null) => (x?.pen ? `${x.pen.name}${x.block ? ` / ${x.block.name}` : ''}` : '—');
</script>

<a class="k-back" href="/barns/{b.pen.id}">← {b.pen.name}</a>
<PageHeader title="Blok {b.name}" subtitle="{b.code} · {b.pen.name}" />

{#if data.sample}
	<p class="banner info k-banner" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint kandang belum tersedia di API, jadi angka di bawah bukan data sebenarnya.</span>
	</p>
{/if}

<div class="k-page">
	<Card>
		<div class="id">
			<div>
				<div class="k-pill-row">
					<Badge tone={fillTone(b.fill_state)}>{label(FILL_STATE_LABEL, b.fill_state)}</Badge>
					{#if b.is_quarantine}<Badge tone="warning">Blok karantina</Badge>{/if}
				</div>
				<p class="code">{b.qr_payload}</p>
				<p class="k-muted" style="margin:0">Isi QR blok. <!-- TODO(design): gambar QR dibuat klien dan label QR dicetak lewat web (kontrak 03 §5.1.4); kode ditampilkan sebagai teks. --></p>
			</div>
			<!-- TODO(design): tombol "Catat Kesehatan" dan "Serah Terima" (allowed_actions record_health / create_handover) belum dibuat: form tulis ditunda. -->
		</div>
	</Card>

	<div class="k-grid4">
		<StatCard label="Populasi Saat Ini" value="{nf(b.population)} ekor" sub="Maks. {nf(b.capacity)} · sisa {nf(b.remaining)}" />
		<StatCard label="Jantan" value={nf(b.male_count)} sub="ekor" />
		<StatCard label="Betina" value={nf(b.female_count)} sub="ekor" />
		<StatCard label="Sakit" value={nf(b.sick_count)} tone={b.sick_count > 0 ? 'warning' : 'neutral'} sub="Dikarantina {nf(b.quarantined_count)}" />
	</div>

	<div class="k-split eq">
		<Card>
			<div class="k-card-head"><h2>Bobot Blok</h2></div>
			{#if b.weighed_count === 0 || b.avg_weight_g === null}
				<p class="k-muted" style="margin:0">Belum ada data timbang</p>
			{:else}
				<dl class="k-dl">
					<div><dt>Rata-rata</dt><dd class="k-strong">{weight(b.avg_weight_g)}</dd></div>
					<div><dt>Tertinggi</dt><dd>{b.max_weight_g === null ? '—' : weight(b.max_weight_g)}</dd></div>
					<div><dt>Terendah</dt><dd>{b.min_weight_g === null ? '—' : weight(b.min_weight_g)}</dd></div>
					<div><dt>Total</dt><dd>{weight(b.total_weight_g)}</dd></div>
					<div><dt>Penimbangan</dt><dd>{nf(b.weighed_count)} dari {nf(b.population)} ekor ditimbang{b.last_weighing_date ? ` · terakhir ${date(b.last_weighing_date)}` : ''}</dd></div>
				</dl>
			{/if}
		</Card>
		<Card>
			<div class="k-card-head"><h2>Ringkasan</h2></div>
			<dl class="k-dl">
				<div><dt>Kandang</dt><dd><a href="/barns/{b.pen.id}">{b.pen.name}</a></dd></div>
				<div><dt>Isian</dt><dd><UtilBar pct={pct} label="Isian blok {b.code}" /> {nf(b.population)}/{nf(b.capacity)} ekor</dd></div>
				<div><dt>Update terakhir</dt><dd>{dateTime(b.updated_at)}</dd></div>
			</dl>
		</Card>
	</div>

	<Card pad={false}>
		<div class="k-pad k-card-head">
			<h2>Daftar Ternak di Blok</h2>
			{#if data.canViewAnimals}<a href="/animals?block_id={b.id}">Lihat semua</a>{/if}
		</div>
		{#if b.livestock_preview.length === 0}
			<p class="k-table-note">Blok ini kosong.</p>
		{:else}
			<DataTable columns={cols} rows={b.livestock_preview} rowKey={(r) => r.id}>
				{#snippet cell(r, c)}
					{#if c.key === 'eartag'}{#if data.canViewAnimals}<a href="/animals/{r.id}">{r.eartag}</a>{:else}{r.eartag}{/if}
					{:else if c.key === 'sex'}{label(SEX_LABEL, r.sex)}
					{:else if c.key === 'breed'}{r.breed ?? '—'}
					{:else if c.key === 'weight'}{r.weight_g === null ? '—' : weight(r.weight_g)}
					{:else}<Badge tone={r.health_status === 'sick' ? 'danger' : 'success'}>{label(HEALTH_LABEL, r.health_status)}</Badge>{/if}
				{/snippet}
			</DataTable>
			<p class="k-table-note">Menampilkan {b.livestock_preview.length} dari {nf(b.population)} ekor.</p>
		{/if}
	</Card>

	<Card>
		<div class="k-card-head"><h2>Kejadian Terakhir</h2></div>
		{#if b.recent_events.length === 0}
			<p class="k-muted" style="margin:0">Belum ada kejadian.</p>
		{:else}
			<ul class="k-list">
				{#each b.recent_events as e (e.livestock_id + e.date + e.direction)}
					<li>
						<span>
							<Badge tone={e.direction === 'in' ? 'success' : 'neutral'}>{e.direction === 'in' ? 'Masuk' : 'Keluar'}</Badge>
							<strong>{e.eartag}</strong>
							{place(e.from)} → {place(e.to)}
						</span>
						<span class="sub">
							{date(e.date)} · {e.actor_name}
							{#if e.transfer_id && data.canViewTransfers}· <a href="/transfers/{e.transfer_id}">Lihat mutasi</a>{/if}
						</span>
					</li>
				{/each}
			</ul>
		{/if}
	</Card>
</div>

<style>
	.id {
		display: flex;
		justify-content: space-between;
		gap: 16px;
		flex-wrap: wrap;
	}
	.code {
		margin: 8px 0 4px;
		font: 700 28px/36px var(--font-sans);
		letter-spacing: 0.04em;
	}
</style>
