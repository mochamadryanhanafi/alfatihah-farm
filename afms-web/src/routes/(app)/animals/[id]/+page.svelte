<script lang="ts">
	import { navigating, page } from '$app/state';
	import { date, dateTime, rupiah, weight } from '#lib/format/index';
	import { nextHref } from '#lib/ternak/links';
	import {
		CONDITION_LABEL,
		EXIT_CATEGORY_LABEL,
		HEALTH_STATUS_AFTER_LABEL,
		MOVEMENT_TYPE_LABEL,
		ORIGIN_LABEL,
		SEX_LABEL,
		STATUS_LABEL,
		WEIGHING_TYPE_LABEL,
		conditionTone,
		fileSize,
		label,
		locationText,
		signedKg,
		statusTone
	} from '#lib/ternak/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import StatusNow from '#lib/ternak/StatusNow.svelte';
	import FlashNotice from '#lib/ternakform/FlashNotice.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';
	import StatCard from '#lib/ui/StatCard.svelte';

	let { data } = $props();

	const a = $derived(data.animal);
	const td = $derived(data.tabData);
	const loading = $derived(Boolean(navigating.to));
	const fmt1 = (v: number) => v.toLocaleString('id-ID', { maximumFractionDigits: 1 });

	const TABS = [
		{ key: 'ringkasan', label: 'Ringkasan' },
		{ key: 'bobot', label: 'Riwayat Bobot' },
		{ key: 'kesehatan', label: 'Kesehatan' },
		{ key: 'mutasi', label: 'Mutasi Kandang' },
		{ key: 'dokumen', label: 'Dokumen' }
	];

	// 💰 hanya bila field dikirim server (finance.view); jangan pernah "Rp 0" pengganti field yang tak ada.
	const hasCost = $derived('accumulated_cost_amount' in a && typeof a.accumulated_cost_amount === 'number');
	const hasPrice = $derived('purchase_price_amount' in a && typeof a.purchase_price_amount === 'number');
	const retryHref = $derived(page.url.pathname + page.url.search);
	const hasCursor = $derived(Boolean(page.url.searchParams.get('cursor')));
</script>

<PageHeader title={a.eartag} subtitle="Detail ternak">
	{#snippet actions()}
		<span class="badges">
			<Badge tone={statusTone(a.status)}>{label(STATUS_LABEL, a.status)}</Badge>
			<Badge tone={conditionTone(a.condition)}>{label(CONDITION_LABEL, a.condition)}</Badge>
			{#if a.is_quarantined}<Badge tone="warning">Karantina</Badge>{/if}
		</span>
		{#if data.actions.health}<Button variant="secondary" href="/health/new?eartag={encodeURIComponent(a.eartag)}">Kesehatan</Button>{/if}
		{#if data.actions.edit}<Button variant="secondary" href="/animals/{a.id}/edit">Ubah Data</Button>{/if}
		{#if data.actions.mortality}<Button variant="secondary" href="/mortalities/new?eartag={encodeURIComponent(a.eartag)}">Catat Kematian</Button>{/if}
	{/snippet}
</PageHeader>

<nav class="links" aria-label="Tautan terkait">
	<Button variant="secondary" href="/animals">&larr; Master Data</Button>
	{#if data.canWeigh}<Button variant="secondary" href="/weighings">Penimbangan</Button>{/if}
	{#if data.canHealth}<Button variant="secondary" href="/health">Kesehatan &amp; Treatment</Button><Button variant="secondary" href="/quarantines">Karantina</Button>{/if}
	{#if data.canMovement}<Button variant="secondary" href="/transfers">Mutasi</Button>{/if}
</nav>

<FlashNotice messages={{ intake: { text: 'Ternak {e} tersimpan', link: { href: '/animals/incoming/new', label: 'Catat Lagi' } }, edit: { text: 'Data ternak diperbarui.' } }} />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data dummy.</strong> Data asli ternak belum ada, jadi data di bawah bukan data sebenarnya.</span>
	</p>
{/if}

{#if a.exit}
	<p class="banner exited" role="status">
		<Icon name="circle-alert" size={20} />
		<span>
			<strong>Sudah keluar: {label(EXIT_CATEGORY_LABEL, a.exit.category)}</strong> · {date(a.exit.date)}
			{#if data.canExit}· <a href="/exits/{a.exit.exit_id}">Lihat catatan keluar</a>{/if}
		</span>
	</p>
{/if}

<div class="page" class:loading aria-busy={loading}>
	<StatusNow items={data.statusNow} />

	<div class="stats">
		<StatCard label="Kandang" value={locationText(a.location)} sub={a.located_since ? `sejak ${date(a.located_since)}` : undefined} />
		<StatCard label="Bobot Terakhir" value={a.last_weight_g === null ? '—' : weight(a.last_weight_g)} sub={a.last_weighed_on ? `ditimbang ${date(a.last_weighed_on)}` : undefined} />
		{#if typeof a.weight_gain_g === 'number'}
			<StatCard
				label="Kenaikan Bobot"
				value={signedKg(a.weight_gain_g)}
				sub={typeof a.adg_g_per_day === 'number' ? `${fmt1(a.adg_g_per_day)} g/hari` : undefined}
				tone={a.weight_gain_g < 0 ? 'danger' : 'neutral'}
			/>
		{/if}
		{#if hasCost}
			<StatCard label="Akumulasi Biaya" value={rupiah(a.accumulated_cost_amount as number)} sub="termasuk harga beli" />
		{/if}
	</div>

	<div class="cols">
		<Card>
			<h2 class="card-title">Informasi</h2>
			<dl>
				<dt>Eartag</dt><dd>{a.eartag}</dd>
				<dt>Kelamin</dt><dd>{label(SEX_LABEL, a.sex)}</dd>
				<dt>Ras</dt><dd>{a.breed_name ?? '—'}</dd>
				{#if 'birth_date' in a}<dt>Tanggal Lahir</dt><dd>{a.birth_date ? date(a.birth_date) : '—'}</dd>{/if}
				{#if 'eartag_color' in a}<dt>Warna Eartag</dt><dd>{a.eartag_color ?? '—'}</dd>{/if}
				{#if a.origin}<dt>Asal</dt><dd>{label(ORIGIN_LABEL, a.origin)}</dd>{/if}
				{#if a.supplier}<dt>Supplier</dt><dd>{a.supplier.name}</dd>{/if}
				{#if a.partner}<dt>Mitra</dt><dd>{a.partner.name}</dd>{/if}
				{#if a.dam}<dt>ID Induk</dt><dd><a href="/animals/{a.dam.id}">{a.dam.eartag}</a></dd>{/if}
				{#if a.entry_date}<dt>Tanggal Masuk</dt><dd>{date(a.entry_date)}</dd>{/if}
				{#if typeof a.initial_weight_g === 'number'}<dt>Bobot Awal</dt><dd>{weight(a.initial_weight_g)}</dd>{/if}
				{#if a.notes}<dt>Catatan</dt><dd>{a.notes}</dd>{/if}
			</dl>
		</Card>

		<Card pad={false}>
			<div class="tabs" role="tablist" aria-label="Rincian ternak">
				{#each TABS as t (t.key)}
					<a
						role="tab"
						href="?tab={t.key}"
						class:on={data.tab === t.key}
						aria-selected={data.tab === t.key}
						aria-current={data.tab === t.key ? 'page' : undefined}>{t.label}</a
					>
				{/each}
			</div>

			<div class="panel" role="tabpanel">
				{#if data.tabSample && data.tab !== 'ringkasan' && !data.sample}
					<p class="banner info" role="status"><Icon name="circle-alert" size={20} /><span><strong>Data dummy.</strong> Data asli tab ini belum ada; isi di bawah hanya contoh.</span></p>
				{/if}

				{#if data.tabError}
					<EmptyState icon="circle-alert" title="Data tab tidak dapat dimuat" description={data.tabError}>
						<a class="retry" href={retryHref}>Coba lagi</a>
					</EmptyState>
				{:else if td.tab === 'ringkasan'}
					<dl class="wide">
						<dt>Lokasi sekarang</dt><dd>{locationText(a.location)}{a.located_since ? ` · sejak ${date(a.located_since)}` : ''}</dd>
						<dt>Kondisi</dt><dd>{label(CONDITION_LABEL, a.condition)}</dd>
						<dt>Karantina</dt>
						<dd>
							{#if a.is_quarantined}
								Sedang dikarantina{#if data.canHealth} · <a href="/quarantines">Lihat Karantina</a>{/if}
							{:else}Tidak{/if}
						</dd>
						{#if a.last_weight_g !== null}<dt>Bobot Terakhir</dt><dd>{weight(a.last_weight_g)}{a.last_weighed_on ? ` · ditimbang ${date(a.last_weighed_on)}` : ''}</dd>{/if}
						{#if typeof a.adg_g_per_day === 'number'}<dt>Pertambahan Bobot Harian</dt><dd>{fmt1(a.adg_g_per_day)} g/hari</dd>{/if}
						{#if hasPrice}<dt>Harga Beli</dt><dd>{rupiah(a.purchase_price_amount as number)}</dd>{/if}
						{#if hasCost}<dt>Akumulasi Biaya</dt><dd>{rupiah(a.accumulated_cost_amount as number)}</dd>{/if}
						{#if a.exit}
							<dt>Tanggal Keluar</dt><dd>{date(a.exit.date)}</dd>
							<dt>Jenis Keluar</dt><dd>{label(EXIT_CATEGORY_LABEL, a.exit.category)}</dd>
							{#if a.exit.cause}<dt>Alasan</dt><dd>{a.exit.cause}</dd>{/if}
							{#if a.exit.exit_weight_g !== null}<dt>Bobot Keluar</dt><dd>{weight(a.exit.exit_weight_g)}</dd>{/if}
						{/if}
					</dl>
					<!-- TODO(design): tab DESIGN.md §5.1 tanpa data di kontrak 02 (Identitas, Pertumbuhan, Treatment, Pakan, Pembelian, Biaya, Pemotongan, Karkas, Penjualan & Kirim, Linimasa, Audit) belum dibangun. -->
				{:else if td.tab === 'bobot'}
					{#if td.summary}
						<div class="mini4">
							<div><span>Bobot Awal</span><strong>{weight(td.summary.initial_weight_g)}</strong></div>
							<div><span>Bobot Terakhir</span><strong>{weight(td.summary.last_weight_g)}</strong></div>
							<div><span>Total Kenaikan</span><strong>{signedKg(td.summary.total_gain_g)}</strong></div>
							<div><span>ADG</span><strong>{td.summary.adg_g_per_day === null ? '—' : `${fmt1(td.summary.adg_g_per_day)} g/hari`}</strong></div>
						</div>
					{/if}
					{#if td.rows.length === 0}
						<EmptyState icon="scale" title="Belum ada riwayat bobot" description="Catatan timbang ternak ini akan tampil di sini." />
					{:else}
						<div class="tw">
							<table class="mt">
								<thead>
									<tr><th>Tanggal</th><th>Jenis</th><th class="r">Bobot</th><th class="r">Sebelumnya</th><th class="r">Selisih</th><th>Petugas</th><th>Catatan</th></tr>
								</thead>
								<tbody>
									{#each td.rows as w (w.id)}
										<tr>
											<td data-label="Tanggal">{date(w.date)}</td>
											<td data-label="Jenis">
												{label(WEIGHING_TYPE_LABEL, w.type)}
												{#if w.is_unusual}<Badge tone="warning">Tidak wajar</Badge>{/if}
												{#if w.correction_state === 'corrected'}<Badge tone="info">Dikoreksi</Badge>{/if}
											</td>
											<td class="r" data-label="Bobot">{weight(w.weight_g)}</td>
											<td class="r" data-label="Sebelumnya">{w.previous_weight_g === null ? '—' : weight(w.previous_weight_g)}</td>
											<td class="r" data-label="Selisih">{w.delta_weight_g === null ? '—' : `${signedKg(w.delta_weight_g)}${w.delta_percent === null ? '' : ` (${fmt1(w.delta_percent)}%)`}`}</td>
											<td data-label="Petugas">{w.officer.name}</td>
											<td data-label="Catatan">{w.notes ?? '—'}</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				{:else if td.tab === 'kesehatan'}
					{#if td.episodes === 0}
						<p class="note">Ternak ini belum pernah dikarantina.</p>
					{:else if td.episodes && td.episodes > 0}
						<p class="note">Pernah dikarantina {td.episodes} kali.{#if data.canHealth} <a href="/quarantines">Lihat Karantina</a>{/if}</p>
					{/if}
					{#if td.rows.length === 0}
						<EmptyState icon="stethoscope" title="Belum ada catatan kesehatan" description="Penanganan kesehatan ternak ini akan tampil di sini." />
					{:else}
						<div class="tw">
							<table class="mt">
								<thead>
									<tr><th>Tanggal</th><th>Penanganan</th><th>Keluhan</th><th>Tindakan</th><th>Obat · Dosis</th><th>Petugas</th><th>Setelah</th></tr>
								</thead>
								<tbody>
									{#each td.rows as h (h.id)}
										<tr>
											<td data-label="Tanggal">{date(h.date)}</td>
											<td data-label="Penanganan">{h.treatment_type.name}</td>
											<td data-label="Keluhan">{h.complaint ?? '—'}</td>
											<td data-label="Tindakan">{h.action ?? '—'}</td>
											<td data-label="Obat · Dosis">{h.medicine ? `${h.medicine.name}${h.dose ? ` · ${h.dose}` : ''}` : (h.dose ?? '—')}</td>
											<td data-label="Petugas">{h.officer.name}</td>
											<td data-label="Setelah">
												<Badge tone={h.status_after === 'quarantine' ? 'warning' : 'neutral'}>{label(HEALTH_STATUS_AFTER_LABEL, h.status_after)}</Badge>
												{#if h.is_recovered}<Badge tone="success">Sembuh</Badge>{/if}
											</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				{:else if td.tab === 'mutasi'}
					{#if td.rows.length === 0}
						<EmptyState icon="map-pin" title="Belum ada riwayat mutasi" description="Perpindahan kandang ternak ini akan tampil di sini." />
					{:else}
						<div class="tw">
							<table class="mt">
								<thead><tr><th>Tanggal</th><th>Jenis</th><th>Dari</th><th>Ke</th><th>Dokumen</th></tr></thead>
								<tbody>
									{#each td.rows as m (m.id)}
										<tr>
											<td data-label="Tanggal">{date(m.date)}</td>
											<td data-label="Jenis">{label(MOVEMENT_TYPE_LABEL, m.type)}</td>
											<td data-label="Dari">{m.from ? locationText(m.from) : '—'}</td>
											<td data-label="Ke">{locationText(m.to)}</td>
											<td data-label="Dokumen">{m.transfer?.number ?? '—'}</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				{:else if td.tab === 'dokumen'}
					{#if td.rows.length === 0}
						<EmptyState icon="circle-alert" title="Belum ada dokumen" />
					{:else}
						<div class="tw">
							<table class="mt">
								<thead><tr><th>Nama</th><th>Jenis</th><th class="r">Ukuran</th><th>Diunggah</th><th>Oleh</th></tr></thead>
								<tbody>
									{#each td.rows as d (d.id)}
										<tr>
											<td data-label="Nama"><a href={d.file_url} target="_blank" rel="noopener noreferrer">{d.name}</a></td>
											<td data-label="Jenis">{d.content_type}</td>
											<td class="r" data-label="Ukuran">{fileSize(d.size)}</td>
											<td data-label="Diunggah">{dateTime(d.uploaded_at)}</td>
											<td data-label="Oleh">{d.uploaded_by.name}</td>
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					{/if}
				{/if}

				{#if td.tab !== 'ringkasan' && td.page?.next_cursor}
					<nav class="more" aria-label="Halaman">
						{#if hasCursor}<a href="?tab={data.tab}">Halaman pertama</a>{/if}
						<a href={nextHref(new URL(page.url.href), td.page.next_cursor)} rel="next">Berikutnya</a>
					</nav>
				{/if}
			</div>
		</Card>
	</div>
</div>

<style>
	.badges {
		display: inline-flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.links {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin: -8px 0 12px;
	}
	.banner {
		margin: 0 0 12px;
	}
	.banner.exited {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
		color: var(--color-warning);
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
	.stats {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	@media (min-width: 900px) {
		.stats {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.cols {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
		align-items: start;
	}
	@media (min-width: 1000px) {
		.cols {
			grid-template-columns: minmax(0, 1fr) minmax(0, 2fr);
		}
	}
	.card-title {
		margin: 0 0 12px;
		font: 600 16px/24px var(--font-sans);
	}
	dl {
		display: grid;
		grid-template-columns: max-content minmax(0, 1fr);
		gap: 8px 16px;
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}
	dt {
		color: var(--color-text-secondary);
	}
	dd {
		margin: 0;
		overflow-wrap: anywhere;
	}
	.wide {
		padding: 16px;
	}
	.tabs {
		display: flex;
		overflow-x: auto;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.tabs a {
		display: inline-flex;
		align-items: center;
		min-height: 44px;
		padding: 0 16px;
		border-bottom: 2px solid transparent;
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
		white-space: nowrap;
	}
	.tabs a.on {
		color: var(--color-brand-700);
		border-bottom-color: var(--color-brand-600);
		font-weight: 600;
	}
	.panel > .banner,
	.note {
		margin: 12px 16px 0;
	}
	.note {
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.mini4 {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
		padding: 16px;
	}
	@media (min-width: 700px) {
		.mini4 {
			grid-template-columns: repeat(4, minmax(0, 1fr));
		}
	}
	.mini4 div {
		display: grid;
		gap: 2px;
		padding: 12px;
		background: var(--color-bg);
		border-radius: var(--radius-control);
	}
	.mini4 span {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.mini4 strong {
		font: 700 16px/24px var(--font-sans);
	}
	.tw {
		overflow-x: auto;
	}
	.mt {
		width: 100%;
		border-collapse: collapse;
		font: 400 14px/20px var(--font-sans);
	}
	.mt th {
		padding: 10px 12px;
		background: var(--color-bg);
		border-bottom: var(--border-width) solid var(--color-border);
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
		text-align: left;
		white-space: nowrap;
	}
	.mt td {
		padding: 12px;
		border-bottom: var(--border-width) solid var(--color-border);
		vertical-align: top;
		font-variant-numeric: tabular-nums;
	}
	.r {
		text-align: right !important;
	}
	.more {
		display: flex;
		justify-content: flex-end;
		gap: 16px;
		padding: 12px 16px;
		font: 600 14px/20px var(--font-sans);
	}
	.retry {
		min-height: var(--size-control);
		padding: 0 16px;
		display: inline-flex;
		align-items: center;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
	}
	@media (max-width: 720px) {
		.mt thead {
			display: none;
		}
		.mt,
		.mt tbody {
			display: block;
		}
		.mt tbody tr {
			display: grid;
			gap: 4px;
			padding: 12px;
			border-bottom: var(--border-width) solid var(--color-border);
		}
		.mt td {
			display: flex;
			justify-content: space-between;
			gap: 16px;
			padding: 0;
			border: 0;
			text-align: right;
		}
		.mt td::before {
			content: attr(data-label);
			color: var(--color-text-secondary);
			text-align: left;
			flex: none;
		}
	}
</style>
