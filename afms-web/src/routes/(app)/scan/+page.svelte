<script lang="ts">
	import { navigating } from '$app/state';
	import { date, percent, weight } from '#lib/format/index';
	import { label, LIVESTOCK_STATUS_LABEL, SCAN_KIND_LABEL, SEX_LABEL, scanDetailHref, TRACE_NODE_LABEL, TRACE_TYPE } from '#lib/umum/labels';
	import CameraScanner from '#lib/umum/CameraScanner.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';
	import PageHeader from '#lib/ui/PageHeader.svelte';

	let { data } = $props();

	// svelte-ignore state_referenced_locally
	let code = $state(data.code);
	$effect(() => {
		code = data.code;
	});
	const loading = $derived(Boolean(navigating.to));
	const t = $derived(data.trace);
	const w = (g: number | null | undefined) => (typeof g === 'number' ? weight(g) : '—');
</script>

<PageHeader title="Scan & Trace" subtitle="Scan QR/barcode atau ketik kode: eartag, RFID, Carcass ID, LOT, nomor pengiriman, batch potong." />

{#if data.sample}
	<p class="banner info" role="status">
		<Icon name="circle-alert" size={20} />
		<span><strong>Data contoh.</strong> Endpoint scan dan trace belum tersedia di API; hanya kode <strong>{data.sampleCode}</strong> yang punya data contoh.</span>
	</p>
{/if}

{#if t}
	<div class="wide" class:loading aria-busy={loading}>
		<div class="trace-head">
			<h2>Trace {t.root.title}</h2>
			<div class="row">
				<button type="button" class="btn" onclick={() => window.print()}>Cetak</button>
				<a class="btn" href="/scan">Scan Lain</a>
			</div>
		</div>

		<Card>
			<ol class="chain" aria-label="Rantai asal-usul">
				{#each t.chain as n (n.key)}
					<li class:empty={n.state === 'empty'} class:restricted={n.restricted}>
						<span class="nk">{label(TRACE_NODE_LABEL, n.key)}</span>
						{#if n.restricted}
							<!-- TODO(design): teks bagian rantai tanpa izin belum ada di DESIGN.md -->
							<strong>Tidak ada akses</strong>
						{:else if n.state === 'present'}
							<strong>{n.title ?? '—'}</strong>
							{#if n.count > 1}<span class="cnt">{n.count} butir</span>{/if}
						{:else}
							<span class="none">Belum ada</span>
						{/if}
					</li>
				{/each}
			</ol>
		</Card>

		{#if t.is_truncated}
			<p class="banner warn" role="status"><Icon name="circle-alert" size={20} /><span>Sebagian bagian rantai dipotong (maksimal 200 butir per bagian).</span></p>
		{/if}

		<div class="grid2">
			{#if t.livestock}
				<Card pad={false}>
					<h3>Ternak &amp; Asal</h3>
					{#if t.livestock.length === 0}<p class="empty-note">Tidak ada data.</p>{:else}
						<div class="scroll"><table>
							<thead><tr><th>Eartag</th><th>Kelamin</th><th>Ras</th><th>Status</th><th>Asal</th><th>Masuk</th><th class="n">Bobot Awal</th><th class="n">Bobot Terakhir</th></tr></thead>
							<tbody>
								{#each t.livestock as l (l.id)}
									<tr><td><strong>{l.eartag}</strong></td><td>{label(SEX_LABEL, l.sex)}</td><td>{l.breed_name}</td><td>{label(LIVESTOCK_STATUS_LABEL, l.status)}</td><td>{l.source_name ?? '—'}</td><td>{date(l.entry_date)}</td><td class="n">{w(l.initial_weight_g)}</td><td class="n">{w(l.last_weight_g)}</td></tr>
								{/each}
							</tbody>
						</table></div>
					{/if}
				</Card>
			{/if}
			{#if t.locations}
				<Card pad={false}>
					<h3>Riwayat Kandang &amp; Blok</h3>
					{#if t.locations.length === 0}<p class="empty-note">Tidak ada data.</p>{:else}
						<div class="scroll"><table>
							<thead><tr><th>Eartag</th><th>Kandang</th><th>Blok</th><th>Dari</th><th>Sampai</th></tr></thead>
							<tbody>
								{#each t.locations as l, i (i)}
									<tr><td>{l.eartag}</td><td>{l.pen?.name ?? '—'}</td><td>{l.block?.name ?? '—'}</td><td>{date(l.from_date)}</td><td>{l.to_date ? date(l.to_date) : 'Sekarang'}</td></tr>
								{/each}
							</tbody>
						</table></div>
					{/if}
				</Card>
			{/if}
			{#if t.slaughter || t.carcasses}
				<Card pad={false}>
					<h3>Pemotongan &amp; Karkas</h3>
					{#if (t.slaughter?.length ?? 0) + (t.carcasses?.length ?? 0) === 0}<p class="empty-note">Belum ada data pemotongan atau karkas.</p>{/if}
					{#if t.slaughter?.length}
						<div class="scroll"><table>
							<thead><tr><th>Batch</th><th>Tanggal</th><th class="n">Bobot Hidup</th><th class="n">Bobot Karkas</th><th class="n">Yield</th></tr></thead>
							<tbody>
								{#each t.slaughter as s, i (i)}
									<tr><td>{s.batch?.number ?? '—'}</td><td>{date(s.slaughter_date)}</td><td class="n">{w(s.live_weight_g)}</td><td class="n">{w(s.carcass_weight_g)}</td><td class="n">{typeof s.yield_percent === 'number' ? percent(s.yield_percent) : '—'}</td></tr>
								{/each}
							</tbody>
						</table></div>
					{/if}
					{#if t.carcasses?.length}
						<div class="scroll"><table>
							<thead><tr><th>No. Karkas</th><th>Eartag</th><th class="n">Bobot</th><th>Grade</th><th>Status</th><th>Lokasi</th></tr></thead>
							<tbody>
								{#each t.carcasses as c (c.id)}
									<tr><td>{c.number}</td><td>{c.eartag ?? '—'}</td><td class="n">{w(c.weight_g)}</td><td>{c.grade ?? '—'}</td><td>{c.status}</td><td>{c.storage_location ?? '—'}</td></tr>
								{/each}
							</tbody>
						</table></div>
					{/if}
				</Card>
			{/if}
			{#if t.lots}
				<Card pad={false}>
					<h3>LOT Produk</h3>
					{#if t.lots.length === 0}<p class="empty-note">Belum ada LOT produk.</p>{:else}
						<div class="scroll"><table>
							<thead><tr><th>No. LOT</th><th>Produk</th><th class="n">Bobot</th><th>Kedaluwarsa</th><th>Status</th><th>Gudang</th></tr></thead>
							<tbody>
								{#each t.lots as l (l.id)}
									<tr><td>{l.number}</td><td>{l.product_name}</td><td class="n">{w(l.weight_g)}</td><td>{l.expires_on ? date(l.expires_on) : '—'}</td><td>{l.status}</td><td>{[l.warehouse, l.location].filter(Boolean).join(' · ') || '—'}</td></tr>
								{/each}
							</tbody>
						</table></div>
					{/if}
				</Card>
			{/if}
		</div>
		{#if t.shipments}
			<Card pad={false}>
				<h3>Pengiriman &amp; Customer</h3>
				{#if t.shipments.length === 0}<p class="empty-note">Belum ada pengiriman.</p>{:else}
					<div class="scroll"><table>
						<thead><tr><th>No. Pengiriman</th><th>Surat Jalan</th><th>Status</th><th>Tanggal</th><th>Kota Tujuan</th><th>Customer</th></tr></thead>
						<tbody>
							{#each t.shipments as s (s.id)}
								<tr><td>{s.number ?? '—'}</td><td>{s.delivery_note?.number ?? '—'}</td><td>{s.status}</td><td>{date(s.date)}</td><td>{s.destination_city ?? '—'}</td><td>{s.customer?.name ?? '—'}</td></tr>
							{/each}
						</tbody>
					</table></div>
				{/if}
			</Card>
		{/if}
	</div>
{:else}
	<div class="narrow" class:loading aria-busy={loading}>
		<Card>
			<form method="GET" action="/scan" class="find">
				<label for="code">Kode</label>
				<div class="inrow">
					<input id="code" name="code" type="text" bind:value={code} placeholder="Ketik / scan kode…" autocomplete="off" autocapitalize="characters" spellcheck="false" maxlength="64" />
					<button type="submit" class="go">Cari</button>
				</div>
			</form>
		</Card>

		<Card>
			<CameraScanner />
		</Card>

		{#if data.traceError}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{data.traceError}</span></p>
		{/if}
		{#if data.loadError}
			<Card pad={false}>
				<EmptyState icon="circle-alert" title="Kode tidak dapat dicari" description={data.loadError}>
					<a class="go" href="/scan?code={encodeURIComponent(data.code)}">Coba lagi</a>
				</EmptyState>
			</Card>
		{:else if data.hint}
			<p class="banner danger" role="alert"><Icon name="circle-alert" size={20} /><span>{data.hint}</span></p>
		{:else if data.notFound}
			<p class="banner warn" role="status"><Icon name="circle-alert" size={20} /><span>{data.notFound}</span></p>
		{:else if data.matches.length}
			{#if data.matches.length > 1}
				<p class="hintp">Kode ini cocok dengan lebih dari satu jenis data. Pilih yang Anda maksud.</p>
			{/if}
			{#each data.matches as m (m.kind + m.id)}
				{@const detail = m.allowed_actions.includes('view_detail') ? scanDetailHref(m.kind, m.id) : null}
				{@const traceType = TRACE_TYPE[m.kind]}
				<Card>
					<article class="res">
						<span class="kind">{label(SCAN_KIND_LABEL, m.kind)}</span>
						<h2>{m.title}</h2>
						{#if m.subtitle}<p class="sub">{m.subtitle}</p>{/if}
						<!-- TODO(design): gambar QR belum dirender (tanpa dependensi QR); isi QR ditampilkan sebagai teks. -->
						<p class="qr">Isi QR: <code>{m.qr_payload}</code></p>
						{#if m.facts.length}
							<dl>
								{#each m.facts as f (f.key)}
									<div><dt>{f.label}</dt><dd>{f.value}</dd></div>
								{/each}
							</dl>
						{/if}
						<div class="acts">
							{#if detail}<a class="go" href={detail}>Detail</a>{/if}
							{#if traceType && m.allowed_actions.includes('trace')}
								<a class="btn" href="/scan?code={encodeURIComponent(m.code)}&trace={traceType}&tid={encodeURIComponent(m.id)}">Trace</a>
							{/if}
						</div>
					</article>
				</Card>
			{/each}
		{:else if !data.code}
			<p class="hintp">Ketik kode lalu tekan Cari, atau pakai kamera untuk memindai QR/barcode.</p>
		{/if}
	</div>
{/if}

<style>
	.banner {
		margin: 0 0 12px;
	}
	.banner.warn {
		background: var(--color-warning-bg);
		border-color: var(--color-warning-border);
		color: var(--color-warning);
	}
	.narrow {
		display: grid;
		gap: 12px;
		max-width: 560px;
		margin: 0 auto;
		transition: opacity 0.15s;
	}
	.wide {
		display: grid;
		gap: 12px;
		transition: opacity 0.15s;
	}
	.loading {
		opacity: 0.55;
		pointer-events: none;
	}
	.find {
		display: grid;
		gap: 6px;
	}
	label {
		font: 500 14px/20px var(--font-sans);
	}
	.inrow {
		display: flex;
		gap: 8px;
	}
	input {
		flex: 1;
		min-width: 0;
		min-height: 48px;
		padding: 0 14px;
		border: var(--border-width) solid var(--color-input-border);
		border-radius: var(--radius-control);
		background: var(--color-surface);
		font: 500 18px/24px var(--font-sans);
		text-transform: uppercase;
	}
	input:focus {
		outline: 2px solid var(--color-brand-600);
		border-color: var(--color-brand-600);
	}
	.go,
	.btn {
		display: inline-flex;
		align-items: center;
		justify-content: center;
		min-height: 44px;
		padding: 0 18px;
		border: var(--border-width) solid transparent;
		border-radius: var(--radius-control);
		background: var(--color-brand-600);
		color: var(--color-on-brand);
		font: 600 14px/20px var(--font-sans);
		text-decoration: none;
		cursor: pointer;
	}
	.btn {
		background: var(--color-surface);
		color: var(--color-text);
		border-color: var(--color-input-border);
	}
	.hintp {
		margin: 0;
		text-align: center;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.res {
		display: grid;
		gap: 8px;
	}
	.kind {
		justify-self: start;
		padding: 2px 10px;
		border-radius: 999px;
		background: var(--color-brand-100);
		color: var(--color-brand-700);
		font: 600 12px/18px var(--font-sans);
	}
	h2 {
		margin: 0;
		font: 700 22px/28px var(--font-sans);
	}
	.sub {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.qr {
		margin: 0;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	dl {
		display: grid;
		gap: 6px;
		margin: 4px 0;
	}
	dl div {
		display: flex;
		justify-content: space-between;
		gap: 12px;
		padding-bottom: 6px;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	dt {
		color: var(--color-text-secondary);
		font: 400 14px/20px var(--font-sans);
	}
	dd {
		margin: 0;
		font: 600 14px/20px var(--font-sans);
		text-align: right;
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-top: 4px;
	}
	.acts .go,
	.acts .btn {
		flex: 1 1 140px;
		min-height: 48px;
	}
	.trace-head {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.trace-head h2 {
		font-size: 20px;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.chain {
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	@media (min-width: 900px) {
		.chain {
			flex-direction: row;
		}
		.chain li {
			flex: 1;
		}
	}
	.chain li {
		display: grid;
		gap: 2px;
		align-content: start;
		min-width: 0;
		padding: 10px 12px;
		border: 2px solid var(--color-brand-600);
		border-radius: var(--radius-control);
		background: var(--color-brand-100);
	}
	.chain li.empty {
		border: 2px dashed var(--color-input-border);
		background: transparent;
	}
	.chain li.restricted {
		border-style: dotted;
		background: var(--color-surface-muted);
	}
	.nk {
		font: 600 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.chain strong {
		font: 600 14px/20px var(--font-sans);
		overflow-wrap: anywhere;
	}
	.cnt,
	.none {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.grid2 {
		display: grid;
		gap: 12px;
		grid-template-columns: minmax(0, 1fr);
	}
	@media (min-width: 1100px) {
		.grid2 {
			grid-template-columns: repeat(2, minmax(0, 1fr));
		}
	}
	h3 {
		margin: 0;
		padding: 14px 16px;
		font: 600 16px/24px var(--font-sans);
		border-bottom: var(--border-width) solid var(--color-border);
	}
	.empty-note {
		margin: 0;
		padding: 14px 16px;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.scroll {
		overflow-x: auto;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		font: 400 13px/18px var(--font-sans);
	}
	th,
	td {
		padding: 10px 12px;
		text-align: left;
		white-space: nowrap;
		border-bottom: var(--border-width) solid var(--color-border);
	}
	th {
		background: var(--color-surface-muted);
		font: 600 12px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.n {
		text-align: right;
	}
</style>
