<script lang="ts">
	import { navigating } from '$app/state';
	import BlockTiles from '#lib/beranda/BlockTiles.svelte';
	import { attentionHref, QUICK_ACTIONS } from '#lib/beranda/helpers';
	import { dateTime, percent } from '#lib/format/index';
	import '#lib/kandang/kandang.css';
	import UtilBar from '#lib/kandang/UtilBar.svelte';
	import TimTaskStatus from '#lib/tim/TimTaskStatus.svelte';
	import { SHIFT_LABEL, label } from '#lib/tim/labels';
	import Badge from '#lib/ui/Badge.svelte';
	import Card from '#lib/ui/Card.svelte';
	import EmptyState from '#lib/ui/EmptyState.svelte';
	import Icon from '#lib/ui/Icon.svelte';

	let { data } = $props();

	const loading = $derived(Boolean(navigating.to));
	const nf = (n: number) => n.toLocaleString('id-ID');
	const home = $derived(data.home);
	const attention = $derived(home?.attention?.items ?? []);
	const actions = $derived((home?.quick_actions ?? []).filter((k) => k in QUICK_ACTIONS));
	const sum = $derived(home?.livestock_summary);
	const tasks = $derived(home?.tasks_today);
	const ho = $derived(home?.last_handover);
	const pen = $derived(data.pen);
	const emptyBlocks = $derived(pen ? pen.blocks.filter((b) => b.fill_state === 'empty').length : 0);

	// Ikon butir Perlu Perhatian (01 §3.5: "juga dipakai aplikasi memilih ikon").
	const ATT_ICON: Record<string, string> = {
		overdue_tasks: 'clipboard-list',
		low_stock_items: 'warehouse',
		handover_variance: 'clipboard-list',
		unweighed_livestock: 'scale',
		pen_almost_full: 'warehouse',
		overdue_invoices: 'file-text'
	};
	const shift = (s: string) => label(SHIFT_LABEL, s).toLowerCase();
</script>

<header class="hd">
	<h1>Assalamu'alaikum, {data.me.name}</h1>
	<p>{data.farm.role_label} · {data.farm.name}</p>
</header>

{#if data.homeError}
	<p class="banner danger" role="alert">
		<Icon name="circle-alert" size={20} />
		<span><strong>Ringkasan beranda tidak dapat dimuat.</strong> {data.homeError} <a href="/beranda{data.selectedId ? `?kandang=${data.selectedId}` : ''}">Coba lagi</a></span>
	</p>
{/if}

<div class="grid" class:loading aria-busy={loading}>
	<div class="main">
		{#if data.pensError}
			<Card pad={false}>
				<EmptyState icon="circle-alert" title="Data kandang tidak dapat dimuat" description={data.pensError}>
					<a class="k-retry" href="/beranda">Coba lagi</a>
				</EmptyState>
			</Card>
		{:else if data.pens.length === 0}
			<Card pad={false}>
				<EmptyState icon="warehouse" title="Belum ada kandang" description="Kandang dikelola lewat master kandang. Hubungi admin farm bila kandang belum terdaftar." />
			</Card>
		{:else}
			<nav class="pens" aria-label="Pilih kandang">
				{#each data.pens as p (p.id)}
					<a
						href="/beranda?kandang={p.id}"
						data-sveltekit-noscroll
						data-sveltekit-replacestate
						class:on={p.id === data.selectedId}
						aria-current={p.id === data.selectedId ? 'page' : undefined}
					>
						<span>{p.name}</span>
						<span class="pct">{percent(p.utilization_pct)}</span>
					</a>
				{/each}
			</nav>

			<Card>
				{#if data.penError || !pen}
					<EmptyState icon="circle-alert" title="Data kandang tidak dapat dimuat" description={data.penError ?? undefined}>
						<a class="k-retry" href="/beranda?kandang={data.selectedId}">Coba lagi</a>
					</EmptyState>
				{:else}
					<div class="pen-head">
						<h2><a href="/barns/{pen.id}">{pen.name}</a> <span class="k-muted">· {pen.code}</span></h2>
					</div>
					<div class="stats">
						<a class="st pop" href="/animals?pen_id={pen.id}">
							<span class="lb">Populasi</span>
							<span class="val"><b>{nf(pen.population)}</b>/{nf(pen.capacity)} ekor</span>
							<UtilBar pct={pen.utilization_pct} label="Utilisasi {pen.name}" showText />
						</a>
						<a class="st" class:hot={pen.sick_count > 0} href="/animals?pen_id={pen.id}&condition=sick">
							<span class="lb"><span class="dot danger"></span>Sakit</span>
							<span class="val"><b>{nf(pen.sick_count)}</b></span>
							<span class="sub">ekor dalam perawatan</span>
						</a>
						<a class="st" href="/animals?pen_id={pen.id}&is_quarantined=true">
							<span class="lb"><span class="dot warning"></span>Dikarantina</span>
							<span class="val"><b>{nf(pen.quarantined_count)}</b></span>
							<span class="sub">ekor</span>
						</a>
						<a class="st" href="/barns?view=empty#denah">
							<span class="lb"><span class="dot muted"></span>Blok Kosong</span>
							<span class="val"><b>{nf(emptyBlocks)}</b></span>
							<!-- TODO(design): keterangan "dari n blok" belum ada di DESIGN.md/AFMS-004. -->
							<span class="sub">dari {nf(pen.block_count)} blok</span>
						</a>
					</div>
					{#if pen.blocks.length === 0}
						<p class="k-muted none">Kandang ini belum punya blok.</p>
					{:else}
						<BlockTiles blocks={pen.blocks} />
					{/if}
				{/if}
			</Card>
		{/if}
	</div>

	<div class="side">
		{#if attention.length > 0}
			<section class="att" aria-labelledby="att-h">
				<h2 id="att-h" class="sec">Perlu Perhatian <span class="count">{nf(home?.attention?.total ?? attention.length)}</span></h2>
				<ul class="list">
					{#each attention as it (it.key + (it.target?.id ?? ''))}
						{@const href = attentionHref(it.target)}
						<li>
							<svelte:element this={href ? 'a' : 'div'} class="row" {href}>
								<span class="ib {it.severity}"><Icon name={ATT_ICON[it.key] ?? 'circle-alert'} size={20} /></span>
								<span class="tx">
									<strong>{it.title}</strong>
									{#if it.subtitle}<span>{it.subtitle}</span>{/if}
								</span>
								{#if href}<Icon name="chevron-right" size={20} />{/if}
							</svelte:element>
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		{#if actions.length > 0}
			<section class="acts" aria-labelledby="act-h">
				<h2 id="act-h" class="sec">Aksi Cepat</h2>
				<ul>
					{#each actions as k (k)}
						<li>
							<a href={QUICK_ACTIONS[k].href}>
								<span class="ai"><Icon name={QUICK_ACTIONS[k].icon} size={24} /></span>
								<span>{QUICK_ACTIONS[k].label}</span>
							</a>
						</li>
					{/each}
				</ul>
			</section>
		{/if}

		{#if tasks}
			<section class="tasks" aria-labelledby="task-h">
				<div class="sec-row">
					<h2 id="task-h" class="sec">Tugas Hari Ini</h2>
					<span class="k-muted">{nf(tasks.done_count)} dari {nf(tasks.total_count)} selesai</span>
					<a class="more" href="/tasks">Lihat semua</a>
				</div>
				{#if tasks.items.length === 0}
					<p class="k-muted none">Belum ada tugas terbuka untuk ditampilkan.</p>
				{:else}
					<ul class="list">
						{#each tasks.items as t (t.id)}
							<li>
								<a class="row" href="/tasks/{t.id}">
									<span class="tx">
										<strong>{t.title}</strong>
										<span>{[t.pen_name, t.assignee_name].filter(Boolean).join(' · ')}</span>
									</span>
									<TimTaskStatus status={t.is_overdue && t.status !== 'completed' && t.status !== 'verified' ? 'overdue' : t.status} />
								</a>
							</li>
						{/each}
					</ul>
				{/if}
			</section>
		{/if}

		{#if home && 'last_handover' in home}
			<section class="ho" aria-labelledby="ho-h">
				<h2 id="ho-h" class="sec">Serah Terima Terakhir</h2>
				{#if ho}
					<a class="row card" href="/handovers/{ho.id}">
						<span class="tx">
							<strong>{ho.pen_name} · Shift {shift(ho.from_shift)} ke {shift(ho.to_shift)}</strong>
							<span>{dateTime(ho.handed_over_at)} · {ho.from_name} ke {ho.to_name}</span>
						</span>
						{#if ho.variance_count > 0}
							<Badge tone="warning">Selisih {nf(ho.variance_count)} ekor</Badge>
						{:else}
							<Badge tone="success">Sesuai, tanpa selisih</Badge>
						{/if}
						<Icon name="chevron-right" size={20} />
					</a>
				{:else}
					<p class="k-muted none">Serah terima shift akan tampil di sini setelah dicatat.</p>
				{/if}
			</section>
		{/if}
		{#if sum}
			<section class="sum" aria-labelledby="sum-h">
				<h2 id="sum-h" class="sec">Ringkasan</h2>
				<div class="sum-grid">
					<a class="st" href="/animals">
						<span class="lb"><span class="dot success"></span>Ternak Aktif</span>
						<span class="val"><b>{nf(sum.active_count)}</b></span>
						<span class="sub">ekor di {nf(sum.pen_count)} kandang</span>
					</a>
					<a class="st" href="/health">
						<span class="lb"><span class="dot danger"></span>Sakit</span>
						<span class="val"><b>{nf(sum.sick_count)}</b></span>
						<span class="sub">ekor dalam perawatan</span>
					</a>
					<a class="st" href="/quarantines">
						<span class="lb"><span class="dot warning"></span>Dikarantina</span>
						<span class="val"><b>{nf(sum.quarantined_count)}</b></span>
						<span class="sub">ekor</span>
					</a>
					<a class="st" href="/weighings">
						<span class="lb"><span class="dot info"></span>Belum Ditimbang</span>
						<span class="val"><b>{nf(sum.unweighed_count)}</b></span>
						<span class="sub">ekor melewati jadwal</span>
					</a>
				</div>
			</section>
		{/if}

	</div>
</div>

<style>
	.hd {
		margin: 0 0 20px;
	}
	.hd h1 {
		margin: 0;
		font: 700 24px/32px var(--font-sans);
		color: var(--color-text);
		text-wrap: balance;
	}
	.hd p {
		margin: 4px 0 0;
		font: 400 14px/20px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.banner a {
		color: inherit;
		font-weight: 600;
	}

	/* HP: satu kolom; urutan = Perlu Perhatian → kandang → ringkasan → aksi → tugas → serah terima. */
	.grid {
		display: grid;
		gap: 24px;
		grid-template-columns: minmax(0, 1fr);
		transition: opacity 150ms ease-out;
	}
	.grid.loading {
		opacity: 0.6;
	}
	.main {
		min-width: 0;
	}
	.side {
		display: contents;
	}
	.att {
		order: -1;
	}

	.sec {
		display: flex;
		align-items: center;
		gap: 8px;
		margin: 0 0 10px;
		font: 600 13px/20px var(--font-sans);
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--color-text-strong);
	}
	.count {
		display: inline-grid;
		place-items: center;
		min-width: 20px;
		height: 20px;
		padding: 0 6px;
		border-radius: 10px;
		background: var(--color-danger-bg);
		color: var(--color-danger);
		font: 700 12px/20px var(--font-sans);
		letter-spacing: 0;
	}
	.sec-row {
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		gap: 4px 12px;
		margin: 0 0 10px;
	}
	.sec-row .sec {
		margin: 0;
	}
	.sec-row .k-muted {
		font: 400 13px/20px var(--font-sans);
	}
	.more {
		margin-left: auto;
		padding: 12px 8px;
		margin-block: -12px;
		font: 600 13px/20px var(--font-sans);
		color: var(--color-brand-700);
		text-decoration: none;
	}
	.more:hover {
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	/* Tab kandang: digeser menyamping di HP. */
	.pens {
		display: flex;
		gap: 4px;
		padding: 4px;
		margin: 0 0 12px;
		overflow-x: auto;
		background: var(--color-surface-muted);
		border-radius: var(--radius-card);
		scrollbar-width: thin;
	}
	.pens a {
		display: inline-flex;
		flex: 0 0 auto;
		align-items: center;
		gap: 8px;
		min-height: 44px;
		padding: 0 14px;
		border-radius: var(--radius-control);
		font: 500 14px/20px var(--font-sans);
		color: var(--color-text-strong);
		text-decoration: none;
		white-space: nowrap;
	}
	.pens a:hover {
		background: var(--color-surface);
	}
	.pens a.on {
		background: var(--color-surface);
		color: var(--color-brand-700);
		font-weight: 600;
		box-shadow: var(--shadow-card);
	}
	.pens .pct {
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
		font-variant-numeric: tabular-nums;
	}
	.pens a:focus-visible,
	.st:focus-visible,
	.row:focus-visible,
	.acts a:focus-visible,
	.pen-head a:focus-visible {
		outline: 2px solid var(--color-brand-600);
		outline-offset: 2px;
	}

	.pen-head h2 {
		margin: 0 0 16px;
		font: 600 18px/24px var(--font-sans);
	}
	.pen-head h2 a {
		color: var(--color-text);
		text-decoration: none;
	}
	.pen-head h2 a:hover {
		color: var(--color-brand-700);
		text-decoration: underline;
		text-underline-offset: 3px;
	}

	/* Angka kandang & ringkasan farm: kartu stat ringkas (titik + label · angka · keterangan). */
	.sum-grid {
		display: grid;
		gap: 12px;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	/* Angka kandang: satu strip bergaris rambut di dalam kartu (bukan kartu bersarang). */
	.stats {
		display: grid;
		gap: var(--border-width);
		grid-template-columns: repeat(2, minmax(0, 1fr));
		margin: 0 0 20px;
		background: var(--color-border);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-control);
		overflow: hidden;
	}
	.stats .st {
		border: 0;
		border-radius: 0;
	}
	.stats .st:hover {
		background: var(--color-surface-muted);
	}
	.stats .st.hot:hover {
		background: var(--color-danger-bg);
	}
	.st {
		display: grid;
		align-content: start;
		gap: 4px;
		padding: 12px 14px;
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		background: var(--color-surface);
		color: var(--color-text);
		text-decoration: none;
		transition: border-color 150ms ease-out;
	}
	.st:hover {
		border-color: var(--color-brand-600);
	}
	.st.hot {
		background: var(--color-danger-bg);
		border-color: var(--color-danger-border);
	}
	.st.hot .sub,
	.st.hot .lb {
		color: var(--color-danger);
	}
	.lb {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-strong);
	}
	.val {
		font: 400 14px/20px var(--font-sans);
		font-variant-numeric: tabular-nums;
	}
	.val b {
		font: 700 26px/32px var(--font-sans);
	}
	.sub {
		font: 400 12px/16px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.dot {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--color-text-secondary);
	}
	.dot.success {
		background: var(--color-success);
	}
	.dot.danger {
		background: var(--color-danger);
	}
	.dot.warning {
		background: var(--color-warning);
	}
	.dot.info {
		background: var(--color-info);
	}
	.none {
		margin: 0;
		font: 400 14px/20px var(--font-sans);
	}

	/* Kartu daftar (perhatian, tugas): baris dipisah garis. */
	.list {
		margin: 0;
		padding: 0;
		list-style: none;
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
		overflow: hidden;
	}
	.list li + li {
		border-top: var(--border-width) solid var(--color-border);
	}
	.row {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 64px;
		padding: 10px 12px 10px 14px;
		color: var(--color-text);
		text-decoration: none;
	}
	a.row:hover {
		background: var(--color-surface-muted);
	}
	.row.card {
		background: var(--color-surface);
		border: var(--border-width) solid var(--color-border);
		border-radius: var(--radius-card);
	}
	.row > :global(svg:last-child) {
		flex: 0 0 auto;
		color: var(--color-text-secondary);
	}
	.tx {
		display: grid;
		flex: 1;
		min-width: 0;
		gap: 2px;
	}
	.tx strong {
		font: 600 15px/20px var(--font-sans);
	}
	.tx span {
		font: 400 13px/18px var(--font-sans);
		color: var(--color-text-secondary);
	}
	.ib {
		display: grid;
		flex: 0 0 auto;
		place-items: center;
		width: 36px;
		height: 36px;
		border-radius: 10px;
	}
	.ib.danger {
		background: var(--color-danger-bg);
		color: var(--color-danger);
	}
	.ib.warning {
		background: var(--color-warning-bg);
		color: var(--color-warning);
	}

	/* Aksi cepat: ikon dalam kotak lembut + label. */
	.acts ul {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 8px;
		margin: 0;
		padding: 0;
		list-style: none;
	}
	.acts a {
		display: grid;
		justify-items: center;
		gap: 6px;
		padding: 4px 0;
		border-radius: var(--radius-control);
		font: 500 12px/16px var(--font-sans);
		color: var(--color-text-strong);
		text-align: center;
		text-decoration: none;
	}
	.ai {
		display: grid;
		place-items: center;
		width: 56px;
		height: 56px;
		border-radius: 18px;
		background: var(--color-brand-100);
		color: var(--color-brand-700);
		transition: background-color 150ms ease-out;
	}
	.acts a:hover .ai {
		background: var(--color-brand-600);
		color: var(--color-on-brand);
	}

	@media (min-width: 640px) {
		.stats {
			grid-template-columns: 2fr repeat(3, minmax(0, 1fr));
		}
	}

	/* Desktop: kandang 2fr di kiri, kolom perhatian/tugas 1fr di kanan. */
	@media (min-width: 1100px) {
		.grid {
			grid-template-columns: minmax(0, 2fr) minmax(320px, 1fr);
			align-items: start;
		}
		.main,
		.side {
			display: grid;
			gap: 24px;
			align-content: start;
		}
		.main {
			gap: 0;
		}
		.att {
			order: 0;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.grid,
		.st,
		.ai {
			transition: none;
		}
	}
</style>
